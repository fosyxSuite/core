package logs

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"sync"
	"time"
)

// DiskLog is de CE-implementatie van FosyxLog op de lokale schijf.
// Indeling: <Dir>/<tenant>/<YYYY-MM-DD>.jsonl (DayFileName van de regeltijd), <Dir>/<tenant>/retention (dagen).
// Alle methoden nemen mu, dus Append, Search en Sweep sluiten elkaar uit. Elke I/O-fout (behalve "bestaat niet"
// bij lezen) wordt fmt.Errorf("%w: %v", ErrUnavailable, err).
type DiskLog struct {
	cfg DiskConfig
	mu  sync.Mutex
}

// NewDiskLog maakt een DiskLog. Een DefaultDays < 1 wordt DefaultRetentionDays.
func NewDiskLog(cfg DiskConfig) *DiskLog {
	if cfg.DefaultDays < 1 {
		cfg.DefaultDays = DefaultRetentionDays
	}
	return &DiskLog{cfg: cfg}
}

var _ FosyxLog = (*DiskLog)(nil)

// encodeEntry is de JSON-regel van e met afsluitende "\n".
func encodeEntry(e LogEntry) ([]byte, error) {
	b, err := json.Marshal(e)
	if err != nil {
		return nil, err
	}
	return append(b, '\n'), nil
}

// Append: (1) !SafeTenant(tenant) -> ErrValidation. (2) line = encodeEntry(e) (e.Time naar UTC). (3) used =
// d.usedBytes(); !WithinLimit(used, len(line), cfg.MaxBytes) -> ErrUnavailable, zonder iets te schrijven.
// (4) os.MkdirAll(<Dir>/<tenant>, 0o750); bestand <DayFileName(e.Time)> openen met O_APPEND|O_CREATE|O_WRONLY (0o640);
// line in één Write schrijven; f.Sync(); sluiten. Pas daarna nil teruggeven. Schrijft maar een deel of faalt de sync,
// geef dan ErrUnavailable (probeer de half geschreven regel niet te herstellen: ParseLines slaat hem over).
func (d *DiskLog) Append(ctx context.Context, tenant string, e LogEntry) error {
	if !SafeTenant(tenant) {
		return ErrValidation
	}
	e.Time = e.Time.UTC()
	line, err := encodeEntry(e)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrUnavailable, err)
	}

	d.mu.Lock()
	defer d.mu.Unlock()

	used, err := d.usedBytes()
	if err != nil {
		return err
	}
	if !WithinLimit(used, int64(len(line)), d.cfg.MaxBytes) {
		return ErrUnavailable
	}

	dir := filepath.Join(d.cfg.Dir, tenant)
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return fmt.Errorf("%w: %v", ErrUnavailable, err)
	}
	f, err := os.OpenFile(filepath.Join(dir, DayFileName(e.Time)), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o640)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrUnavailable, err)
	}
	_, err = f.Write(line)
	if err == nil {
		err = f.Sync()
	}
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return fmt.Errorf("%w: %v", ErrUnavailable, err)
	}
	return nil
}

// Search: (1) !SafeTenant -> ErrValidation. (2) os.ReadDir(<Dir>/<tenant>): os.ErrNotExist -> lege (niet-nil) lijst
// zonder fout; elke andere fout -> ErrUnavailable. (3) namen -> FilterDayFiles(namen, q.From, q.Until). (4) elk bestand
// lezen (leesfout -> ErrUnavailable, nooit een lege uitkomst) en met ParseLines samenvoegen. (5) return
// SelectEntries(alle, q). Alleen de map van deze tenant wordt gelezen.
func (d *DiskLog) Search(ctx context.Context, tenant string, q LogQuery) ([]LogEntry, error) {
	if !SafeTenant(tenant) {
		return nil, ErrValidation
	}
	d.mu.Lock()
	defer d.mu.Unlock()

	dir := filepath.Join(d.cfg.Dir, tenant)
	entries, err := os.ReadDir(dir)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return []LogEntry{}, nil
		}
		return nil, fmt.Errorf("%w: %v", ErrUnavailable, err)
	}

	names := make([]string, 0, len(entries))
	for _, de := range entries {
		names = append(names, de.Name())
	}

	all := []LogEntry{}
	for _, name := range FilterDayFiles(names, q.From, q.Until) {
		data, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			return nil, fmt.Errorf("%w: %v", ErrUnavailable, err)
		}
		all = append(all, ParseLines(data)...)
	}

	res := SelectEntries(all, q)
	if res == nil {
		res = []LogEntry{}
	}
	return res, nil
}

// SetRetention: !SafeTenant -> ErrValidation; days < 1 -> ErrValidation. Maak de tenantmap aan (0o750) en schrijf
// de dagen als tekst (strconv.Itoa) naar <Dir>/<tenant>/retention via een tmp-bestand + fsync + os.Rename. I/O-fout -> ErrUnavailable.
func (d *DiskLog) SetRetention(ctx context.Context, tenant string, days int) error {
	if !SafeTenant(tenant) || days < 1 {
		return ErrValidation
	}
	d.mu.Lock()
	defer d.mu.Unlock()

	dir := filepath.Join(d.cfg.Dir, tenant)
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return fmt.Errorf("%w: %v", ErrUnavailable, err)
	}

	final := filepath.Join(dir, retentionFile)
	tmpPath := final + ".tmp"
	f, err := os.OpenFile(tmpPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o640)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrUnavailable, err)
	}
	if _, err := f.WriteString(strconv.Itoa(days)); err != nil {
		_ = f.Close()
		_ = os.Remove(tmpPath)
		return fmt.Errorf("%w: %v", ErrUnavailable, err)
	}
	if err := f.Sync(); err != nil {
		_ = f.Close()
		_ = os.Remove(tmpPath)
		return fmt.Errorf("%w: %v", ErrUnavailable, err)
	}
	if err := f.Close(); err != nil {
		_ = os.Remove(tmpPath)
		return fmt.Errorf("%w: %v", ErrUnavailable, err)
	}
	if err := os.Rename(tmpPath, final); err != nil {
		_ = os.Remove(tmpPath)
		return fmt.Errorf("%w: %v", ErrUnavailable, err)
	}
	return nil
}

// Sweep ruimt voor elke tenantmap in <Dir> met een SafeTenant-naam op (geen map: 0, nil; andere leesfout ->
// ErrUnavailable). Per tenant: days = ParseRetentionDays(inhoud van "retention" (ontbreekt: ""), cfg.DefaultDays).
// Alleen bestanden uit FilterDayFiles(namen, time.Time{}, now.Add(-days*24u).Add(time.Nanosecond)) kunnen verlopen regels
// bevatten. Per zo'n bestand: ParseLines; regels met Expired(e.Time, now, days) vervallen. Blijft niets over: verwijder het
// bestand (os.Remove); zijn er regels vervallen: herschrijf de rest via tmp-bestand (naam eindigt op ".tmp") + fsync +
// os.Rename. Tel de vervallen regels; return het totaal. Een tenant met een fout stopt de ronde niet: ga door met de
// rest en geef aan het eind de eerste fout (ErrUnavailable) samen met het aantal.
func (d *DiskLog) Sweep(ctx context.Context, now time.Time) (int, error) {
	d.mu.Lock()
	defer d.mu.Unlock()

	tenants, err := os.ReadDir(d.cfg.Dir)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return 0, nil
		}
		return 0, fmt.Errorf("%w: %v", ErrUnavailable, err)
	}
	total := 0
	var firstErr error
	for _, de := range tenants {
		if !de.IsDir() || !SafeTenant(de.Name()) {
			continue
		}
		n, err := sweepTenant(filepath.Join(d.cfg.Dir, de.Name()), now, d.cfg.DefaultDays)
		total += n
		if err != nil && firstErr == nil {
			firstErr = err
		}
	}
	return total, firstErr
}

// sweepTenant ruimt de dagbestanden van één tenantmap op.
func sweepTenant(dir string, now time.Time, defDays int) (int, error) {
	raw, err := os.ReadFile(filepath.Join(dir, retentionFile))
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return 0, fmt.Errorf("%w: %v", ErrUnavailable, err)
	}
	days := ParseRetentionDays(string(raw), defDays)
	cutoff := now.Add(-time.Duration(days) * 24 * time.Hour).Add(time.Nanosecond)

	files, err := os.ReadDir(dir)
	if err != nil {
		return 0, fmt.Errorf("%w: %v", ErrUnavailable, err)
	}
	names := make([]string, 0, len(files))
	for _, f := range files {
		if !f.IsDir() {
			names = append(names, f.Name())
		}
	}
	total := 0
	var firstErr error
	for _, name := range FilterDayFiles(names, time.Time{}, cutoff) {
		n, err := sweepDayFile(filepath.Join(dir, name), now, days)
		total += n
		if err != nil && firstErr == nil {
			firstErr = err
		}
	}
	return total, firstErr
}

// sweepDayFile verwijdert de verlopen regels uit één dagbestand en geeft hun aantal terug.
func sweepDayFile(path string, now time.Time, days int) (int, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return 0, fmt.Errorf("%w: %v", ErrUnavailable, err)
	}
	var keep []LogEntry
	removed := 0
	for _, e := range ParseLines(data) {
		if Expired(e.Time, now, days) {
			removed++
		} else {
			keep = append(keep, e)
		}
	}
	if removed == 0 {
		return 0, nil
	}
	if len(keep) == 0 {
		if err := os.Remove(path); err != nil {
			return 0, fmt.Errorf("%w: %v", ErrUnavailable, err)
		}
		return removed, nil
	}
	var buf []byte
	for _, e := range keep {
		line, err := encodeEntry(e)
		if err != nil {
			return 0, fmt.Errorf("%w: %v", ErrUnavailable, err)
		}
		buf = append(buf, line...)
	}
	if err := sweepRewrite(path, buf); err != nil {
		return 0, err
	}
	return removed, nil
}

// sweepRewrite vervangt path atomair door data (tmp-bestand + fsync + rename).
func sweepRewrite(path string, data []byte) error {
	tmp := path + ".tmp"
	f, err := os.OpenFile(tmp, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o640)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrUnavailable, err)
	}
	if _, err := f.Write(data); err != nil {
		_ = f.Close()
		_ = os.Remove(tmp)
		return fmt.Errorf("%w: %v", ErrUnavailable, err)
	}
	if err := f.Sync(); err != nil {
		_ = f.Close()
		_ = os.Remove(tmp)
		return fmt.Errorf("%w: %v", ErrUnavailable, err)
	}
	if err := f.Close(); err != nil {
		_ = os.Remove(tmp)
		return fmt.Errorf("%w: %v", ErrUnavailable, err)
	}
	if err := os.Rename(tmp, path); err != nil {
		_ = os.Remove(tmp)
		return fmt.Errorf("%w: %v", ErrUnavailable, err)
	}
	return nil
}

// usedBytes is de som van de grootte van alle bestanden met extensie ".jsonl" onder cfg.Dir (alle tenants). Een
// ontbrekende Dir telt als 0. Andere fouten -> (0, ErrUnavailable).
func (d *DiskLog) usedBytes() (int64, error) {
	var total int64
	err := filepath.WalkDir(d.cfg.Dir, func(path string, de fs.DirEntry, err error) error {
		if err != nil {
			if errors.Is(err, os.ErrNotExist) {
				return nil
			}
			return err
		}
		if de.IsDir() || filepath.Ext(de.Name()) != dayFileExt {
			return nil
		}
		info, err := de.Info()
		if err != nil {
			if errors.Is(err, os.ErrNotExist) {
				return nil
			}
			return err
		}
		total += info.Size()
		return nil
	})
	if err != nil {
		return 0, ErrUnavailable
	}
	return total, nil
}
