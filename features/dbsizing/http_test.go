package dbsizing

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"fosyx-platform/features/hosts"
	"fosyx-platform/platform"
)

func newAPI(t *testing.T, s *scene) (http.Handler, map[string]string) {
	t.Helper()
	now := func() time.Time { return t0 }
	kv := platform.NewMemoryKV(now)
	deps := platform.Deps{Now: now, KV: kv, Auth: &platform.Auth{Secret: []byte("geheim"), Now: now, KV: kv}}
	mux := http.NewServeMux()
	MountWith(mux, deps, s.rt)
	toks := map[string]string{}
	for name, p := range map[string]platform.Principal{
		"admin": {ID: 1, Username: "root", Role: "admin"},
		"user":  {ID: 2, Username: "ann", Role: "user"},
	} {
		tok, _ := platform.NewToken()
		if err := platform.SaveSession(context.Background(), kv, tok, p, time.Hour); err != nil {
			t.Fatal(err)
		}
		toks[name] = tok
	}
	return mux, toks
}

func do(h http.Handler, method, path, token, body string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	if token != "" {
		r.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, r)
	return rec
}

func TestHTTPSizingIsAdminOnly(t *testing.T) {
	h, tok := newAPI(t, newScene(t, bigSnap(), true))
	for _, c := range [][2]string{
		{"GET", "/api/v1/databases/sizing/versions"},
		{"GET", "/api/v1/databases/sizing/host"},
		{"POST", "/api/v1/databases/sizing/proposal"},
	} {
		if rec := do(h, c[0], c[1], tok["user"], `{"nodes":1}`); rec.Code != 403 {
			t.Errorf("%v user: %d", c, rec.Code)
		}
		if rec := do(h, c[0], c[1], "", `{"nodes":1}`); rec.Code != 401 {
			t.Errorf("%v anonymous: %d", c, rec.Code)
		}
	}
}

func TestHTTPVersionsAndProposalStatuses(t *testing.T) {
	h, tok := newAPI(t, newScene(t, bigSnap(), true))
	rec := do(h, "GET", "/api/v1/databases/sizing/versions", tok["admin"], "")
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"2025.1.2.0-b110"`) || !strings.Contains(rec.Body.String(), `"2025.1.0.0-b168"`) {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	rec = do(h, "POST", "/api/v1/databases/sizing/proposal", tok["admin"], `{"nodes":1}`)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"replicationFactor":1`) || !strings.Contains(rec.Body.String(), `"perNode"`) {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	rec = do(h, "POST", "/api/v1/databases/sizing/proposal", tok["admin"], `{"nodes":2}`)
	if rec.Code != 422 || !strings.Contains(rec.Body.String(), "Only 1 or 3+ nodes possible.") {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
}

func TestHTTPHostNullWithoutHostAnd503WhenUnreachable(t *testing.T) {
	h, tok := newAPI(t, newScene(t, bigSnap(), false))
	rec := do(h, "GET", "/api/v1/databases/sizing/host", tok["admin"], "")
	if rec.Code != 200 || strings.TrimSpace(rec.Body.String()) != "null" {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	s := newScene(t, bigSnap(), true)
	s.fake.CapE = hosts.ErrHostUnreachable
	h, tok = newAPI(t, s)
	if rec = do(h, "GET", "/api/v1/databases/sizing/host?host=1", tok["admin"], ""); rec.Code != 503 {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
}
