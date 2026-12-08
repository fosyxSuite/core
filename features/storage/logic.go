package storage

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"
)

// ValidatePath geeft ErrOngeldigPad als p leeg is, langer dan MaxPathLen (in tekens/runes),
// een NUL-teken bevat, absoluut is (begint met '/' of '\' of een stationsletter als "C:"),
// of een segment ".." heeft (splits op '/' en '\'). Verder geldt: geldig (nil).
func ValidatePath(p string) error {
	if p == "" || utf8.RuneCountInString(p) > MaxPathLen {
		return ErrOngeldigPad
	}
	if strings.ContainsRune(p, 0) {
		return ErrOngeldigPad
	}
	if p[0] == '/' || p[0] == '\\' {
		return ErrOngeldigPad
	}
	if len(p) >= 2 && p[1] == ':' && ((p[0] >= 'a' && p[0] <= 'z') || (p[0] >= 'A' && p[0] <= 'Z')) {
		return ErrOngeldigPad
	}
	segmenten := strings.FieldsFunc(p, func(r rune) bool { return r == '/' || r == '\\' })
	for _, s := range segmenten {
		if s == ".." {
			return ErrOngeldigPad
		}
	}
	return nil
}

// ValidateTenant geeft ErrOngeldigPad als de tenant-id leeg is, langer dan 64 tekens, of niet uitsluitend
// uit letters, cijfers, '-' en '_' bestaat (de id wordt een mapnaam).
func ValidateTenant(tenant string) error {
	if tenant == "" || len(tenant) > 64 {
		return ErrOngeldigPad
	}
	for i := 0; i < len(tenant); i++ {
		c := tenant[i]
		switch {
		case c >= 'a' && c <= 'z', c >= 'A' && c <= 'Z', c >= '0' && c <= '9', c == '-', c == '_':
		default:
			return ErrOngeldigPad
		}
	}
	return nil
}

// ObjectDirName geeft de mapnaam van een object: hex-sha256 van het pad (64 tekens, kleine letters).
func ObjectDirName(path string) string {
	sum := sha256.Sum256([]byte(path))
	return hex.EncodeToString(sum[:])
}

// VersionFileNames geeft de bestandsnamen van versie v: "v000001.bin" en "v000001.json" (6 cijfers, nullen ervoor).
func VersionFileNames(v int) (data, meta string) {
	data = fmt.Sprintf("v%06d.bin", v)
	meta = fmt.Sprintf("v%06d.json", v)
	return data, meta
}

// ParseVersionMeta geeft (versie, true) voor een naam als "v000002.json"; anders (0, false)
// (dus ook voor .bin, tmp-bestanden en versie 0).
func ParseVersionMeta(name string) (int, bool) {
	const prefix = "v"
	const suffix = ".json"
	if len(name) < len(prefix)+6+len(suffix) {
		return 0, false
	}
	if !strings.HasPrefix(name, prefix) || !strings.HasSuffix(name, suffix) {
		return 0, false
	}
	digits := name[len(prefix) : len(name)-len(suffix)]
	for _, c := range digits {
		if c < '0' || c > '9' {
			return 0, false
		}
	}
	v, err := strconv.Atoi(digits)
	if err != nil || v <= 0 {
		return 0, false
	}
	return v, true
}

// NextVersion geeft hoogste+1 van de bestaande versies; geen versies geeft 1.
func NextVersion(existing []int) int {
	hoogste := 0
	for _, v := range existing {
		if v > hoogste {
			hoogste = v
		}
	}
	return hoogste + 1
}

// PageInfos filtert infos op prefix (strings.HasPrefix op Path), sorteert op Path oplopend, en geeft een pagina.
// limit <= 0 wordt DefaultLimit, > MaxLimit wordt MaxLimit; offset < 0 wordt 0. Total = aantal na filter.
// Items is nooit nil (ook leeg bij offset voorbij het einde). Limit en Offset in het resultaat zijn de toegepaste waarden.
func PageInfos(infos []ObjectInfo, prefix string, limit, offset int) ListResult {
	if limit <= 0 {
		limit = DefaultLimit
	} else if limit > MaxLimit {
		limit = MaxLimit
	}
	if offset < 0 {
		offset = 0
	}

	filtered := make([]ObjectInfo, 0, len(infos))
	for _, oi := range infos {
		if strings.HasPrefix(oi.Path, prefix) {
			filtered = append(filtered, oi)
		}
	}
	sort.SliceStable(filtered, func(i, j int) bool {
		return filtered[i].Path < filtered[j].Path
	})

	total := len(filtered)
	items := make([]ObjectInfo, 0)
	if offset < total {
		end := offset + limit
		if end > total {
			end = total
		}
		items = append(items, filtered[offset:end]...)
	}

	return ListResult{
		Items:  items,
		Total:  total,
		Limit:  limit,
		Offset: offset,
	}
}
