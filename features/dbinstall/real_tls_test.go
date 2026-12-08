package dbinstall

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"fosyx-platform/features/hosts"
)

func tlsPVE(t *testing.T) *httptest.Server {
	t.Helper()
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/status") {
			_, _ = io.WriteString(w, `{"data":{"status":"stopped","exitstatus":"OK"}}`)
			return
		}
		_, _ = io.WriteString(w, `{"data":[{"node":"pve"}]}`)
	}))
	t.Cleanup(srv.Close)
	return srv
}

func TestTemplateWaitWorksOnSelfSignedHostWithSkipTLSVerify(t *testing.T) {
	srv := tlsPVE(t)
	c := &ProxmoxContainers{}
	err := c.Wait(context.Background(), hosts.Conn{Address: srv.URL, SkipTLSVerify: true}, "UPID:pve:1", 5*time.Second)
	if err != nil {
		t.Fatalf("template wachten moet slagen bij zelfondertekend + skip: %v", err)
	}
}

func TestWaitReportsCertificateErrorNotUnreachable(t *testing.T) {
	srv := tlsPVE(t)
	err := (&ProxmoxContainers{}).Wait(context.Background(), hosts.Conn{Address: srv.URL}, "UPID:pve:1", 5*time.Second)
	if !errors.Is(err, hosts.ErrCertInvalid) || errors.Is(err, hosts.ErrHostUnreachable) {
		t.Fatalf("verwacht ErrCertInvalid, kreeg %v", err)
	}
	if !strings.Contains(err.Error(), "certificaat_ongeldig") || strings.Contains(err.Error(), "host_onbereikbaar") {
		t.Fatalf("foutcode klopt niet: %v", err)
	}
}

func TestWaitRefusedStaysHostUnreachable(t *testing.T) {
	srv := tlsPVE(t)
	addr := srv.URL
	srv.Close()
	err := (&ProxmoxContainers{}).Wait(context.Background(), hosts.Conn{Address: addr, SkipTLSVerify: true}, "UPID:pve:1", 2*time.Second)
	if !errors.Is(err, hosts.ErrHostUnreachable) || errors.Is(err, hosts.ErrCertInvalid) {
		t.Fatalf("verwacht ErrHostUnreachable, kreeg %v", err)
	}
}
