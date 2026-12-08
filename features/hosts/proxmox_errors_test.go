package hosts

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

const geheim = "GEHEIM-X-4711"

// pveHandler is een nep-Proxmox: nodes geeft pve1, status een leeg object, de rest een lege lijst.
func pveHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	switch {
	case strings.HasSuffix(r.URL.Path, "/nodes"):
		_, _ = w.Write([]byte(`{"data":[{"node":"pve1"}]}`))
	case strings.HasSuffix(r.URL.Path, "/status"):
		_, _ = w.Write([]byte(`{"data":{}}`))
	default:
		_, _ = w.Write([]byte(`{"data":[]}`))
	}
}

func fixedServer(status int, body string) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
}

func inputFor(url string) HostInput {
	return HostInput{Naam: "pve1", Adres: url, TokenID: "root@pam!core", TokenSecret: geheim}
}

func realEnv() (context.Context, Env) {
	ctx := WithRuntime(context.Background(), Runtime{Adapter: NewProxmoxAPI(false), Key: testKey})
	return ctx, NewTestEnv(t0)
}

func check(ctx context.Context, env Env, in HostInput) error {
	_, err := CheckHostConnection(ctx, env, admin, CheckHostConnectionRequest{Body: in})
	return err
}

func noSecret(t *testing.T, err error) {
	t.Helper()
	if err != nil && strings.Contains(err.Error(), geheim) {
		t.Fatalf("geheim in melding: %v", err)
	}
}

func TestProxmoxStatusCodes(t *testing.T) {
	cases := []struct {
		name   string
		status int
		body   string
		want   error
		forb   bool
	}{
		{"401", 401, "", ErrTokenInvalid, false},
		{"403", 403, "", ErrTokenForbidden, false},
		{"500", 500, "", ErrProxmoxStatus, false},
		{"404", 404, "", ErrProxmoxStatus, false},
		{"lege nodelijst", 200, `{"data":[]}`, ErrTokenForbidden, false},
	}
	for _, c := range cases {
		srv := fixedServer(c.status, c.body)
		err := NewProxmoxAPI(false).Check(context.Background(), conn(srv, geheim))
		srv.Close()
		if !errors.Is(err, c.want) {
			t.Errorf("%s: %v", c.name, err)
		}
		noSecret(t, err)
	}
}

func TestProxmoxStatusMessageHasStatus(t *testing.T) {
	srv := fixedServer(500, "")
	defer srv.Close()
	err := NewProxmoxAPI(false).Check(context.Background(), conn(srv, geheim))
	if err == nil || err.Error() != "proxmox_status: Op dit adres antwoordt geen Proxmox (HTTP 500). Controleer het adres en de poort." {
		t.Fatalf("%v", err)
	}
}

func TestProxmoxRefusedAndTimeoutAreNoConnection(t *testing.T) {
	srv := fixedServer(200, "")
	c := conn(srv, geheim)
	srv.Close()
	err := NewProxmoxAPI(false).Check(context.Background(), c)
	want := "geen_verbinding: Geen verbinding met " + c.Address + " (poort dicht of host uit)."
	if !errors.Is(err, ErrNoConnection) || err.Error() != want {
		t.Fatalf("geweigerd: %v", err)
	}
	slow := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { time.Sleep(300 * time.Millisecond) }))
	defer slow.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	err = NewProxmoxAPI(false).Check(ctx, conn(slow, geheim))
	if !errors.Is(err, ErrNoConnection) {
		t.Fatalf("time-out: %v", err)
	}
	noSecret(t, err)
}

func TestProxmoxUntrustedCertificate(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(pveHandler))
	defer srv.Close()
	c := conn(srv, geheim)
	err := NewProxmoxAPI(false).Check(context.Background(), c)
	if !errors.Is(err, ErrCertUntrusted) || !strings.HasPrefix(err.Error(), "certificaat_onbetrouwbaar: Het certificaat van "+c.Address+" wordt niet vertrouwd") {
		t.Fatalf("zonder accepteren: %v", err)
	}
	noSecret(t, err)
	c.SkipTLSVerify = true
	if err := NewProxmoxAPI(false).Check(context.Background(), c); err != nil {
		t.Fatalf("met accepteren: %v", err)
	}
}

func TestCheckActionTLSWithAndWithoutAccept(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(pveHandler))
	defer srv.Close()
	ctx, env := realEnv()
	in := inputFor(srv.URL)
	err := check(ctx, env, in)
	if !errors.Is(err, ErrCertUntrusted) {
		t.Fatalf("%v", err)
	}
	noSecret(t, err)
	in.ZelfondertekendAccepteren = true
	if err := check(ctx, env, in); err != nil {
		t.Fatalf("met vinkje: %v", err)
	}
}

func TestCheckActionMapsEveryCase(t *testing.T) {
	cases := []struct {
		name   string
		status int
		body   string
		want   error
	}{
		{"401 is token_ongeldig", 401, "", ErrTokenInvalid},
		{"403 is token_geen_rechten", 403, "", ErrTokenNoRights},
		{"lege nodelijst is token_geen_rechten", 200, `{"data":[]}`, ErrTokenNoRights},
		{"500 is proxmox_status", 500, "", ErrProxmoxStatus},
		{"404 is proxmox_status met status", 404, "", ErrProxmoxStatus},
	}
	for _, c := range cases {
		srv := fixedServer(c.status, c.body)
		ctx, env := realEnv()
		err := check(ctx, env, inputFor(srv.URL))
		srv.Close()
		if !errors.Is(err, c.want) {
			t.Errorf("%s: %v", c.name, err)
		}
		if c.status == 404 && (err == nil || !strings.Contains(err.Error(), "Op dit adres antwoordt geen Proxmox (HTTP 404). Controleer het adres en de poort.")) {
			t.Errorf("404-melding: %v", err)
		}
		if c.want == ErrTokenNoRights && errors.Is(err, ErrTokenInvalid) {
			t.Errorf("%s: mag niet als token_ongeldig tellen", c.name)
		}
		noSecret(t, err)
	}
}

func TestCheckActionRefusedIsNoConnection(t *testing.T) {
	srv := fixedServer(200, "")
	in := inputFor(srv.URL)
	srv.Close()
	ctx, env := realEnv()
	err := check(ctx, env, in)
	if !errors.Is(err, ErrNoConnection) || errors.Is(err, ErrHostUnreachable) {
		t.Fatalf("%v", err)
	}
	noSecret(t, err)
}

func TestCheckActionDNSFailureNamesHostWithoutPort(t *testing.T) {
	fake := &FakeAdapter{CheckE: ClassifyTransportError(&url_DNS, "https://nope.invalid:8006")}
	ctx := WithRuntime(context.Background(), Runtime{Adapter: fake, Key: testKey})
	err := check(ctx, NewTestEnv(t0), inputFor("https://nope.invalid:8006"))
	if !errors.Is(err, ErrHostNotFound) || err.Error() != "host_niet_gevonden: Hostnaam nope.invalid is niet te vinden." {
		t.Fatalf("%v", err)
	}
}

func TestCreateHostWithTokenWithoutRightsIsStored(t *testing.T) {
	for name, srv := range map[string]*httptest.Server{
		"403":  fixedServer(403, ""),
		"leeg": fixedServer(200, `{"data":[]}`),
	} {
		ctx, env := realEnv()
		v, err := create(ctx, env, inputFor(srv.URL))
		srv.Close()
		if err != nil || v.ID == 0 {
			t.Errorf("%s: %+v %v", name, v, err)
		}
	}
}

func TestCreateHostErrorsStoreNothing(t *testing.T) {
	cases := map[string]*httptest.Server{
		"401": fixedServer(401, ""),
		"500": fixedServer(500, ""),
		"tls": httptest.NewTLSServer(http.HandlerFunc(pveHandler)),
	}
	want := map[string]error{"401": ErrTokenInvalid, "500": ErrProxmoxStatus, "tls": ErrCertUntrusted}
	for name, srv := range cases {
		ctx, env := realEnv()
		_, err := create(ctx, env, inputFor(srv.URL))
		srv.Close()
		if !errors.Is(err, want[name]) {
			t.Errorf("%s: %v", name, err)
		}
		noSecret(t, err)
		if n, _ := env.Store.CountHost(ctx); n != 0 {
			t.Errorf("%s: %d hosts opgeslagen", name, n)
		}
	}
}

func TestCreateHostSelfSignedIsRememberedForLaterConnections(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(pveHandler))
	defer srv.Close()
	ctx, env := realEnv()
	in := inputFor(srv.URL)
	in.ZelfondertekendAccepteren = true
	v, err := create(ctx, env, in)
	if err != nil {
		t.Fatal(err)
	}
	h, _ := env.Store.GetHost(ctx, v.ID)
	if !h.SelfSigned {
		t.Fatal("zelfondertekend niet opgeslagen")
	}
	d, err := GetHost(ctx, env, admin, GetHostRequest{ID: v.ID})
	if err != nil || d.Status != StatusOnline {
		t.Fatalf("latere verbinding: %+v %v", d, err)
	}
}
