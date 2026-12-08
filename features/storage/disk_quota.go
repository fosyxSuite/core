package storage

import (
	"context"
	"os"
	"path/filepath"
)

// QuotaFor geeft het quotum van tenant: de override uit SetQuota, anders d.defaultQuota.
// Leest d.quotas onder d.qmu (RLock). Valideert niet.
func (d *DiskStorage) QuotaFor(tenant string) int64 {
	d.qmu.RLock()
	defer d.qmu.RUnlock()
	if q, ok := d.quotas[tenant]; ok {
		return q
	}
	return d.defaultQuota
}

// Hersteld: SetQuota was nog een TODO-stub; nu volledig uitgeschreven.
// SetQuota: ValidateTenant (fout teruggeven); bytes > 0 zet d.quotas[tenant]=bytes, anders delete uit de map. Onder d.qmu.Lock.
func (d *DiskStorage) SetQuota(tenant string, bytes int64) error {
	if err := ValidateTenant(tenant); err != nil {
		return err
	}
	d.qmu.Lock()
	defer d.qmu.Unlock()
	if bytes > 0 {
		d.quotas[tenant] = bytes
	} else {
		delete(d.quotas, tenant)
	}
	return nil
}

// Hersteld: SetDefaultQuota was nog een TODO-stub; nu volledig uitgeschreven.
// SetDefaultQuota zet het standaardquotum (bytes) voor tenants zonder override; bytes <= 0 wordt genegeerd. Onder d.qmu.Lock.
func (d *DiskStorage) SetDefaultQuota(bytes int64) {
	if bytes <= 0 {
		return
	}
	d.qmu.Lock()
	defer d.qmu.Unlock()
	d.defaultQuota = bytes
}

// tenantUsed telt de Size van alle versies (readVersions) van alle submappen van tenantDir(tenant).
// Ontbrekende map: 0, geen fout. Alleen eigen tenant; tmp-bestanden tellen niet. Geen lock nemen (Put houdt d.mu al vast).
func (d *DiskStorage) tenantUsed(tenant string) (int64, error) {
	td, err := d.tenantDir(tenant)
	if err != nil {
		return 0, err
	}
	entries, err := os.ReadDir(td)
	if err != nil {
		if os.IsNotExist(err) {
			return 0, nil
		}
		return 0, err
	}
	var total int64
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		infos, err := readVersions(filepath.Join(td, e.Name()))
		if err != nil {
			return 0, err
		}
		for _, info := range infos {
			total += info.Size
		}
	}
	return total, nil
}

// checkQuota: used = tenantUsed(tenant); als ExceedsQuota(used, size, QuotaFor(tenant)): ErrQuotumVol; anders nil.
// Fouten van tenantUsed teruggeven. Aanroepen door Put terwijl d.mu vastgehouden wordt.
func (d *DiskStorage) checkQuota(tenant string, size int64) error {
	used, err := d.tenantUsed(tenant)
	if err != nil {
		return err
	}
	if ExceedsQuota(used, size, d.QuotaFor(tenant)) {
		return ErrQuotumVol
	}
	return nil
}

// Usage: ValidateTenant (fout teruggeven), dan Usage{Used: tenantUsed, Quota: QuotaFor}. Neem d.mu.Lock zodat het
// niet middenin een Put of Delete telt.
func (d *DiskStorage) Usage(ctx context.Context, tenant string) (Usage, error) {
	if err := ValidateTenant(tenant); err != nil {
		return Usage{}, err
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	used, err := d.tenantUsed(tenant)
	if err != nil {
		return Usage{}, err
	}
	return Usage{Used: used, Quota: d.QuotaFor(tenant)}, nil
}
