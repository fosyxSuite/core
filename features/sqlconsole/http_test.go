package sqlconsole

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"fosyx-platform/features/dbclusters"
	"fosyx-platform/platform"
)

func newAPI(t *testing.T) (http.Handler, map[string]string, *fakeOpener) {
	t.Helper()
	now := func() time.Time { return t0 }
	kv := platform.NewMemoryKV(now)
	deps := platform.Deps{Now: now, KV: kv, Auth: &platform.Auth{Secret: []byte("geheim"), Now: now, KV: kv}}
	rt, op, _ := testRuntime(t, 1, dbclusters.StatusRunning)
	mux := http.NewServeMux()
	MountWith(mux, deps, rt)
	toks := map[string]string{}
	for name, p := range map[string]platform.Principal{"admin": admin, "user": {ID: 9, Username: "ann", Role: "user", TenantID: 1}} {
		tok, _ := platform.NewToken()
		if err := platform.SaveSession(context.Background(), kv, tok, p, time.Hour); err != nil {
			t.Fatal(err)
		}
		toks[name] = tok
	}
	return mux, toks, op
}

func send(h http.Handler, method, path, token, body string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	if token != "" {
		r.Header.Set("Authorization", "Bearer "+token)
	}
	if body != "" {
		r.Header.Set("Content-Type", "application/json")
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, r)
	return rec
}

const base = "/api/v1/databases/sqlconsole"

func TestConsoleIsAdminOnlyAndConnectsToNothingOtherwise(t *testing.T) {
	h, tok, op := newAPI(t)
	routes := []struct{ method, path, body string }{
		{"POST", base + "/sessions", `{"cluster_id":1}`},
		{"POST", base + "/sessions/x/query", `{"sql":"SELECT 1"}`},
		{"DELETE", base + "/sessions/x", ""},
		{"GET", base + "/history?cluster=1", ""},
	}
	for _, r := range routes {
		if rec := send(h, r.method, r.path, "", r.body); rec.Code != 401 {
			t.Errorf("%s %s anoniem: %d", r.method, r.path, rec.Code)
		}
		if rec := send(h, r.method, r.path, tok["user"], r.body); rec.Code != 403 {
			t.Errorf("%s %s user: %d", r.method, r.path, rec.Code)
		}
	}
	if len(op.dsns) != 0 || len(op.ex.calls) != 0 {
		t.Errorf("er is verbonden of uitgevoerd: %v %v", op.dsns, op.ex.calls)
	}
}

func TestAdminFlowOverHTTP(t *testing.T) {
	h, tok, _ := newAPI(t)
	rec := send(h, "POST", base+"/sessions", tok["admin"], `{"cluster_id":1}`)
	if rec.Code != 201 || !strings.Contains(rec.Body.String(), `"id":"s1"`) || !strings.Contains(rec.Body.String(), `"expires_at"`) {
		t.Fatalf("open: %d %s", rec.Code, rec.Body)
	}
	if rec := send(h, "POST", base+"/sessions/s1/query", tok["admin"], `{"sql":"SELECT version()"}`); rec.Code != 200 || !strings.Contains(rec.Body.String(), `"duration_ms"`) {
		t.Errorf("query: %d %s", rec.Code, rec.Body)
	}
	if rec := send(h, "POST", base+"/sessions/s1/query", tok["admin"], `{"sql":" "}`); rec.Code != 400 {
		t.Errorf("lege sql: %d", rec.Code)
	}
	if rec := send(h, "POST", base+"/sessions", tok["admin"], `{"cluster_id":99}`); rec.Code != 404 {
		t.Errorf("onbekend cluster: %d", rec.Code)
	}
	if rec := send(h, "GET", base+"/history?cluster=1", tok["admin"], ""); rec.Code != 200 || strings.Contains(rec.Body.String(), `"items":null`) {
		t.Errorf("history: %d %s", rec.Code, rec.Body)
	}
	for i := 0; i < 2; i++ {
		if rec := send(h, "DELETE", base+"/sessions/s1", tok["admin"], ""); rec.Code != 204 {
			t.Errorf("sluiten %d: %d", i, rec.Code)
		}
	}
}
