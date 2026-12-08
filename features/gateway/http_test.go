package gateway

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"fosyx-platform/platform"
)

func newGatewayAPI(t *testing.T) (http.Handler, map[string]string) {
	t.Helper()
	now := func() time.Time { return t0 }
	kv := platform.NewMemoryKV(now)
	deps := platform.Deps{Now: now, KV: kv, Auth: &platform.Auth{Secret: []byte("geheim"), Now: now, KV: kv}}
	mux := http.NewServeMux()
	Mount(mux, deps)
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

func call(h http.Handler, method, path, token, body string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	if token != "" {
		r.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, r)
	return rec
}

func TestHTTPAdminCreatesAppAndGetsYAML(t *testing.T) {
	h, tok := newGatewayAPI(t)
	rec := call(h, "POST", "/api/v1/gateway/apps", tok["admin"], `{"name":"id","upstream":"http://id:8080","version":"v1"}`)
	if rec.Code != 201 {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	rec = call(h, "GET", "/api/v1/gateway/apisix-config", tok["admin"], "")
	body := rec.Body.String()
	if rec.Code != 200 || !strings.HasPrefix(rec.Header().Get("Content-Type"), "application/yaml") {
		t.Fatalf("%d %s", rec.Code, rec.Header())
	}
	for _, want := range []string{"uri: /id/v1/*", "host: api.fosyx.com", `"id:8080"`, "jwt-auth", "limit-count", "count: 100"} {
		if !strings.Contains(body, want) {
			t.Errorf("mist %q in:\n%s", want, body)
		}
	}
	if err := ValidateConfig(body); err != nil {
		t.Fatal(err)
	}
}

func TestHTTPInvalidNameIs400WithNameExplanation(t *testing.T) {
	h, tok := newGatewayAPI(t)
	rec := call(h, "POST", "/api/v1/gateway/apps", tok["admin"], `{"name":"ID met spatie","upstream":"http://id:8080","version":"v1"}`)
	if rec.Code != 400 || !strings.Contains(rec.Body.String(), "name") {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
}

func TestHTTPListAndDelete(t *testing.T) {
	h, tok := newGatewayAPI(t)
	call(h, "POST", "/api/v1/gateway/apps", tok["admin"], `{"name":"id","upstream":"http://id:8080"}`)
	rec := call(h, "GET", "/api/v1/gateway/apps", tok["admin"], "")
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"name":"id"`) {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	if rec := call(h, "DELETE", "/api/v1/gateway/apps/id", tok["admin"], ""); rec.Code != 204 {
		t.Fatalf("%d", rec.Code)
	}
	if rec := call(h, "DELETE", "/api/v1/gateway/apps/id", tok["admin"], ""); rec.Code != 404 {
		t.Fatalf("%d", rec.Code)
	}
}

func TestHTTPEmptyRegistryGivesEmptyRoutes(t *testing.T) {
	h, tok := newGatewayAPI(t)
	rec := call(h, "GET", "/api/v1/gateway/apisix-config", tok["admin"], "")
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "routes: []") {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
}

func TestHTTPUserIs403AnonymousIs401OnEveryEndpoint(t *testing.T) {
	h, tok := newGatewayAPI(t)
	calls := [][3]string{
		{"GET", "/api/v1/gateway/apps", ""},
		{"POST", "/api/v1/gateway/apps", `{"name":"id","upstream":"http://id:8080"}`},
		{"DELETE", "/api/v1/gateway/apps/id", ""},
		{"GET", "/api/v1/gateway/apisix-config", ""},
	}
	for _, c := range calls {
		if rec := call(h, c[0], c[1], tok["user"], c[2]); rec.Code != 403 {
			t.Errorf("user %s %s: %d", c[0], c[1], rec.Code)
		}
		if rec := call(h, c[0], c[1], "", c[2]); rec.Code != 401 {
			t.Errorf("anoniem %s %s: %d", c[0], c[1], rec.Code)
		}
	}
}
