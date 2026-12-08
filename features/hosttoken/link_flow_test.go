package hosttoken

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"fosyx-platform/features/hosts"
)

func hostKey(t *testing.T) []byte {
	t.Helper()
	k, err := hosts.ParseKey(strings.Repeat("ab", 32))
	if err != nil {
		t.Fatal(err)
	}
	return k
}

func hostSide(t *testing.T) (context.Context, hosts.Env, []byte) {
	t.Helper()
	key := hostKey(t)
	ctx := hosts.WithRuntime(context.Background(), hosts.Runtime{Adapter: hosts.NewProxmoxAPI(false), Key: key})
	return ctx, hosts.NewTestEnv(t0), key
}

func newPlainScene(t *testing.T) *scene {
	t.Helper()
	f := &fakePVE{password: adminPW, users: map[string]bool{}, roles: map[string]string{}, tokens: map[string]string{}, privsep: map[string]string{}}
	f.srv = httptest.NewServer(http.HandlerFunc(f.serve))
	t.Cleanup(f.srv.Close)
	s := &scene{f: f, env: NewTestEnv(t0)}
	s.ctx = WithRuntime(context.Background(), Runtime{NewClient: func(c ClientSpec) AdminClient { return NewProxmoxClient(c) }})
	return s
}

func noSecretJSON(t *testing.T, secret string, v any) {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	s := string(b)
	for _, bad := range []string{secret, "token_secret", "Token-geheim", "Token-ID", "tokennaam"} {
		if secret != "" && strings.Contains(s, bad) {
			t.Fatalf("antwoord bevat %q: %s", bad, s)
		}
	}
}

// save koppelt zoals de knop: token-setup, check, opslaan, en de host staat online in de lijst.
func save(t *testing.T, s *scene, naam string) hosts.HostView {
	t.Helper()
	in := TokenSetupInput{HostURL: s.f.srv.URL, AdminUser: "root@pam", AdminPassword: adminPW}
	if cert := s.f.srv.Certificate(); cert != nil {
		in.TrustFingerprint = FormatFingerprint(cert.Raw)
	}
	res, err := s.run(in)
	if err != nil {
		t.Fatal(err)
	}
	ctx, env, key := hostSide(t)
	body := hosts.HostInput{
		Naam: naam, Adres: s.f.srv.URL, TokenID: res.TokenID, TokenSecret: res.TokenSecret,
		ZelfondertekendAccepteren: true,
	}
	checked, err := hosts.CheckHostConnection(ctx, env, admin, hosts.CheckHostConnectionRequest{Body: body})
	if err != nil {
		t.Fatal(err)
	}
	noSecretJSON(t, res.TokenSecret, checked)
	view, err := hosts.CreateHost(ctx, env, admin, hosts.CreateHostRequest{Body: body})
	if err != nil {
		t.Fatal(err)
	}
	noSecretJSON(t, res.TokenSecret, view)
	if view.Status != hosts.StatusOnline {
		t.Fatalf("status: %+v", view)
	}
	list, err := hosts.ListHosts(ctx, env, admin, hosts.ListHostsRequest{})
	if err != nil || len(list) != 1 || list[0].ID != view.ID || list[0].Status != hosts.StatusOnline || list[0].Naam != view.Naam {
		t.Fatalf("lijst: %+v %v", list, err)
	}
	noSecretJSON(t, res.TokenSecret, list)
	stored, err := env.Store.GetHost(ctx, view.ID)
	if err != nil || strings.Contains(stored.TokenSecretEnc, res.TokenSecret) {
		t.Fatal("token niet versleuteld opgeslagen")
	}
	if got, err := hosts.DecryptSecret(key, stored.TokenSecretEnc); err != nil || got != res.TokenSecret {
		t.Fatalf("ontsleutelen: %q %v", got, err)
	}
	ticket := strings.Index(strings.Join(s.f.calls, "\n"), "POST /access/ticket")
	users := strings.Index(strings.Join(s.f.calls, "\n"), "POST /access/users")
	nodes := strings.Index(strings.Join(s.f.calls, "\n"), "GET /nodes")
	if ticket < 0 || users < ticket || nodes < users {
		t.Fatalf("volgorde op de nep-Proxmox: %v", s.f.calls)
	}
	return view
}

func TestLinkFlowTLSUsesNodeNameAndListsOnline(t *testing.T) {
	s := newScene(t)
	view := save(t, s, "")
	if view.Naam != "pve1" {
		t.Fatalf("lege naam moet de nodenaam zijn: %+v", view)
	}
}

func TestLinkFlowPlainHTTPUsesGivenName(t *testing.T) {
	s := newPlainScene(t)
	view := save(t, s, "Werkplek")
	if view.Naam != "Werkplek" {
		t.Fatalf("ingevulde naam: %+v", view)
	}
}

func TestLinkFlowWrongPasswordStoresNothing(t *testing.T) {
	s := newScene(t)
	in := s.input()
	in.AdminPassword = "fout-wachtwoord"
	_, err := s.run(in)
	if !errors.Is(err, ErrAdminLogin) || strings.Contains(err.Error(), "fout-wachtwoord") {
		t.Fatalf("%v", err)
	}
	if len(s.f.users) != 0 || len(s.f.tokens) != 0 {
		t.Fatal("toch iets aangemaakt op Proxmox")
	}
	_, env, _ := hostSide(t)
	if n, err := env.Store.CountHost(context.Background()); err != nil || n != 0 {
		t.Fatalf("host opgeslagen: %d %v", n, err)
	}
}

func TestLinkFlowUnknownCertAsksAndStoresNothingUntilYes(t *testing.T) {
	s := newScene(t)
	in := s.input()
	in.TrustFingerprint = ""
	_, err := s.run(in)
	var ce CertError
	if !errors.Is(err, ErrCertUntrusted) || !errors.As(err, &ce) || ce.Fingerprint == "" {
		t.Fatalf("%v", err)
	}
	if len(s.f.calls) != 0 || len(s.f.tokens) != 0 {
		t.Fatalf("toch verkeer of een token: %v", s.f.calls)
	}
	in.TrustFingerprint = ce.Fingerprint
	if _, err := s.run(in); err != nil {
		t.Fatal(err)
	}
}

func TestLinkFlowExistingTokenStaysUntilReplace(t *testing.T) {
	s := newScene(t)
	in := s.input()
	first, err := s.run(in)
	if err != nil {
		t.Fatal(err)
	}
	before := s.f.tokens["fosyx@pve!core"]
	if _, err := s.run(in); !errors.Is(err, ErrTokenExists) {
		t.Fatalf("verwacht bestaand token: %v", err)
	}
	if s.f.tokens["fosyx@pve!core"] != before || s.f.tokens["fosyx@pve!core"] != first.TokenSecret {
		t.Fatal("token gewijzigd terwijl Nee gekozen is")
	}
	_, env, _ := hostSide(t)
	if n, _ := env.Store.CountHost(context.Background()); n != 0 {
		t.Fatal("host opgeslagen zonder vervanging")
	}
	in.Replace = true
	second, err := s.run(in)
	if err != nil || second.TokenSecret == first.TokenSecret {
		t.Fatalf("vervangen: %+v %v", second, err)
	}
}
