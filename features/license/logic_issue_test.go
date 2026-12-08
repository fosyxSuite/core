package license

import (
	"crypto/ed25519"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

var issueNow = time.Date(2026, 12, 5, 12, 0, 0, 0, time.UTC)

func testPrivateKey() ed25519.PrivateKey {
	seed := make([]byte, ed25519.SeedSize)
	for i := range seed {
		seed[i] = byte(i + 1)
	}
	return ed25519.NewKeyFromSeed(seed)
}

func TestValidateCreateLicense(t *testing.T) {
	tests := []struct {
		name string
		in   CreateLicenseInput
		want []string // velden met een fout
	}{
		{"goed", CreateLicenseInput{"Acme", "2027-12-31", 3}, nil},
		{"alles fout", CreateLicenseInput{" ", "2020-01-01", 0}, []string{"customer", "expires_at", "max_nodes"}},
		{"max_nodes nul en datum verleden", CreateLicenseInput{"Acme", "2020-01-01", 0}, []string{"expires_at", "max_nodes"}},
		{"datum leeg", CreateLicenseInput{"Acme", "", 1}, []string{"expires_at"}},
		{"datum geen datum", CreateLicenseInput{"Acme", "31-12-2027", 1}, []string{"expires_at"}},
		{"vandaag is al voorbij het einde niet", CreateLicenseInput{"Acme", "2026-12-05", 1}, nil},
		{"gisteren", CreateLicenseInput{"Acme", "2026-12-04", 1}, []string{"expires_at"}},
		{"negatieve nodes", CreateLicenseInput{"Acme", "2027-01-01", -2}, []string{"max_nodes"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := ValidateCreateLicense(tc.in, issueNow)
			if len(got) != len(tc.want) {
				t.Fatalf("velden = %v, wil %v", got, tc.want)
			}
			for _, f := range tc.want {
				if got[f] == "" {
					t.Errorf("veld %q mist uitleg: %v", f, got)
				}
			}
		})
	}
}

func TestLoadPrivateKeyFromPEMValuePathAndErrors(t *testing.T) {
	priv := testPrivateKey()
	pemBytes, err := MarshalPrivateKeyPEM(priv)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "priv.pem")
	if err := os.WriteFile(path, pemBytes, 0o600); err != nil {
		t.Fatal(err)
	}
	escaped := strings.ReplaceAll(strings.TrimSpace(string(pemBytes)), "\n", `\n`)

	for name, val := range map[string]string{
		"waarde":         string(pemBytes),
		"waarde met \\n": escaped,
		"pad":            "  " + path + "\n",
	} {
		got, err := LoadPrivateKey(val, os.ReadFile)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if !got.Equal(priv) {
			t.Errorf("%s: andere sleutel", name)
		}
	}
	if _, err := LoadPrivateKey("   ", os.ReadFile); err == nil {
		t.Error("lege waarde moet een fout geven")
	}
	_, err = LoadPrivateKey(filepath.Join(dir, "nope.pem"), os.ReadFile)
	if err == nil || !strings.Contains(err.Error(), "nope.pem") {
		t.Errorf("fout moet het pad noemen: %v", err)
	}
	if _, err := LoadPrivateKey("-----BEGIN PRIVATE KEY-----\nxx\n-----END PRIVATE KEY-----", os.ReadFile); err == nil {
		t.Error("ongeldige PEM moet een fout geven")
	}
	unread := func(string) ([]byte, error) { return nil, errors.New("boem") }
	if _, err := LoadPrivateKey("/x/y.pem", unread); err == nil {
		t.Error("leesfout moet doorkomen")
	}
}

func TestToLicenseViewStatusPriority(t *testing.T) {
	rev := issueNow.Add(-time.Hour)
	base := LicenseRecord{ID: 4, Customer: "Acme", MaxNodes: 3, KeyID: "k", Key: "a.b",
		IssuedAt: issueNow.Add(-24 * time.Hour), ExpiresAt: issueNow.Add(24 * time.Hour)}
	expired := base
	expired.ExpiresAt = issueNow
	revokedExpired := expired
	revokedExpired.RevokedAt = &rev
	revoked := base
	revoked.RevokedAt = &rev

	tests := []struct {
		name string
		rec  LicenseRecord
		want string
	}{
		{"actief", base, LicenseActive},
		{"verlopen op het moment zelf", expired, LicenseExpired},
		{"ingetrokken gaat voor verlopen", revokedExpired, LicenseRevoked},
		{"ingetrokken", revoked, LicenseRevoked},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			v := ToLicenseView(tc.rec, issueNow)
			if v.Status != tc.want {
				t.Errorf("status = %q, wil %q", v.Status, tc.want)
			}
			if v.ID != 4 || v.Customer != "Acme" || v.MaxNodes != 3 || v.KeyID != "k" || v.Key != "a.b" {
				t.Errorf("velden niet overgenomen: %+v", v)
			}
		})
	}
	if v := ToLicenseView(revoked, issueNow); v.RevokedAt == nil || !v.RevokedAt.Equal(rev) {
		t.Errorf("RevokedAt niet overgenomen: %+v", v.RevokedAt)
	}
}

func TestValidatePaging(t *testing.T) {
	tests := []struct {
		name          string
		limit, offset int
		wantLimit     int
		wantOffset    int
		errFields     []string
	}{
		{"standaard", 0, 0, DefaultListLimit, 0, nil},
		{"limit 10", 10, 5, 10, 5, nil},
		{"max", MaxListLimit, 0, MaxListLimit, 0, nil},
		{"te groot", MaxListLimit + 1, 0, 0, 0, []string{"limit"}},
		{"negatief", -1, -1, 0, 0, []string{"limit", "offset"}},
		{"offset negatief", 5, -3, 0, 0, []string{"offset"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			l, o, fields := ValidatePaging(tc.limit, tc.offset)
			if len(fields) != len(tc.errFields) {
				t.Fatalf("fouten = %v, wil %v", fields, tc.errFields)
			}
			for _, f := range tc.errFields {
				if fields[f] == "" {
					t.Errorf("veld %q mist", f)
				}
			}
			if tc.errFields == nil && (l != tc.wantLimit || o != tc.wantOffset) {
				t.Errorf("(%d,%d), wil (%d,%d)", l, o, tc.wantLimit, tc.wantOffset)
			}
		})
	}
}

func TestNewLicenseRecordRevokeRecordAndPageLicenses(t *testing.T) {
	p := Payload{Customer: "Acme", IssuedAt: issueNow, ExpiresAt: issueNow.Add(time.Hour), MaxNodes: 2, KeyID: "abc"}
	rec := NewLicenseRecord(p, "x.y")
	if rec.ID != 0 || rec.Customer != "Acme" || rec.MaxNodes != 2 || rec.KeyID != "abc" || rec.Key != "x.y" || rec.RevokedAt != nil {
		t.Errorf("record = %+v", rec)
	}
	first := RevokeRecord(rec, issueNow)
	if first.RevokedAt == nil || !first.RevokedAt.Equal(issueNow) {
		t.Fatalf("niet ingetrokken: %+v", first)
	}
	if rec.RevokedAt != nil {
		t.Error("origineel mag niet wijzigen")
	}
	again := RevokeRecord(first, issueNow.Add(time.Hour))
	if !again.RevokedAt.Equal(issueNow) {
		t.Error("een tweede intrekking moet de eerste tijd houden")
	}
	pg := PageLicenses(nil, 0, 50, 0)
	if pg.Items == nil || len(pg.Items) != 0 || pg.Limit != 50 {
		t.Errorf("pagina = %+v", pg)
	}
	pg = PageLicenses([]LicenseView{{ID: 1}}, 7, 1, 2)
	if len(pg.Items) != 1 || pg.Total != 7 || pg.Offset != 2 {
		t.Errorf("pagina = %+v", pg)
	}
}

func TestFieldErrorIsValidationAndNamesFields(t *testing.T) {
	err := error(FieldError{Fields: map[string]string{"max_nodes": "must be at least 1", "customer": "required"}})
	if !errors.Is(err, ErrValidation) {
		t.Error("moet ErrValidation zijn")
	}
	if got := err.Error(); got != "customer: required; max_nodes: must be at least 1" {
		t.Errorf("tekst = %q", got)
	}
}
