package storage

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

// DiskStorage is de CE-variant: bestanden onder <dataDir>/storage/<tenant>/<ObjectDirName(pad)>/.
// Per versie een data-bestand en een metadata-bestand (JSON van ObjectInfo); zie VersionFileNames.
// Quotum per tenant: zie disk_quota.go.
type DiskStorage struct {
	root string // <dataDir>/storage
	now  func() time.Time
	mu   sync.Mutex // serialiseert schrijvers (versienummer toekennen, quotumcontrole)

	qmu          sync.RWMutex     // beschermt defaultQuota en quotas
	defaultQuota int64            // standaardquotum, DefaultQuota tenzij SetDefaultQuota
	quotas       map[string]int64 // override per tenant
}

// NewDiskStorage maakt een DiskStorage met root = filepath.Join(dataDir, "storage"). now = time.Now als nil.
// Het standaardquotum is DefaultQuota (1 GiB). Maakt de map nog niet aan (dat doet Put).
func NewDiskStorage(dataDir string, now func() time.Time) *DiskStorage {
	if now == nil {
		now = time.Now
	}
	return &DiskStorage{
		root:         filepath.Join(dataDir, "storage"),
		now:          now,
		defaultQuota: DefaultQuota,
		quotas:       map[string]int64{},
	}
}

// objectDir valideert tenant en pad (ValidateTenant, ValidatePath) en geeft root/tenant/ObjectDirName(path).
// Voor lees- en verwijderacties zonder pad gebruikt de code tenantDir.
func (d *DiskStorage) objectDir(tenant, path string) (string, error) {
	if err := ValidateTenant(tenant); err != nil {
		return "", err
	}
	if err := ValidatePath(path); err != nil {
		return "", err
	}
	dir, err := d.tenantDir(tenant)
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, ObjectDirName(path)), nil
}

// tenantDir valideert tenant en geeft root/tenant.
func (d *DiskStorage) tenantDir(tenant string) (string, error) {
	if err := ValidateTenant(tenant); err != nil {
		return "", err
	}
	return filepath.Join(d.root, tenant), nil
}

// writeTemp leest body volledig naar een tmp-bestand ".tmp-*" in dir (os.CreateTemp), berekent ondertussen sha256
// (hex) en grootte (io.MultiWriter), en sluit af. Bij elke fout (ook van body) wordt het tmp-bestand verwijderd en de
// fout teruggegeven. Controleer ctx.Err() vóór het lezen.
func writeTemp(ctx context.Context, dir string, body io.Reader) (tmpPath string, size int64, sum string, err error) {
	if cerr := ctx.Err(); cerr != nil {
		return "", 0, "", cerr
	}
	f, err := os.CreateTemp(dir, ".tmp-*")
	if err != nil {
		return "", 0, "", err
	}
	h := sha256.New()
	n, err := io.Copy(io.MultiWriter(f, h), body)
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		_ = os.Remove(f.Name())
		return "", 0, "", err
	}
	return f.Name(), n, hex.EncodeToString(h.Sum(nil)), nil
}

// writeMetaTemp schrijft info als JSON naar een tmp-bestand ".tmp-*" in dir en geeft het pad; bij een fout opruimen.
func writeMetaTemp(dir string, info ObjectInfo) (string, error) {
	data, err := json.Marshal(info)
	if err != nil {
		return "", err
	}
	f, err := os.CreateTemp(dir, ".tmp-*")
	if err != nil {
		return "", err
	}
	name := f.Name()
	if _, err := f.Write(data); err != nil {
		f.Close()
		os.Remove(name)
		return "", err
	}
	if err := f.Close(); err != nil {
		os.Remove(name)
		return "", err
	}
	return name, nil
}

// readVersions leest alle *.json-versiebestanden (ParseVersionMeta) in objectDir en geeft de ObjectInfo's
// oplopend op versie. Map bestaat niet of geen versies: lege lijst, geen fout. .bin zonder .json en tmp-bestanden tellen niet.
func readVersions(objectDir string) ([]ObjectInfo, error) {
	entries, err := os.ReadDir(objectDir)
	if err != nil {
		if os.IsNotExist(err) {
			return []ObjectInfo{}, nil
		}
		return nil, err
	}

	out := make([]ObjectInfo, 0, len(entries))
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		if _, ok := ParseVersionMeta(e.Name()); !ok {
			continue
		}
		raw, err := os.ReadFile(filepath.Join(objectDir, e.Name()))
		if err != nil {
			return nil, err
		}
		var info ObjectInfo
		if err := json.Unmarshal(raw, &info); err != nil {
			return nil, err
		}
		out = append(out, info)
	}

	sort.Slice(out, func(i, j int) bool { return out[i].Version < out[j].Version })
	return out, nil
}

// Put: valideer (objectDir; ongeldig = ErrOngeldigPad, er wordt NIETS aangemaakt). MkdirAll(objectDir). Schrijf body
// met writeTemp VÓÓR het versienummer wordt gekozen (mislukt dit: geen versie, geen bestand). Dan d.mu.Lock:
// checkQuota(tenant, size) (ErrQuotumVol: tmp opruimen, nieuwe lege objectmap verwijderen, niets bewaard);
// versions = readVersions; v = NextVersion(versienummers); info = ObjectInfo{Path, Version v, Size, SHA256, ContentType,
// CreatedAt d.now().UTC()}; meta tmp via writeMetaTemp; os.Rename data-tmp naar vNNNNNN.bin, daarna meta-tmp naar
// vNNNNNN.json (de versie bestaat pas als de .json er staat). Bij een fout alle tmp-bestanden opruimen; is de objectmap
// daarbij leeg en nieuw, verwijder hem. Geef info terug.
func (d *DiskStorage) Put(ctx context.Context, tenant, path string, body io.Reader, contentType string) (ObjectInfo, error) {
	dir, err := d.objectDir(tenant, path)
	if err != nil {
		return ObjectInfo{}, err
	}

	_, statErr := os.Stat(dir)
	isNew := os.IsNotExist(statErr)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return ObjectInfo{}, err
	}
	cleanupDir := func() {
		if isNew {
			_ = os.Remove(dir)
		}
	}

	dataTmp, size, sum, err := writeTemp(ctx, dir, body)
	if err != nil {
		cleanupDir()
		return ObjectInfo{}, err
	}

	d.mu.Lock()
	defer d.mu.Unlock()

	fail := func(err error, tmps ...string) (ObjectInfo, error) {
		for _, t := range tmps {
			_ = os.Remove(t)
		}
		cleanupDir()
		return ObjectInfo{}, err
	}

	if err := d.checkQuota(tenant, size); err != nil {
		return fail(err, dataTmp)
	}

	versions, err := readVersions(dir)
	if err != nil {
		return fail(err, dataTmp)
	}
	nums := make([]int, 0, len(versions))
	for _, vi := range versions {
		nums = append(nums, vi.Version)
	}
	v := NextVersion(nums)

	info := ObjectInfo{
		Path:        path,
		Version:     v,
		Size:        size,
		SHA256:      sum,
		ContentType: contentType,
		CreatedAt:   d.now().UTC(),
	}

	metaTmp, err := writeMetaTemp(dir, info)
	if err != nil {
		return fail(err, dataTmp)
	}

	dataName, metaName := VersionFileNames(v)
	dataPath := filepath.Join(dir, dataName)
	metaPath := filepath.Join(dir, metaName)

	if err := os.Rename(dataTmp, dataPath); err != nil {
		return fail(err, dataTmp, metaTmp)
	}
	if err := os.Rename(metaTmp, metaPath); err != nil {
		_ = os.Remove(dataPath)
		return fail(err, metaTmp)
	}

	return info, nil
}

// Get: valideer; versions = readVersions; leeg: ErrNietGevonden. version 0 = laatste, anders precies die versie
// (ontbreekt: ErrNietGevonden). Open het .bin-bestand en geef (bestand, info, nil).
func (d *DiskStorage) Get(ctx context.Context, tenant, path string, version int) (io.ReadCloser, ObjectInfo, error) {
	dir, err := d.objectDir(tenant, path)
	if err != nil {
		return nil, ObjectInfo{}, err
	}

	versions, err := readVersions(dir)
	if err != nil {
		return nil, ObjectInfo{}, err
	}
	if len(versions) == 0 {
		return nil, ObjectInfo{}, ErrNietGevonden
	}

	info := versions[len(versions)-1]
	if version != 0 {
		found := false
		for _, vi := range versions {
			if vi.Version == version {
				info = vi
				found = true
				break
			}
		}
		if !found {
			return nil, ObjectInfo{}, ErrNietGevonden
		}
	}

	dataName, _ := VersionFileNames(info.Version)
	f, err := os.Open(filepath.Join(dir, dataName))
	if err != nil {
		if os.IsNotExist(err) {
			return nil, ObjectInfo{}, ErrNietGevonden
		}
		return nil, ObjectInfo{}, err
	}
	return f, info, nil
}

// Delete: valideer; d.mu.Lock; versions = readVersions; leeg of versie onbekend: ErrNietGevonden. version 0:
// os.RemoveAll(objectDir). Anders verwijder .json eerst en daarna .bin van die versie; was het de laatste versie,
// verwijder dan ook de objectmap. Versienummers van de overblijvende versies veranderen niet; een nieuwe Put
// gebruikt hoogste+1 van wat er nog staat. De ruimte is direct vrij (gebruik wordt altijd van schijf berekend).
func (d *DiskStorage) Delete(ctx context.Context, tenant, path string, version int) error {
	dir, err := d.objectDir(tenant, path)
	if err != nil {
		return err
	}

	d.mu.Lock()
	defer d.mu.Unlock()

	versions, err := readVersions(dir)
	if err != nil {
		return err
	}
	if len(versions) == 0 {
		return ErrNietGevonden
	}

	if version == 0 {
		return os.RemoveAll(dir)
	}

	found := false
	for _, vi := range versions {
		if vi.Version == version {
			found = true
			break
		}
	}
	if !found {
		return ErrNietGevonden
	}

	dataName, metaName := VersionFileNames(version)
	// .json eerst: zonder metadata bestaat de versie niet meer.
	if err := os.Remove(filepath.Join(dir, metaName)); err != nil && !os.IsNotExist(err) {
		return err
	}
	if err := os.Remove(filepath.Join(dir, dataName)); err != nil && !os.IsNotExist(err) {
		return err
	}

	if len(versions) == 1 {
		// Lukt alleen als de map leeg is; een lopende Put (tmp-bestand) blijft dan intact.
		_ = os.Remove(dir)
	}
	return nil
}

// List: valideer tenant (ValidateTenant) en prefix (leeg mag; anders alleen zonder NUL en zonder ".." segment, anders
// ErrOngeldigPad). Loop over de submappen van tenantDir (ontbreekt de map: lege resultaat), readVersions per map,
// neem de LAATSTE versie als info, en geef PageInfos(infos, prefix, limit, offset).
func (d *DiskStorage) List(ctx context.Context, tenant, prefix string, limit, offset int) (ListResult, error) {
	if err := ValidateTenant(tenant); err != nil {
		return ListResult{}, err
	}
	if prefix != "" {
		if strings.Contains(prefix, "\x00") {
			return ListResult{}, ErrOngeldigPad
		}
		for _, seg := range strings.Split(prefix, "/") {
			if seg == ".." {
				return ListResult{}, ErrOngeldigPad
			}
		}
	}

	tdir, err := d.tenantDir(tenant)
	if err != nil {
		return ListResult{}, err
	}

	entries, err := os.ReadDir(tdir)
	if err != nil {
		if os.IsNotExist(err) {
			return PageInfos([]ObjectInfo{}, prefix, limit, offset), nil
		}
		return ListResult{}, err
	}

	infos := make([]ObjectInfo, 0, len(entries))
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		versions, err := readVersions(filepath.Join(tdir, e.Name()))
		if err != nil {
			return ListResult{}, err
		}
		if len(versions) == 0 {
			continue
		}
		infos = append(infos, versions[len(versions)-1])
	}

	return PageInfos(infos, prefix, limit, offset), nil
}

// Versions: valideer; readVersions; leeg: ErrNietGevonden; anders de lijst.
func (d *DiskStorage) Versions(ctx context.Context, tenant, path string) ([]ObjectInfo, error) {
	dir, err := d.objectDir(tenant, path)
	if err != nil {
		return nil, err
	}

	versions, err := readVersions(dir)
	if err != nil {
		return nil, err
	}
	if len(versions) == 0 {
		return nil, ErrNietGevonden
	}
	return versions, nil
}
