package platform

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"
)

// failingKV simuleert een onbereikbare Redis.
type failingKV struct{ KeyValueStore }

func (failingKV) Incr(context.Context, string) (int64, error) { return 0, errors.New("redis down") }

func wireServer(kv KeyValueStore, now func() time.Time) *httptest.Server {
	inner := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") == "Bearer bad" {
			WriteError(w, http.StatusUnauthorized, "unauthorized")
			return
		}
		w.WriteHeader(http.StatusOK)
	})
	cfg := RateLimitConfig{Limit: 100, LoginLimit: 10, Window: time.Minute}
	return httptest.NewServer(Wrap(RateLimit(kv, cfg, now)(inner)))
}

func wireDo(t *testing.T, method, url, token string) *http.Response {
	t.Helper()
	req, _ := http.NewRequest(method, url, nil)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	return resp
}

func TestRateLimitHeadersVisibleOnRealHTTPResponses(t *testing.T) {
	now := func() time.Time { return time.Unix(600, 0).Add(10 * time.Second) }
	srv := wireServer(NewMemoryKV(now), now)
	defer srv.Close()

	for i := 1; i <= 10; i++ {
		resp := wireDo(t, "POST", srv.URL+"/api/v1/auth/login", "bad")
		if resp.StatusCode != 401 {
			t.Fatalf("login %d: %d", i, resp.StatusCode)
		}
		if resp.Header.Get("X-RateLimit-Limit") != "10" || resp.Header.Get("X-RateLimit-Remaining") != strconv.Itoa(10-i) {
			t.Fatalf("login %d headers: %v", i, resp.Header)
		}
	}
	resp := wireDo(t, "POST", srv.URL+"/api/v1/auth/login", "bad")
	ra, _ := strconv.Atoi(resp.Header.Get("Retry-After"))
	if resp.StatusCode != 429 || ra < 1 || ra > 60 || resp.Header.Get("X-RateLimit-Remaining") != "0" {
		t.Fatalf("11e: %d %v", resp.StatusCode, resp.Header)
	}
	if !strings.Contains(resp.Header.Get("Access-Control-Expose-Headers"), "Retry-After") {
		t.Errorf("Retry-After niet blootgesteld: %v", resp.Header)
	}

	for i, want := range []string{"99", "98"} {
		me := wireDo(t, "GET", srv.URL+"/api/v1/auth/me", "tokenA")
		if me.StatusCode != 200 || me.Header.Get("X-RateLimit-Limit") != "100" || me.Header.Get("X-RateLimit-Remaining") != want {
			t.Fatalf("me %d: %d %v", i, me.StatusCode, me.Header)
		}
	}
}

func TestRateLimitFailOpenHasNoHeaders(t *testing.T) {
	now := time.Now
	srv := wireServer(failingKV{NewMemoryKV(now)}, now)
	defer srv.Close()
	resp := wireDo(t, "GET", srv.URL+"/api/v1/auth/me", "tokenA")
	if resp.StatusCode != 200 || resp.Header.Get("X-RateLimit-Limit") != "" || resp.Header.Get("X-RateLimit-Remaining") != "" {
		t.Fatalf("fail-open: %d %v", resp.StatusCode, resp.Header)
	}
}
