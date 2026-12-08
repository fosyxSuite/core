package dbclusters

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
	Mount(mux, deps) // zonder database: geheugenopslag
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

func get(h http.Handler, path, token string) *httptest.ResponseRecorder {
	r := httptest.NewRequest("GET", path, nil)
	if token != "" {
		r.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, r)
	return rec
}

func TestHTTPListIsOpenForAdminAndUserButNot401(t *testing.T) {
	h, tok := newAPI(t)
	for _, role := range []string{"admin", "user"} {
		rec := get(h, "/api/v1/databases/clusters", tok[role])
		if rec.Code != 200 || strings.TrimSpace(rec.Body.String()) != `{"items":[],"next":""}` {
			t.Errorf("%s: %d %s", role, rec.Code, rec.Body)
		}
	}
	if rec := get(h, "/api/v1/databases/clusters", ""); rec.Code != 401 {
		t.Errorf("anonymous list: %d", rec.Code)
	}
	if rec := get(h, "/api/v1/databases/clusters/1", ""); rec.Code != 401 {
		t.Errorf("anonymous detail: %d", rec.Code)
	}
}

func TestHTTPDetailMissingIs404AndQueryParamsAreAccepted(t *testing.T) {
	h, tok := newAPI(t)
	if rec := get(h, "/api/v1/databases/clusters/42", tok["admin"]); rec.Code != 404 {
		t.Errorf("missing: %d %s", rec.Code, rec.Body)
	}
	if rec := get(h, "/api/v1/databases/clusters?limit=5&after=3", tok["user"]); rec.Code != 200 {
		t.Errorf("limit and after: %d %s", rec.Code, rec.Body)
	}
}
