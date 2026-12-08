package hosts

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func tlsOK(t *testing.T) *httptest.Server {
	t.Helper()
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, `{"data":[]}`)
	}))
	t.Cleanup(srv.Close)
	return srv
}

func doGet(t *testing.T, c Conn, timeout time.Duration) error {
	t.Helper()
	req, err := http.NewRequest(http.MethodGet, c.Address+"/api2/json/nodes", nil)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := DoProxmox(ClientFor(nil, c, timeout), req)
	if err == nil {
		resp.Body.Close()
	}
	return err
}

func TestSkipTLSAcceptsSelfSignedCertificate(t *testing.T) {
	srv := tlsOK(t)
	if err := doGet(t, Conn{Address: srv.URL, SkipTLSVerify: true}, time.Second*5); err != nil {
		t.Fatalf("SkipTLSVerify=true moet slagen: %v", err)
	}
}

func TestVerifyOnRejectsSelfSignedAsCertError(t *testing.T) {
	srv := tlsOK(t)
	err := doGet(t, Conn{Address: srv.URL}, time.Second*5)
	if !errors.Is(err, ErrCertInvalid) || errors.Is(err, ErrHostUnreachable) {
		t.Fatalf("verwacht ErrCertInvalid, kreeg %v", err)
	}
	if !strings.HasPrefix(err.Error(), "certificaat_ongeldig:") {
		t.Fatalf("foutcode ontbreekt: %v", err)
	}
}

func TestSkipForOneHostDoesNotRelaxAnother(t *testing.T) {
	srv := tlsOK(t)
	if err := doGet(t, Conn{Address: srv.URL, SkipTLSVerify: true}, time.Second*5); err != nil {
		t.Fatal(err)
	}
	if err := doGet(t, Conn{Address: srv.URL, SkipTLSVerify: false}, time.Second*5); !errors.Is(err, ErrCertInvalid) {
		t.Fatalf("controle moet aan blijven, kreeg %v", err)
	}
}

func TestRefusedAndTimeoutStayHostUnreachable(t *testing.T) {
	srv := tlsOK(t)
	addr := srv.URL
	srv.Close()
	for _, skip := range []bool{true, false} {
		err := doGet(t, Conn{Address: addr, SkipTLSVerify: skip}, time.Second)
		if !errors.Is(err, ErrHostUnreachable) || errors.Is(err, ErrCertInvalid) {
			t.Fatalf("geweigerd (skip=%v): %v", skip, err)
		}
	}
	slow := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { time.Sleep(300 * time.Millisecond) }))
	defer slow.Close()
	if err := doGet(t, Conn{Address: slow.URL, SkipTLSVerify: true}, 50*time.Millisecond); !errors.Is(err, ErrHostUnreachable) {
		t.Fatalf("time-out: %v", err)
	}
}

func TestClientForKeepsOverride(t *testing.T) {
	own := &http.Client{}
	if ClientFor(own, Conn{SkipTLSVerify: true}, time.Second) != own {
		t.Fatal("override moet blijven")
	}
}

// Geen feature maakt zelf een Transport of http.Client voor Proxmox: alles loopt via proxmox_client.go.
func TestNoFeatureBuildsItsOwnProxmoxClient(t *testing.T) {
	root := ".."
	err := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return err
		}
		if filepath.ToSlash(path) == "../hosts/proxmox_client.go" {
			return nil
		}
		b, rerr := os.ReadFile(path)
		if rerr != nil {
			return rerr
		}
		s := string(b)
		for _, bad := range []string{"http.Transport", "InsecureSkipVerify"} {
			if strings.Contains(s, bad) {
				t.Errorf("%s bevat %q: gebruik hosts.NewProxmoxHTTPClient of hosts.ClientFor", path, bad)
			}
		}
		if strings.Contains(s, "api2/json") && strings.Contains(s, "http.Client{") {
			t.Errorf("%s praat met Proxmox maar maakt zelf een http.Client", path)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
