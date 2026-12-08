package installs

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"fosyx-platform/features/hosts"
)

func tlsProxmox(t *testing.T) *httptest.Server {
	t.Helper()
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/interfaces") {
			_, _ = io.WriteString(w, `{"data":[{"name":"eth0","inet":"10.0.0.5/24"}]}`)
			return
		}
		_, _ = io.WriteString(w, `{"data":[{"node":"pve"}]}`)
	}))
	t.Cleanup(srv.Close)
	return srv
}

func TestProvisionerFollowsSkipTLSVerifyPerHost(t *testing.T) {
	srv := tlsProxmox(t)
	p := NewProxmoxProvisioner(nil)
	got, err := p.Address(context.Background(), hosts.Conn{Address: srv.URL, SkipTLSVerify: true}, 100)
	if err != nil || !strings.HasPrefix(got, "http://10.0.0.5:") {
		t.Fatalf("zelfondertekend met skip moet slagen: %q %v", got, err)
	}
	_, err = p.Address(context.Background(), hosts.Conn{Address: srv.URL}, 100)
	if !errors.Is(err, hosts.ErrCertInvalid) || errors.Is(err, hosts.ErrHostUnreachable) {
		t.Fatalf("zonder skip verwacht ErrCertInvalid, kreeg %v", err)
	}
}

func TestProvisionerRefusedStaysHostUnreachable(t *testing.T) {
	srv := tlsProxmox(t)
	addr := srv.URL
	srv.Close()
	_, err := NewProxmoxProvisioner(nil).Address(context.Background(), hosts.Conn{Address: addr, SkipTLSVerify: true}, 100)
	if !errors.Is(err, hosts.ErrHostUnreachable) {
		t.Fatalf("verwacht ErrHostUnreachable, kreeg %v", err)
	}
}
