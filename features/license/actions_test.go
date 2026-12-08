package license

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"fosyx-platform/platform"
)

var admin = platform.Principal{Username: "boss", Role: "admin"}

// newLicEnv maakt een Env met Redis-nep en een ingestelde privésleutel (PEM-waarde); geeft ook de publieke sleutel.
func newLicEnv(t *testing.T) (Env, ed25519.PublicKey) {
	t.Helper()
	env := NewTestEnv(issueNow)
	env.Deps.KV = platform.NewMemoryKV(env.Now)
	priv := testPrivateKey()
	pemBytes, err := MarshalPrivateKeyPEM(priv)
	if err != nil {
		t.Fatal(err)
	}
	setLicenseSources(t, string(pemBytes))
	return env, priv.Public().(ed25519.PublicKey)
}

// setLicenseSources vervangt LICENSE_PRIVATE_KEY en de willekeurbron tot het einde van de test.
func setLicenseSources(t *testing.T, value string) {
	t.Helper()
	oldEnv, oldRand := LookupEnv, RandSource
	t.Cleanup(func() { LookupEnv, RandSource = oldEnv, oldRand })
	LookupEnv = func(k string) string {
		if k == PrivateKeyEnvName {
			return value
		}
		return ""
	}
	b := make([]byte, 8*50)
	for i := range b {
		b[i] = byte(i*7 + 1)
	}
	RandSource = bytes.NewReader(b)
}

func issue(t *testing.T, env Env, customer, expires string, nodes int) LicenseView {
	t.Helper()
	v, err := IssueLicense(context.Background(), env, admin, IssueLicenseRequest{
		Body: CreateLicenseInput{Customer: customer, ExpiresAt: expires, MaxNodes: nodes}})
	if err != nil {
		t.Fatalf("IssueLicense: %v", err)
	}
	return v
}

func TestIssueLicenseReturnsKeyThatVerifies(t *testing.T) {
	env, pub := newLicEnv(t)
	v := issue(t, env, "Acme", "2027-12-31", 3)
	if v.ID != 1 || v.Key == "" || v.Status != LicenseActive {
		t.Fatalf("view = %+v", v)
	}
	res := Verify(v.Key, pub, issueNow)
	if res.Status != StatusValid {
		t.Fatalf("status = %s", res.Status)
	}
	p := res.Payload
	if p.Customer != "Acme" || p.MaxNodes != 3 || p.KeyID != v.KeyID || p.KeyID == "" {
		t.Errorf("payload = %+v", p)
	}
	wantExp := time.Date(2027, 12, 31, 23, 59, 59, 0, time.UTC)
	if !p.ExpiresAt.Equal(wantExp) || !p.IssuedAt.Equal(issueNow) {
		t.Errorf("tijden = %v / %v", p.IssuedAt, p.ExpiresAt)
	}
	second := issue(t, env, "Beta", "2027-01-01", 1)
	if second.ID != 2 || second.KeyID == v.KeyID {
		t.Errorf("tweede licentie = %+v", second)
	}
}

func TestIssueLicenseInvalidBodyExplainsEachField(t *testing.T) {
	env, _ := newLicEnv(t)
	_, err := IssueLicense(context.Background(), env, admin, IssueLicenseRequest{
		Body: CreateLicenseInput{Customer: "Acme", ExpiresAt: "2020-01-01", MaxNodes: 0}})
	if !errors.Is(err, ErrValidation) {
		t.Fatalf("err = %v", err)
	}
	for _, f := range []string{"max_nodes", "expires_at"} {
		if !strings.Contains(err.Error(), f+":") {
			t.Errorf("uitleg voor %s ontbreekt: %v", f, err)
		}
	}
	page, _ := ListLicenses(context.Background(), env, admin, ListLicensesRequest{})
	if page.Total != 0 {
		t.Error("een ongeldige invoer mag niets opslaan")
	}
}

func TestIssueLicenseWithoutPrivateKeyIsNotConfigured(t *testing.T) {
	env, _ := newLicEnv(t)
	for name, val := range map[string]string{
		"leeg":           "",
		"onbestaand pad": filepath.Join(t.TempDir(), "weg.pem"),
		"rommel":         "-----BEGIN PRIVATE KEY-----\nxx\n-----END PRIVATE KEY-----",
	} {
		setLicenseSources(t, val)
		_, err := IssueLicense(context.Background(), env, admin, IssueLicenseRequest{
			Body: CreateLicenseInput{Customer: "Acme", ExpiresAt: "2027-12-31", MaxNodes: 3}})
		if !errors.Is(err, ErrNotConfigured) {
			t.Errorf("%s: err = %v", name, err)
		}
	}
}

func TestIssueLicenseValidationComesBeforeConfiguration(t *testing.T) {
	env, _ := newLicEnv(t)
	setLicenseSources(t, "")
	_, err := IssueLicense(context.Background(), env, admin, IssueLicenseRequest{Body: CreateLicenseInput{}})
	if !errors.Is(err, ErrValidation) {
		t.Errorf("err = %v", err)
	}
}

func TestIssueLicenseAcceptsPrivateKeyFilePath(t *testing.T) {
	env, pub := newLicEnv(t)
	pemBytes, _ := MarshalPrivateKeyPEM(testPrivateKey())
	path := filepath.Join(t.TempDir(), "priv.pem")
	if err := os.WriteFile(path, pemBytes, 0o600); err != nil {
		t.Fatal(err)
	}
	setLicenseSources(t, path)
	v := issue(t, env, "Acme", "2027-12-31", 1)
	if Verify(v.Key, pub, issueNow).Status != StatusValid {
		t.Error("sleutel uit pad moet geldig zijn")
	}
}

func TestListLicensesPagesNewestFirstWithoutPrivateKey(t *testing.T) {
	env, _ := newLicEnv(t)
	for _, c := range []string{"A", "B", "C"} {
		issue(t, env, c, "2027-12-31", 1)
	}
	page, err := ListLicenses(context.Background(), env, admin, ListLicensesRequest{Limit: 2})
	if err != nil {
		t.Fatal(err)
	}
	if page.Total != 3 || page.Limit != 2 || len(page.Items) != 2 || page.Items[0].Customer != "C" || page.Items[1].Customer != "B" {
		t.Fatalf("pagina = %+v", page)
	}
	raw, _ := json.Marshal(page)
	if strings.Contains(string(raw), "PRIVATE") || strings.Contains(strings.ToLower(string(raw)), "private") {
		t.Errorf("privésleutel in lijst: %s", raw)
	}
	rest, _ := ListLicenses(context.Background(), env, admin, ListLicensesRequest{Limit: 2, Offset: 2})
	if len(rest.Items) != 1 || rest.Items[0].Customer != "A" || rest.Offset != 2 {
		t.Errorf("tweede pagina = %+v", rest)
	}
}

func TestListLicensesEmptyIsNonNilAndBadPagingIsValidation(t *testing.T) {
	env, _ := newLicEnv(t)
	page, err := ListLicenses(context.Background(), env, admin, ListLicensesRequest{})
	if err != nil || page.Items == nil || page.Limit != DefaultListLimit {
		t.Errorf("page = %+v err = %v", page, err)
	}
	_, err = ListLicenses(context.Background(), env, admin, ListLicensesRequest{Limit: 1000})
	if !errors.Is(err, ErrValidation) || !strings.Contains(err.Error(), "limit") {
		t.Errorf("err = %v", err)
	}
}

func TestGetLicenseReturnsViewOrNotFound(t *testing.T) {
	env, _ := newLicEnv(t)
	made := issue(t, env, "Acme", "2027-12-31", 2)
	got, err := GetLicense(context.Background(), env, admin, GetLicenseRequest{ID: made.ID})
	if err != nil || got.Customer != "Acme" || got.Key != made.Key {
		t.Errorf("got = %+v err = %v", got, err)
	}
	if _, err := GetLicense(context.Background(), env, admin, GetLicenseRequest{ID: 99}); !errors.Is(err, ErrNotFound) {
		t.Errorf("err = %v", err)
	}
}

func TestRevokeLicenseIsRegistrationOnlyAndIdempotent(t *testing.T) {
	env, pub := newLicEnv(t)
	made := issue(t, env, "Acme", "2027-12-31", 2)
	v, err := RevokeLicense(context.Background(), env, admin, RevokeLicenseRequest{ID: made.ID})
	if err != nil || v.Status != LicenseRevoked || v.RevokedAt == nil {
		t.Fatalf("v = %+v err = %v", v, err)
	}
	again, err := RevokeLicense(context.Background(), env, admin, RevokeLicenseRequest{ID: made.ID})
	if err != nil || !again.RevokedAt.Equal(*v.RevokedAt) {
		t.Errorf("herhaald intrekken: %+v %v", again, err)
	}
	got, _ := GetLicense(context.Background(), env, admin, GetLicenseRequest{ID: made.ID})
	if got.Status != LicenseRevoked {
		t.Errorf("status na GET = %s", got.Status)
	}
	if Verify(made.Key, pub, issueNow).Status != StatusValid {
		t.Error("offline verificatie kent geen intrekking")
	}
	if _, err := RevokeLicense(context.Background(), env, admin, RevokeLicenseRequest{ID: 42}); !errors.Is(err, ErrNotFound) {
		t.Errorf("onbekend id: %v", err)
	}
}
