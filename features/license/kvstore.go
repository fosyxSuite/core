package license

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"

	"fosyx-platform/platform"
)

// Redis-sleutels. Licenties zijn platformbreed, dus tenant 0 in de sleutelvorm "<tenant_id>:<soort>:<id>".
const (
	licenseSeqKey = "0:license:seq"
	licenseIDsKey = "0:license:ids"
)

var errNoKV = errors.New("license: geen Redis-opslag beschikbaar")

func licenseKey(id int64) string { return fmt.Sprintf("0:license:%d", id) }

// saveLicense schrijft rec (JSON, zonder vervaltijd) onder zijn ID.
func saveLicense(ctx context.Context, kv platform.KeyValueStore, rec LicenseRecord) error {
	if kv == nil {
		return errNoKV
	}
	raw, err := json.Marshal(rec)
	if err != nil {
		return err
	}
	return kv.Set(ctx, licenseKey(rec.ID), string(raw), 0)
}

// loadLicense leest een record; een onbekend id geeft ErrNotFound.
func loadLicense(ctx context.Context, kv platform.KeyValueStore, id int64) (LicenseRecord, error) {
	var rec LicenseRecord
	if kv == nil {
		return rec, errNoKV
	}
	raw, err := kv.Get(ctx, licenseKey(id))
	if errors.Is(err, platform.ErrKeyNotFound) {
		return rec, ErrNotFound
	}
	if err != nil {
		return rec, err
	}
	if err := json.Unmarshal([]byte(raw), &rec); err != nil {
		return rec, fmt.Errorf("license %d: beschadigd record: %w", id, err)
	}
	return rec, nil
}

// createLicense kent het volgende id toe (teller), bewaart het record en zet het vooraan in de lijst (nieuwste eerst).
func createLicense(ctx context.Context, kv platform.KeyValueStore, rec *LicenseRecord) error {
	if kv == nil {
		return errNoKV
	}
	id, err := kv.Incr(ctx, licenseSeqKey)
	if err != nil {
		return err
	}
	rec.ID = id
	if err := saveLicense(ctx, kv, *rec); err != nil {
		return err
	}
	_, err = kv.LPush(ctx, licenseIDsKey, strconv.FormatInt(id, 10))
	return err
}

// listLicenses geeft een pagina records (nieuwste eerst) en het totaal. Ontbrekende records worden overgeslagen.
func listLicenses(ctx context.Context, kv platform.KeyValueStore, limit, offset int) ([]LicenseRecord, int, error) {
	if kv == nil {
		return nil, 0, errNoKV
	}
	total, err := kv.LLen(ctx, licenseIDsKey)
	if err != nil {
		return nil, 0, err
	}
	ids, err := kv.LRange(ctx, licenseIDsKey, offset, offset+limit-1)
	if err != nil {
		return nil, 0, err
	}
	recs := make([]LicenseRecord, 0, len(ids))
	for _, s := range ids {
		id, perr := strconv.ParseInt(s, 10, 64)
		if perr != nil {
			continue
		}
		rec, lerr := loadLicense(ctx, kv, id)
		if errors.Is(lerr, ErrNotFound) {
			continue
		}
		if lerr != nil {
			return nil, 0, lerr
		}
		recs = append(recs, rec)
	}
	return recs, int(total), nil
}
