package hosttoken

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log"
	"os"
	"strings"
	"testing"
	"time"

	"fosyx-platform/platform"
)

var (
	t0    = time.Date(2026, 12, 8, 10, 0, 0, 0, time.UTC)
	admin = platform.Principal{ID: 1, Username: "root", Role: "admin"}
)

type scene struct {
	f    *fakePVE
	ctx  context.Context
	env  Env
	logs []string
}

func newScene(t *testing.T) *scene {
	t.Helper()
	s := &scene{f: newFakePVE(), env: NewTestEnv(t0)}
	t.Cleanup(s.f.srv.Close)
	rt := Runtime{NewClient: func(c ClientSpec) AdminClient { return NewProxmoxClient(c) }, Log: func(m string) { s.logs = append(s.logs, m) }}
	s.ctx = WithRuntime(context.Background(), rt)
	return s
}

func (s *scene) trust() string { return FormatFingerprint(s.f.srv.Certificate().Raw) }

func (s *scene) input() TokenSetupInput {
	return TokenSetupInput{HostURL: s.f.srv.URL, AdminUser: "root@pam", AdminPassword: adminPW, TrustFingerprint: s.trust()}
}

func (s *scene) run(in TokenSetupInput) (TokenSetupResult, error) {
	return SetupToken(s.ctx, s.env, admin, SetupTokenRequest{Body: in})
}

func TestSetupCreatesEverythingWithDefaults(t *testing.T) {
	s := newScene(t)
	res, err := s.run(s.input())
	if err != nil {
		t.Fatal(err)
	}
	if res.TokenID != "fosyx@pve!core" || res.TokenSecret == "" || !res.ConnectionOK {
		t.Fatalf("resultaat: %+v", res)
	}
	if !s.f.users["fosyx@pve"] {
		t.Error("gebruiker niet aangemaakt")
	}
	for _, p := range RolePrivileges() {
		if !strings.Contains(s.f.roles["FosyxCore"], p) {
			t.Errorf("rol mist %s", p)
		}
	}
	if len(s.f.acls) != 1 || s.f.acls[0].Get("path") != "/" || s.f.acls[0].Get("propagate") != "1" ||
		s.f.acls[0].Get("roles") != "FosyxCore" || s.f.acls[0].Get("users") != "fosyx@pve" {
		t.Errorf("acl: %v", s.f.acls)
	}
	if s.f.privsep["fosyx@pve!core"] != "0" {
		t.Errorf("privsep: %q", s.f.privsep["fosyx@pve!core"])
	}
}

func TestSetupUsesChangedNames(t *testing.T) {
	s := newScene(t)
	in := s.input()
	in.User, in.Role, in.TokenName = "beheer@pve", "MijnRol", "mijn-token"
	res, err := s.run(in)
	if err != nil || res.TokenID != "beheer@pve!mijn-token" {
		t.Fatalf("%+v %v", res, err)
	}
	if _, ok := s.f.tokens["beheer@pve!mijn-token"]; !ok || s.f.roles["MijnRol"] == "" {
		t.Error("gewijzigde namen niet gebruikt")
	}
}

func TestRerunReusesUserAndModifiesExistingRole(t *testing.T) {
	s := newScene(t)
	s.f.users["fosyx@pve"] = true
	s.f.roles["FosyxCore"] = "VM.Audit,Sys.Modify"
	in := s.input()
	if _, err := s.run(in); err != nil {
		t.Fatal(err)
	}
	for _, c := range s.f.calls {
		if c == "POST /access/users" || c == "POST /access/roles" {
			t.Errorf("bestaande gebruiker/rol opnieuw aangemaakt: %s", c)
		}
	}
	if s.f.count("PUT /access/roles/FosyxCore") != 1 {
		t.Error("role modify niet aangeroepen")
	}
	if !strings.Contains(s.f.roles["FosyxCore"], "Datastore.AllocateTemplate") || !strings.Contains(s.f.roles["FosyxCore"], "Sys.Modify") {
		t.Errorf("rechten na modify: %s", s.f.roles["FosyxCore"])
	}
}

func TestExistingTokenGives409ThenReplace(t *testing.T) {
	s := newScene(t)
	in := s.input()
	first, err := s.run(in)
	if err != nil {
		t.Fatal(err)
	}
	calls := len(s.f.calls)
	_, err = s.run(in)
	if !errors.Is(err, ErrTokenExists) {
		t.Fatalf("verwacht token_exists: %v", err)
	}
	for _, c := range s.f.calls[calls:] {
		// Hersteld: POST /access/ticket is alleen de aanmelding en wijzigt niets op de host.
		if c == "POST /access/ticket" {
			continue
		}
		if strings.HasPrefix(c, "POST") || strings.HasPrefix(c, "PUT") || strings.HasPrefix(c, "DELETE") {
			t.Errorf("wijziging bij bestaand token: %s", c)
		}
	}
	in.Replace = true
	second, err := s.run(in)
	if err != nil || second.TokenSecret == first.TokenSecret || !second.ConnectionOK {
		t.Fatalf("replace: %+v %v", second, err)
	}
	if s.f.privsep["fosyx@pve!core"] != "0" {
		t.Error("privsep niet 0")
	}
}

func TestOtherTokenNameAlongsideExisting(t *testing.T) {
	s := newScene(t)
	in := s.input()
	if _, err := s.run(in); err != nil {
		t.Fatal(err)
	}
	in.TokenName = "core2"
	if res, err := s.run(in); err != nil || res.TokenID != "fosyx@pve!core2" {
		t.Fatalf("%+v %v", res, err)
	}
}

func TestWrongPasswordCreatesNothing(t *testing.T) {
	s := newScene(t)
	in := s.input()
	in.AdminPassword = "fout-wachtwoord-123"
	_, err := s.run(in)
	if !errors.Is(err, ErrAdminLogin) {
		t.Fatalf("verwacht aanmelding_mislukt: %v", err)
	}
	if len(s.f.users) != 0 || len(s.f.roles) != 0 || len(s.f.tokens) != 0 || len(s.f.acls) != 0 {
		t.Error("er is toch iets aangemaakt")
	}
}

func TestUntrustedCertificateReportsFingerprintAndCreatesNothing(t *testing.T) {
	s := newScene(t)
	in := s.input()
	in.TrustFingerprint = ""
	_, err := s.run(in)
	var ce CertError
	if !errors.Is(err, ErrCertUntrusted) || !errors.As(err, &ce) || ce.Fingerprint != s.trust() {
		t.Fatalf("verwacht certificaat_onbekend met vingerafdruk: %v", err)
	}
	if !strings.Contains(err.Error(), s.trust()) {
		t.Error("vingerafdruk niet in de melding")
	}
	if len(s.f.calls) != 0 {
		t.Errorf("er is niets verstuurd naar Proxmox: %v", s.f.calls)
	}
	in.TrustFingerprint = strings.ToLower(strings.ReplaceAll(s.trust(), ":", ""))
	if _, err := s.run(in); err != nil {
		t.Errorf("met vingerafdruk (zonder punten, kleine letters): %v", err)
	}
}

func TestWrongFingerprintIsRejected(t *testing.T) {
	s := newScene(t)
	in := s.input()
	in.TrustFingerprint = strings.Repeat("AB:", 31) + "AB"
	if _, err := s.run(in); !errors.Is(err, ErrCertUntrusted) {
		t.Fatalf("verkeerde vingerafdruk moet falen: %v", err)
	}
}

func TestUnreachableHost(t *testing.T) {
	s := newScene(t)
	in := s.input()
	s.f.srv.Close()
	if _, err := s.run(in); !errors.Is(err, ErrHostUnreachable) {
		t.Fatalf("verwacht host_onbereikbaar: %v", err)
	}
}

func TestAdminTokenInsteadOfPassword(t *testing.T) {
	s := newScene(t)
	in := s.input()
	in.AdminPassword = ""
	in.AdminToken = "root@pam!adm=geheim-beheer-token"
	res, err := s.run(in)
	if err != nil || !res.ConnectionOK {
		t.Fatalf("%+v %v", res, err)
	}
	if s.f.count("POST /access/ticket") != 0 {
		t.Error("ticket gevraagd terwijl een beheer-token is gebruikt")
	}
}

func TestInvalidInputIs400BeforeAnyCall(t *testing.T) {
	s := newScene(t)
	for _, in := range []TokenSetupInput{{AdminPassword: "x"}, {HostURL: "ftp://x", AdminPassword: "x"}, {HostURL: "pve"}} {
		_, err := s.run(in)
		var fe FieldError
		if !errors.Is(err, ErrValidation) || !errors.As(err, &fe) {
			t.Errorf("%+v: %v", in, err)
		}
	}
	if len(s.f.calls) != 0 {
		t.Error("netwerkaanroep bij ongeldige invoer")
	}
}

// Het beheerderswachtwoord en -token komen nergens terug: antwoord, fouten, runtime-log en standaardlog (ook bij fouten).
func TestSecretsNeverLeak(t *testing.T) {
	var std bytes.Buffer
	log.SetOutput(&std)
	// Hersteld: SetOutput(nil) liet latere logregels (TLS-fouten van httptest) crashen; terug naar stderr.
	t.Cleanup(func() { log.SetOutput(os.Stderr) })
	s := newScene(t)
	const tok = "root@pam!adm=GEHEIM-BEHEER-TOKEN-42"
	var seen []string
	collect := func(res TokenSetupResult, err error) {
		b, _ := json.Marshal(res)
		seen = append(seen, string(b))
		if err != nil {
			seen = append(seen, err.Error())
		}
	}
	in := s.input()
	collect(s.run(in)) // succes
	collect(s.run(in)) // token_exists
	bad := s.input()
	bad.AdminPassword = adminPW + "x"
	collect(s.run(bad)) // aanmelden mislukt
	un := s.input()
	un.TrustFingerprint = ""
	collect(s.run(un)) // certificaat
	viaTok := s.input()
	viaTok.AdminPassword, viaTok.AdminToken, viaTok.TokenName = "", tok, "andere"
	collect(s.run(viaTok))
	seen = append(seen, s.logs...)
	seen = append(seen, std.String())
	for _, text := range seen {
		if strings.Contains(text, adminPW) || strings.Contains(text, "GEHEIM-BEHEER-TOKEN-42") || strings.Contains(text, adminPW+"x") {
			t.Errorf("geheim gelekt in: %q", text)
		}
	}
}
