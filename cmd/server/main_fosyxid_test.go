package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"fosyx-platform/platform"
)

const fakeJWT = "eyJhbGciOiJSUzI1NiIsImtpZCI6ImsxIn0.eyJzdWIiOiJ1In0.c2ln"

func fosyxTestDeps() platform.Deps {
	now := time.Now
	return platform.Deps{Now: now, Auth: &platform.Auth{Secret: []byte("s"), Now: now}}
}

func protectedMe(deps platform.Deps) http.Handler {
	return deps.Auth.Protect(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusOK) })
}

func meStatus(h http.Handler, token string) int {
	req := httptest.NewRequest(http.MethodGet, "/api/v1/auth/me", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec.Code
}

func TestWithoutIssuerLayerIsTransparentAndJWTGets401(t *testing.T) {
	deps := fosyxTestDeps()
	inner := protectedMe(deps)
	h := fosyxIDLayer(func(string) string { return "" }, deps, inner)
	if meStatus(h, fakeJWT) != 401 {
		t.Fatal("JWT without FOSYXID_ISSUER must give 401")
	}
}

func TestWithIssuerAnInvalidJWTGets401(t *testing.T) {
	deps := fosyxTestDeps()
	env := map[string]string{"FOSYXID_ISSUER": "http://127.0.0.1:1"}
	h := fosyxIDLayer(func(k string) string { return env[k] }, deps, protectedMe(deps))
	if meStatus(h, fakeJWT) != 401 {
		t.Fatal("invalid FosyxID token must give 401")
	}
}

func TestFosyxIDConfigFromEnv(t *testing.T) {
	if _, ok := fosyxIDConfigFromEnv(func(string) string { return "" }); ok {
		t.Fatal("no issuer must disable the adapter")
	}
	env := map[string]string{"FOSYXID_ISSUER": "https://id.fosyx.com"}
	cfg, ok := fosyxIDConfigFromEnv(func(k string) string { return env[k] })
	if !ok || cfg.Issuer != "https://id.fosyx.com" || cfg.Audience != "fosyx-core" {
		t.Fatalf("got %+v ok=%v", cfg, ok)
	}
	env["FOSYXID_AUDIENCE"] = "core"
	if cfg, _ = fosyxIDConfigFromEnv(func(k string) string { return env[k] }); cfg.Audience != "core" {
		t.Fatalf("audience %q", cfg.Audience)
	}
}
