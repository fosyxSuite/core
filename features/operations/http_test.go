package operations

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"fosyx-platform/platform"
)

func newAPI(t *testing.T) (http.Handler, map[string]string) {
	t.Helper()
	now := func() time.Time { return t0 }
	kv := platform.NewMemoryKV(now)
	deps := platform.Deps{Now: now, KV: kv, Auth: &platform.Auth{Secret: []byte("geheim"), Now: now, KV: kv}}
	mux := http.NewServeMux()
	Mount(mux, deps, nil) // zonder database: geheugenopslag
	t.Cleanup(func() { SetRuntime(Runtime{}) })
	toks := map[string]string{}
	for name, p := range map[string]platform.Principal{
		"admin": {ID: 1, Username: "root", Role: "admin", TenantID: 1},
		"user":  {ID: 2, Username: "ann", Role: "user", TenantID: 1},
	} {
		tok, _ := platform.NewToken()
		if err := platform.SaveSession(context.Background(), kv, tok, p, time.Hour); err != nil {
			t.Fatal(err)
		}
		toks[name] = tok
	}
	return mux, toks
}

func do(h http.Handler, method, path, token string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, path, nil)
	if token != "" {
		r.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, r)
	return rec
}

func TestHTTPReadEndpointsNeedLoginAndAnswer404ForUnknown(t *testing.T) {
	h, tok := newAPI(t)
	for _, p := range []string{"/api/v1/operations/x", "/api/v1/operations/x/logs"} {
		if rec := do(h, "GET", p, ""); rec.Code != 401 {
			t.Errorf("%s zonder token: %d", p, rec.Code)
		}
		for _, role := range []string{"admin", "user"} {
			if rec := do(h, "GET", p, tok[role]); rec.Code != 404 {
				t.Errorf("%s als %s: %d %s", p, role, rec.Code, rec.Body)
			}
		}
	}
	if rec := do(h, "GET", "/api/v1/operations/x/logs?limit=abc&step=zz&after=", tok["admin"]); rec.Code != 404 {
		t.Errorf("ongeldige query geeft geen 400: %d", rec.Code)
	}
}

func TestHTTPRetryIsAdminOnly(t *testing.T) {
	h, tok := newAPI(t)
	if rec := do(h, "POST", "/api/v1/operations/x/retry", tok["user"]); rec.Code != 403 {
		t.Errorf("user: %d", rec.Code)
	}
	if rec := do(h, "POST", "/api/v1/operations/x/retry", ""); rec.Code != 401 {
		t.Errorf("anoniem: %d", rec.Code)
	}
	if rec := do(h, "POST", "/api/v1/operations/x/retry", tok["admin"]); rec.Code != 404 {
		t.Errorf("onbekend: %d %s", rec.Code, strings.TrimSpace(rec.Body.String()))
	}
}
