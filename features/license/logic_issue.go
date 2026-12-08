package license

import (
	"crypto/ed25519"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"
)

// FieldError is een validatiefout met een uitleg per veld ("max_nodes: must be at least 1").
// errors.Is(err, ErrValidation) is true (400). Error() bevat bewust niet de tekst "validation failed",
// zodat de veldnamen in het antwoord blijven.
type FieldError struct {
	Fields map[string]string
}

func (e FieldError) Error() string {
	keys := make([]string, 0, len(e.Fields))
	for k := range e.Fields {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		parts = append(parts, k+": "+e.Fields[k])
	}
	return strings.Join(parts, "; ")
}

// Is laat errors.Is(e, ErrValidation) slagen.
func (e FieldError) Is(target error) bool { return target == ErrValidation }

// NewLicenseRecord maakt het Redis-record bij een ondertekende payload en de sleutel. ID blijft 0, RevokedAt nil.
func NewLicenseRecord(p Payload, key string) LicenseRecord {
	return LicenseRecord{
		Customer: p.Customer, MaxNodes: p.MaxNodes, KeyID: p.KeyID,
		IssuedAt: p.IssuedAt, ExpiresAt: p.ExpiresAt, Key: key,
	}
}

// RevokeRecord zet RevokedAt op now (een kopie van now). Is het record al ingetrokken, dan blijft de oude RevokedAt staan.
func RevokeRecord(rec LicenseRecord, now time.Time) LicenseRecord {
	if rec.RevokedAt == nil {
		t := now
		rec.RevokedAt = &t
	}
	return rec
}

// PageLicenses bouwt een LicensePage; nil items worden een lege (niet-nil) slice.
func PageLicenses(items []LicenseView, total, limit, offset int) LicensePage {
	if items == nil {
		items = []LicenseView{}
	}
	return LicensePage{Items: items, Total: total, Limit: limit, Offset: offset}
}

// ValidateCreateLicense controleert de body van POST /api/v1/licenses en geeft een kaart veldnaam -> uitleg
// (leeg als alles goed is). Velden: "customer" (leeg na TrimSpace -> "required"), "max_nodes" (< 1 -> "must be at least 1"),
// "expires_at" (leeg -> "required"; geen geldige datum YYYY-MM-DD, of niet na now volgens ParseExpires ->
// "must be a date YYYY-MM-DD in the future"). Alle fouten tegelijk teruggeven, niet alleen de eerste.
// Hersteld: de functie was nog een TODO-stub en is nu volledig uitgeschreven.
func ValidateCreateLicense(in CreateLicenseInput, now time.Time) map[string]string {
	errs := map[string]string{}
	if strings.TrimSpace(in.Customer) == "" {
		errs["customer"] = "required"
	}
	if in.MaxNodes < 1 {
		errs["max_nodes"] = "must be at least 1"
	}
	if strings.TrimSpace(in.ExpiresAt) == "" {
		errs["expires_at"] = "required"
	} else if _, err := ParseExpires(in.ExpiresAt, now); err != nil {
		errs["expires_at"] = "must be a date YYYY-MM-DD in the future"
	}
	return errs
}

// LoadPrivateKey leest de ed25519-privésleutel uit value (de waarde van LICENSE_PRIVATE_KEY). value wordt getrimd.
// Leeg -> fout "LICENSE_PRIVATE_KEY is not set". Bevat value de tekst "-----BEGIN", dan is het zelf de PEM
// (ook als \n letterlijk als twee tekens \ en n erin staat: vervang dat eerst door een echte nieuwe regel);
// anders is het een bestandspad: lees het met readFile (fout noemt het pad). Daarna ParsePrivateKeyPEM.
func LoadPrivateKey(value string, readFile func(string) ([]byte, error)) (ed25519.PrivateKey, error) {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return nil, errors.New("LICENSE_PRIVATE_KEY is not set")
	}
	if strings.Contains(trimmed, "-----BEGIN") {
		trimmed = strings.ReplaceAll(trimmed, `\n`, "\n")
		return ParsePrivateKeyPEM([]byte(trimmed))
	}
	data, err := readFile(trimmed)
	if err != nil {
		return nil, fmt.Errorf("reading %s: %w", trimmed, err)
	}
	return ParsePrivateKeyPEM(data)
}

// ToLicenseView zet rec om naar LicenseView (alle velden over, inclusief Key en RevokedAt) met Status:
// LicenseRevoked als RevokedAt gezet is; anders LicenseExpired als now niet voor ExpiresAt ligt; anders LicenseActive.
func ToLicenseView(rec LicenseRecord, now time.Time) LicenseView {
	var status string
	if rec.RevokedAt != nil {
		status = LicenseRevoked
	} else if !now.Before(rec.ExpiresAt) {
		status = LicenseExpired
	} else {
		status = LicenseActive
	}
	return LicenseView{
		ID:        rec.ID,
		Customer:  rec.Customer,
		MaxNodes:  rec.MaxNodes,
		KeyID:     rec.KeyID,
		IssuedAt:  rec.IssuedAt,
		ExpiresAt: rec.ExpiresAt,
		Status:    status,
		RevokedAt: rec.RevokedAt,
		Key:       rec.Key,
	}
}

// ValidatePaging geeft (limit, offset, fouten). limit 0 wordt DefaultListLimit; limit < 0 of > MaxListLimit geeft
// fouten["limit"] = "must be between 1 and 200"; offset < 0 geeft fouten["offset"] = "must be 0 or greater".
// De fouten-kaart is nil als alles goed is.
func ValidatePaging(limit, offset int) (int, int, map[string]string) {
	errs := map[string]string{}
	if limit == 0 {
		limit = DefaultListLimit
	} else if limit < 0 || limit > MaxListLimit {
		errs["limit"] = "must be between 1 and 200"
	}
	if offset < 0 {
		errs["offset"] = "must be 0 or greater"
	}
	if len(errs) > 0 {
		return 0, 0, errs
	}
	return limit, offset, nil
}
