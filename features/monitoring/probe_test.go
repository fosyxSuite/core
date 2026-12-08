package monitoring

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"fosyx-platform/features/hosts"
)

func hosts_unreachable() error { return hosts.ErrHostUnreachable }

func TestHTTPProberMapsStatusToHealth(t *testing.T) {
	ok := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/health" {
			http.NotFound(w, r)
			return
		}
		w.WriteHeader(200)
	}))
	defer ok.Close()
	bad := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(503) }))
	defer bad.Close()
	p := HTTPProber{Client: &http.Client{Timeout: time.Second}}
	ctx := context.Background()
	cases := []struct {
		up   string
		want string
	}{{ok.URL, HealthHealthy}, {ok.URL + "/", HealthHealthy}, {bad.URL, HealthUnhealthy}, {"http://127.0.0.1:1", HealthUnhealthy}, {"", HealthUnknown}}
	for _, c := range cases {
		if got := p.Health(ctx, ModuleRef{Name: "x", Upstream: c.up}); got != c.want {
			t.Errorf("%q: %q, wil %q", c.up, got, c.want)
		}
	}
}
