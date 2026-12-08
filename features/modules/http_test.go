package modules

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"fosyx-platform/platform"
)

func newAPI(t *testing.T) (http.Handler, map[string]string) {
	t.Helper()
	t.Cleanup(SetCatalog(testCatalog()))
	now := func() time.Time { return t0 }
	kv := platform.NewMemoryKV(now)
	deps := platform.Deps{Now: now, KV: kv, Auth: &platform.Auth{Secret: []byte("geheim"), Now: now, KV: kv}}
	mux := http.NewServeMux()
	Mount(mux, deps)
	toks := map[string]string{}
	for role, p := range map[string]platform.Principal{
		"admin": {ID: 1, Username: "a", Role: "admin"},
		"user":  {ID: 2, Username: "u", Role: "user"},
	} {
		tok, _ := platform.NewToken()
		if err := platform.SaveSession(context.Background(), kv, tok, p, time.Hour); err != nil {
			t.Fatal(err)
		}
		toks[role] = tok
	}
	return mux, toks
}

func call(h http.Handler, method, path, token string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, path, nil)
	if token != "" {
		r.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, r)
	return rec
}

func TestAdminAndUserMayListAndGet(t *testing.T) {
	h, tok := newAPI(t)
	for _, role := range []string{"admin", "user"} {
		rec := call(h, "GET", "/api/v1/modules", tok[role])
		var p ModulePage
		if rec.Code != 200 || json.Unmarshal(rec.Body.Bytes(), &p) != nil || p.Total != 4 || len(p.Items) != 4 {
			t.Fatalf("%s lijst: %d %s", role, rec.Code, rec.Body)
		}
		if rec := call(h, "GET", "/api/v1/modules/alfa", tok[role]); rec.Code != 200 {
			t.Fatalf("%s detail: %d %s", role, rec.Code, rec.Body)
		}
	}
}

func TestUnknownModuleIs404(t *testing.T) {
	h, tok := newAPI(t)
	if rec := call(h, "GET", "/api/v1/modules/nope", tok["admin"]); rec.Code != 404 {
		t.Fatalf("%d", rec.Code)
	}
}

func TestMissingOrInvalidTokenIs401(t *testing.T) {
	h, _ := newAPI(t)
	for _, path := range []string{"/api/v1/modules", "/api/v1/modules/alfa"} {
		for _, tok := range []string{"", "ongeldig"} {
			if rec := call(h, "GET", path, tok); rec.Code != 401 {
				t.Fatalf("%s token %q: %d", path, tok, rec.Code)
			}
		}
	}
}

func TestWriteMethodsAre405(t *testing.T) {
	h, tok := newAPI(t)
	for _, path := range []string{"/api/v1/modules", "/api/v1/modules/alfa"} {
		for _, m := range []string{"POST", "PUT", "PATCH", "DELETE"} {
			if rec := call(h, m, path, tok["admin"]); rec.Code != 405 {
				t.Fatalf("%s %s: %d", m, path, rec.Code)
			}
		}
	}
}

func TestJSONFieldsOfDetail(t *testing.T) {
	h, tok := newAPI(t)
	rec := call(h, "GET", "/api/v1/modules/delta", tok["user"])
	var m map[string]any
	if json.Unmarshal(rec.Body.Bytes(), &m) != nil {
		t.Fatal(rec.Body)
	}
	for _, k := range []string{"naam", "versie", "beschrijving", "edities", "afhankelijkheden", "mvp_klaar", "geinstalleerd", "installeerbaar", "reden", "ontbrekend", "installatievolgorde"} {
		if _, ok := m[k]; !ok {
			t.Errorf("veld %s ontbreekt: %s", k, rec.Body)
		}
	}
	if m["installeerbaar"] != false || m["geinstalleerd"] != false {
		t.Fatalf("%s", rec.Body)
	}
}
