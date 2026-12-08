package hosts

import (
	"context"
	"crypto/tls"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestNormalizeAddressKeepsExplicitPort(t *testing.T) {
	cases := map[string]string{
		"https://x:443":          "https://x:443",
		"x":                      "https://x:8006",
		"https://x":              "https://x:8006",
		"https://x:8006":         "https://x:8006",
		"https://x:8007":         "https://x:8007",
		"http://x:80":            "http://x:80",
		"":                       "",
		"HTTPS://PVE.Local:443/": "https://pve.local:443",
		"x:443/pad/extra":        "https://x:443",
	}
	for in, want := range cases {
		if got := NormalizeAddress(in); got != want {
			t.Errorf("NormalizeAddress(%q) = %q, wil %q", in, got, want)
		}
	}
}

func TestNormalizeAddressIsIdempotent(t *testing.T) {
	for _, in := range []string{"https://x:443", "x:8006", "x", "https://x:9000", "http://x:80", " X.Y/ ", ""} {
		once := NormalizeAddress(in)
		if twice := NormalizeAddress(once); twice != once {
			t.Errorf("%q: %q dan %q", in, once, twice)
		}
	}
}

func TestHostHeaderDropsOnlyDefaultPorts(t *testing.T) {
	cases := map[string]string{
		"https://x.test:443":  "x.test",
		"http://x.test:80":    "x.test",
		"https://x.test:8006": "x.test:8006",
		"http://x.test:443":   "x.test:443",
		"https://x.test:80":   "x.test:80",
		"https://[::1]:443":   "[::1]",
	}
	for in, want := range cases {
		if got := HostHeader(in); got != want {
			t.Errorf("HostHeader(%q) = %q, wil %q", in, got, want)
		}
	}
}

// tlsHostSeen start een HTTPS-testserver en verstuurt NewRequest naar address; alle verbindingen gaan naar de testserver.
func tlsHostSeen(t *testing.T, address string) string {
	t.Helper()
	got := make(chan string, 1)
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { got <- r.Host }))
	defer srv.Close()
	cl := &http.Client{Transport: &http.Transport{
		TLSClientConfig: &tls.Config{InsecureSkipVerify: true}, //nolint:gosec // testserver
		DialContext: func(ctx context.Context, n, _ string) (net.Conn, error) {
			return (&net.Dialer{}).DialContext(ctx, n, srv.Listener.Addr().String())
		}}}
	req, err := NewRequest(context.Background(), http.MethodGet, address+"/api2/json/version", nil)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := cl.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	return <-got
}

func TestRequestToPort443HasNoPortInHostHeader(t *testing.T) {
	if h := tlsHostSeen(t, NormalizeAddress("https://x.test:443")); h != "x.test" {
		t.Fatalf("Host-header = %q, wil x.test", h)
	}
	if h := tlsHostSeen(t, "https://x.test:8007"); h != "x.test:8007" {
		t.Fatalf("Host-header = %q, wil x.test:8007", h)
	}
}

func TestStoredHostWithPort443KeepsPortOnUse(t *testing.T) {
	enc, err := EncryptSecret(testKey, "geheim", make([]byte, 12))
	if err != nil {
		t.Fatal(err)
	}
	h := Host{Address: "https://proxmox2.example.org:443", TokenID: "a@pve!b", TokenSecretEnc: enc}
	c, err := connFor(Runtime{Key: testKey}, h)
	if err != nil || c.Address != "https://proxmox2.example.org:443" {
		t.Fatalf("%+v %v", c, err)
	}
	h.Address = "https://proxmox3.example.org"
	if c, _ = connFor(Runtime{Key: testKey}, h); c.Address != "https://proxmox3.example.org:8006" {
		t.Fatalf("oude rij zonder poort blijft 8006: %q", c.Address)
	}
}

func TestLegacyFallbackOnlyWithoutExplicitPort(t *testing.T) {
	cases := map[string]string{
		"https://proxmox3.example.org": "https://proxmox3.example.org:443",
		"pve.local":                  "https://pve.local:443",
		"http://x":                   "http://x:80",
		"https://x:8006":             "",
		"https://x:443":              "",
		"":                           "",
	}
	for in, want := range cases {
		got, ok := LegacyFallback(in)
		if got != want || ok != (want != "") {
			t.Errorf("LegacyFallback(%q) = %q, %v; wil %q", in, got, ok, want)
		}
	}
}

func TestStatusErrorSaysNoProxmoxWithRealStatus(t *testing.T) {
	want := "proxmox_status: Op dit adres antwoordt geen Proxmox (HTTP 404). Controleer het adres en de poort."
	if e := StatusError(404); e == nil || e.Error() != want {
		t.Fatalf("%v", e)
	}
}
