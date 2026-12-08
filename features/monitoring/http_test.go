package monitoring

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"fosyx-platform/platform"
)

func newAPI(t *testing.T, s *scene) (http.Handler, map[string]string) {
	t.Helper()
	now := func() time.Time { return t0 }
	kv := platform.NewMemoryKV(now)
	deps := platform.Deps{Now: now, KV: kv, Auth: &platform.Auth{Secret: []byte("geheim"), Now: now, KV: kv}}
	mux := http.NewServeMux()
	MountWith(mux, deps, Runtime{Source: s.src, Prober: s.pr, Emit: s.em})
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

func get(h http.Handler, token string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(http.MethodGet, "/api/v1/monitoring", nil)
	if token != "" {
		r.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, r)
	return rec
}

func TestHTTPAdminGets200WithJSONFields(t *testing.T) {
	h, toks := newAPI(t, newScene())
	rec := get(h, toks["admin"])
	body := rec.Body.String()
	if rec.Code != 200 {
		t.Fatalf("%d %s", rec.Code, body)
	}
	for _, want := range []string{`"id":1`, `"naam":"pve1"`, `"containerstatus":"running"`, `"gezondheid":"healthy"`, `"cpu_procent":12.5`,
		`"geheugen_gebruikt":100`, `"geheugen_totaal":200`, `"schijf_gebruikt":1000`, `"schijf_totaal":5000`, `"versie":"v1"`} {
		if !strings.Contains(body, want) {
			t.Errorf("mist %s in %s", want, body)
		}
	}
}

func TestHTTPUserGets403AndAnonymousGets401WithoutData(t *testing.T) {
	h, toks := newAPI(t, newScene())
	for token, want := range map[string]int{toks["user"]: 403, "": 401} {
		rec := get(h, token)
		if rec.Code != want || strings.Contains(rec.Body.String(), "pve1") {
			t.Fatalf("%d %s", rec.Code, rec.Body)
		}
	}
}

func TestHTTPNoHostsIsEmptyListAnd200(t *testing.T) {
	s := newScene()
	s.src.hostList = nil
	h, toks := newAPI(t, s)
	rec := get(h, toks["admin"])
	if rec.Code != 200 || strings.TrimSpace(rec.Body.String()) != "[]" {
		t.Fatalf("%d %q", rec.Code, rec.Body)
	}
}

func TestHTTPUnreachableHostIs200NotServerError(t *testing.T) {
	s := newScene()
	s.src.contErr[1] = hosts_unreachable()
	h, toks := newAPI(t, s)
	rec := get(h, toks["admin"])
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"status":"onbereikbaar"`) {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
}
