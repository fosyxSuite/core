package hosttoken

import (
	"context"
	"crypto/tls"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestNormalizeHostURLKeepsExplicitPort(t *testing.T) {
	cases := map[string]string{
		"https://proxmox2.example.org:443": "https://proxmox2.example.org:443",
		"http://x:80":                    "http://x:80",
		"pve.local":                      "https://pve.local:8006",
		"https://pve.local":              "https://pve.local:8006",
		"https://pve.local:8007":         "https://pve.local:8007",
		"http://x:443":                   "http://x:443",
		"https://x:80":                   "https://x:80",
	}
	for in, want := range cases {
		got, err := NormalizeHostURL(in)
		if err != nil || got != want {
			t.Errorf("NormalizeHostURL(%q) = %q, %v (wil %q)", in, got, err, want)
		}
		if again, _ := NormalizeHostURL(got); again != got {
			t.Errorf("niet idempotent: %q -> %q", got, again)
		}
	}
}

// tokenSeesHost laat de echte ProxmoxClient een HTTPS-testserver aanroepen via BaseURL en geeft de ontvangen Host-header.
func tokenSeesHost(t *testing.T, baseURL string) (string, error) {
	t.Helper()
	got := make(chan string, 4)
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got <- r.Host
		w.WriteHeader(http.StatusNotFound)
	}))
	defer srv.Close()
	c := NewProxmoxClient(ClientSpec{BaseURL: baseURL, AdminUser: "root@pam", AdminPassword: "x", TrustFingerprint: ""})
	c.http = &http.Client{Transport: &http.Transport{
		TLSClientConfig: &tls.Config{InsecureSkipVerify: true}, //nolint:gosec // testserver
		DialContext: func(ctx context.Context, n, _ string) (net.Conn, error) {
			return (&net.Dialer{}).DialContext(ctx, n, srv.Listener.Addr().String())
		}}}
	err := c.Authenticate(context.Background())
	return <-got, err
}

func TestTokenSetupClientOnPort443SendsHostWithoutPortAndIsReachable(t *testing.T) {
	u, err := NormalizeHostURL("https://x.test:443")
	if err != nil {
		t.Fatal(err)
	}
	h, err := tokenSeesHost(t, u)
	if h != "x.test" {
		t.Fatalf("Host-header = %q", h)
	}
	if err != nil && strings.Contains(err.Error(), "host_onbereikbaar") {
		t.Fatalf("niet onbereikbaar verwacht: %v", err)
	}
	if h, _ = tokenSeesHost(t, "https://x.test:8007"); h != "x.test:8007" {
		t.Fatalf("Host-header = %q", h)
	}
}

func TestMapStatus(t *testing.T) {
	if mapStatus(200) != nil || mapStatus(204) != nil {
		t.Fatal("2xx hoort nil te zijn")
	}
	if mapStatus(401) != ErrAdminLogin {
		t.Fatal("401 hoort ErrAdminLogin te zijn")
	}
	e := mapStatus(404)
	want := "proxmox_fout: Op dit adres antwoordt geen Proxmox (HTTP 404). Controleer het adres en de poort."
	if !errors.Is(e, ErrProxmoxFailed) || e.Error() != want {
		t.Fatalf("404: %v", e)
	}
}

func authenticateAgainst(t *testing.T, status int) error {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(status) }))
	defer srv.Close()
	c := NewProxmoxClient(ClientSpec{BaseURL: srv.URL, AdminUser: "root@pam", AdminPassword: "fout"})
	return c.Authenticate(context.Background())
}

func TestWrongPasswordIs401AdminLoginNotUnexpectedAnswer(t *testing.T) {
	err := authenticateAgainst(t, 401)
	if !errors.Is(err, ErrAdminLogin) || errors.Is(err, ErrProxmoxFailed) {
		t.Fatalf("%v", err)
	}
}

func TestNon401StatusNamesTheRealStatusCode(t *testing.T) {
	err := authenticateAgainst(t, 404)
	if !errors.Is(err, ErrProxmoxFailed) || !strings.Contains(err.Error(), "Op dit adres antwoordt geen Proxmox (HTTP 404). Controleer het adres en de poort.") {
		t.Fatalf("%v", err)
	}
}
