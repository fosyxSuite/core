package storage

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/url"
	"strconv"
	"strings"
	"time"

	"fosyx-platform/platform"
)

// ErrOngeldigeVersie: ?versie= is geen geheel getal >= 1 (leeg is toegestaan en betekent nieuwste).
var ErrOngeldigeVersie = errors.New("storage: ongeldige versie")

// ErrOngeldigeQuery: limit of offset is geen geheel getal, limit < 1 of offset < 0.
var ErrOngeldigeQuery = errors.New("storage: ongeldige limit of offset")

// ErrGeenTenant: het verzoek heeft geen bekende tenant.
var ErrGeenTenant = errors.New("storage: geen tenant")

// StatusForError zet een fout om naar een HTTP-status:
// ErrNietGevonden -> 404; ErrOngeldigPad, ErrOngeldigeVersie, ErrOngeldigeQuery -> 400; ErrQuotumVol -> 413;
// ErrGeenTenant -> 403; al het andere -> 500. Gebruik errors.Is (ook voor ingepakte fouten).
func StatusForError(err error) int {
	switch {
	case errors.Is(err, ErrNietGevonden):
		return 404
	case errors.Is(err, ErrOngeldigPad), errors.Is(err, ErrOngeldigeVersie), errors.Is(err, ErrOngeldigeQuery):
		return 400
	case errors.Is(err, ErrQuotumVol):
		return 413
	case errors.Is(err, ErrGeenTenant):
		return 403
	default:
		return 500
	}
}

// ParseVersion leest de waarde van ?versie=. Leeg (na trim) -> 0 (nieuwste), geen fout.
// Een geheel getal >= 1 -> dat getal. Alles anders (tekst, 0, negatief) -> (0, ErrOngeldigeVersie).
func ParseVersion(s string) (int, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, nil
	}
	v, err := strconv.Atoi(s)
	if err != nil || v < 1 {
		return 0, ErrOngeldigeVersie
	}
	return v, nil
}

// ParseListQuery leest prefix, limit en offset uit q. prefix: waarde van "prefix" ongewijzigd.
// limit: leeg -> DefaultLimit; groter dan MaxLimit -> MaxLimit; geheel getal < 1 of geen getal -> ErrOngeldigeQuery.
// offset: leeg -> 0; geheel getal < 0 of geen getal -> ErrOngeldigeQuery.
func ParseListQuery(q url.Values) (prefix string, limit, offset int, err error) {
	prefix = q.Get("prefix")

	limit = DefaultLimit
	if raw := q.Get("limit"); raw != "" {
		n, convErr := strconv.Atoi(raw)
		if convErr != nil || n < 1 {
			return "", 0, 0, ErrOngeldigeQuery
		}
		if n > MaxLimit {
			n = MaxLimit
		}
		limit = n
	}

	offset = 0
	if raw := q.Get("offset"); raw != "" {
		n, convErr := strconv.Atoi(raw)
		if convErr != nil || n < 0 {
			return "", 0, 0, ErrOngeldigeQuery
		}
		offset = n
	}

	return prefix, limit, offset, nil
}

// SplitVersionsPath: eindigt p op "/versies" (met een niet-lege rest ervoor), dan (rest, true); anders (p, false).
// Voorbeelden: "a/b/versies" -> ("a/b", true); "versies" -> ("versies", false); "/versies" -> ("/versies", false).
func SplitVersionsPath(p string) (string, bool) {
	const suffix = "/versies"
	if !strings.HasSuffix(p, suffix) {
		return p, false
	}
	base := strings.TrimSuffix(p, suffix)
	if base == "" {
		return p, false
	}
	return base, true
}

// TenantKey geeft de tenant van het verzoek als tekst: platform.TenantFrom(ctx) met ID > 0, anders who.TenantID > 0
// (fmt.Sprint). Is geen van beide bekend: ("", ErrGeenTenant). Neem over uit features/logs/scope.go: TenantKey.
func TenantKey(ctx context.Context, who platform.Principal) (string, error) {
	if tc, ok := platform.TenantFrom(ctx); ok && tc.ID > 0 {
		return fmt.Sprint(tc.ID), nil
	}
	if who.TenantID > 0 {
		return fmt.Sprint(who.TenantID), nil
	}
	return "", ErrGeenTenant
}

// StorageFromEnv maakt de CE-opslag: NewDiskStorage(dataDir, now) met dataDir = getenv("DATA_DIR"), leeg -> "data".
// Is getenv(QuotaEnv) gezet: ParseQuota; bij een fout log.Printf een waarschuwing (zonder te stoppen) en laat het
// standaardquotum; bij succes SetDefaultQuota. now mag nil zijn (NewDiskStorage regelt dat).
func StorageFromEnv(getenv func(string) string, now func() time.Time) *DiskStorage {
	dataDir := getenv("DATA_DIR")
	if dataDir == "" {
		dataDir = "data"
	}
	s := NewDiskStorage(dataDir, now)
	if raw := getenv(QuotaEnv); raw != "" {
		quota, err := ParseQuota(raw)
		if err != nil {
			log.Printf("storage: ongeldig %s (%q), standaardquotum blijft gelden: %v", QuotaEnv, raw, err)
		} else {
			s.SetDefaultQuota(quota)
		}
	}
	return s
}
