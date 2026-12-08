package installs

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"fosyx-platform/platform"
)

func newAPI(t *testing.T) (*fx, *http.ServeMux, map[string]string) {
	t.Helper()
	f := newFx(t)
	now := func() time.Time { return t0 }
	deps := platform.Deps{Now: now, KV: f.kv, Auth: &platform.Auth{Secret: []byte("geheim"), Now: now, KV: f.kv}}
	mux := http.NewServeMux()
	MountWith(mux, deps, f.env.Store, f.rt)
	toks := map[string]string{}
	for role, p := range map[string]platform.Principal{
		"admin": {ID: 1, Username: "a", Role: "admin"},
		"user":  {ID: 2, Username: "u", Role: "user"},
	} {
		tok, _ := platform.NewToken()
		if err := platform.SaveSession(context.Background(), f.kv, tok, p, time.Hour); err != nil {
			t.Fatal(err)
		}
		toks[role] = tok
	}
	return f, mux, toks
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

const goodBody = `{"host":"pve1","versie":"1.2.0"}`

func TestEveryGeneratedRouteIsMounted(t *testing.T) {
	_, mux, _ := newAPI(t)
	for _, p := range Routes {
		parts := strings.SplitN(p, " ", 2)
		req := httptest.NewRequest(parts[0], strings.ReplaceAll(parts[1], "{naam}", "x"), nil)
		if _, pattern := mux.Handler(req); pattern != p {
			t.Errorf("route %q niet gekoppeld in MountWith (kreeg %q)", p, pattern)
		}
	}
}

func TestPostAnswers202WithIdAndSecondPostAnswers200WithSameId(t *testing.T) {
	_, h, tok := newAPI(t)
	rec := call(h, "POST", "/api/v1/modules/FosyxDBM/install", tok["admin"], goodBody)
	var first InstallStarted
	if rec.Code != 202 || json.Unmarshal(rec.Body.Bytes(), &first) != nil || first.ID <= 0 || first.Status != "wacht" || first.Bestaand {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	rec = call(h, "POST", "/api/v1/modules/FosyxDBM/install", tok["admin"], goodBody)
	var second InstallStarted
	if rec.Code != 200 || json.Unmarshal(rec.Body.Bytes(), &second) != nil || second.ID != first.ID || !second.Bestaand {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
}

func TestPostAcceptsHostIdAsNumber(t *testing.T) {
	_, h, tok := newAPI(t)
	rec := call(h, "POST", "/api/v1/modules/fosyxdbm/install", tok["admin"], `{"host":1,"versie":"1.2.0"}`)
	if rec.Code != 202 {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
}

func TestPostErrorsAreNotRewritten(t *testing.T) {
	f, h, tok := newAPI(t)
	cases := []struct {
		name, path, body string
		want             int
	}{
		{"host ontbreekt", "/api/v1/modules/FosyxDBM/install", `{"versie":"1.2.0"}`, 400},
		{"versie ontbreekt", "/api/v1/modules/FosyxDBM/install", `{"host":"pve1"}`, 400},
		{"kapotte json", "/api/v1/modules/FosyxDBM/install", `{"host":`, 400},
		{"onbekende module", "/api/v1/modules/Nope/install", goodBody, 404},
		{"onbekende versie", "/api/v1/modules/FosyxDBM/install", `{"host":"pve1","versie":"9.9.9"}`, 404},
		{"onbekende host", "/api/v1/modules/FosyxDBM/install", `{"host":"nergens","versie":"1.2.0"}`, 404},
	}
	for _, c := range cases {
		rec := call(h, "POST", c.path, tok["admin"], c.body)
		if rec.Code != c.want || !strings.Contains(rec.Body.String(), `"error"`) {
			t.Errorf("%s: %d %s", c.name, rec.Code, rec.Body)
		}
	}
	f.nothingCreated()
}

func TestMissingFieldsMessageNamesTheFields(t *testing.T) {
	_, h, tok := newAPI(t)
	rec := call(h, "POST", "/api/v1/modules/FosyxDBM/install", tok["admin"], `{}`)
	if rec.Code != 400 || !strings.Contains(rec.Body.String(), "host") || !strings.Contains(rec.Body.String(), "versie") {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
}

func TestUserGets403AndNoTokenGets401AndNothingStarts(t *testing.T) {
	f, h, tok := newAPI(t)
	for _, method := range []string{"POST", "GET"} {
		if rec := call(h, method, "/api/v1/modules/FosyxDBM/install", tok["user"], goodBody); rec.Code != 403 {
			t.Errorf("%s als user: %d", method, rec.Code)
		}
		for _, bad := range []string{"", "ongeldig"} {
			if rec := call(h, method, "/api/v1/modules/FosyxDBM/install", bad, goodBody); rec.Code != 401 {
				t.Errorf("%s token %q: %d", method, bad, rec.Code)
			}
		}
	}
	f.nothingCreated()
}

func TestGetShowsStatusProgressStepAndLog(t *testing.T) {
	f, h, tok := newAPI(t)
	call(h, "POST", "/api/v1/modules/FosyxDBM/install", tok["admin"], goodBody)
	rec := call(h, "GET", "/api/v1/modules/FosyxDBM/install", tok["admin"], "")
	var m map[string]any
	if rec.Code != 200 || json.Unmarshal(rec.Body.Bytes(), &m) != nil {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	if m["status"] != "wacht" || m["voortgang"] != float64(0) {
		t.Fatalf("%s", rec.Body)
	}
	if log, ok := m["log"].([]any); !ok || len(log) == 0 {
		t.Fatalf("log: %s", rec.Body)
	}
	if _, ok := m["stap"]; !ok {
		t.Fatalf("stap ontbreekt: %s", rec.Body)
	}
	if _, err := RunOnce(context.Background(), f.env, f.rt); err != nil {
		t.Fatal(err)
	}
	rec = call(h, "GET", "/api/v1/modules/FosyxDBM/install", tok["admin"], "")
	m = map[string]any{}
	_ = json.Unmarshal(rec.Body.Bytes(), &m)
	if m["status"] != "klaar" || m["voortgang"] != float64(100) || m["stap"] != "health-check" {
		t.Fatalf("%s", rec.Body)
	}
}

func TestGetWithIdAndUnknownThings(t *testing.T) {
	_, h, tok := newAPI(t)
	if rec := call(h, "GET", "/api/v1/modules/FosyxDBM/install", tok["admin"], ""); rec.Code != 200 || strings.TrimSpace(rec.Body.String()) != "null" {
		t.Fatalf("nog geen installatie hoort 200 null te zijn: %d %s", rec.Code, rec.Body)
	}
	if rec := call(h, "GET", "/api/v1/modules/Nope/install", tok["admin"], ""); rec.Code != 404 {
		t.Errorf("onbekende module: %d", rec.Code)
	}
	if rec := call(h, "GET", "/api/v1/modules/FosyxDBM/install?id=99", tok["admin"], ""); rec.Code != 404 {
		t.Errorf("onbekend id: %d", rec.Code)
	}
}

func TestReinstallAfterFailureOverHTTP(t *testing.T) {
	f, h, tok := newAPI(t)
	f.prov.StartE = context.DeadlineExceeded
	var first InstallStarted
	rec := call(h, "POST", "/api/v1/modules/FosyxDBM/install", tok["admin"], goodBody)
	_ = json.Unmarshal(rec.Body.Bytes(), &first)
	if _, err := RunOnce(context.Background(), f.env, f.rt); err != nil {
		t.Fatal(err)
	}
	rec = call(h, "GET", "/api/v1/modules/FosyxDBM/install", tok["admin"], "")
	if !strings.Contains(rec.Body.String(), `"status":"mislukt"`) {
		t.Fatalf("%s", rec.Body)
	}
	var second InstallStarted
	rec = call(h, "POST", "/api/v1/modules/FosyxDBM/install", tok["admin"], goodBody)
	if rec.Code != 202 || json.Unmarshal(rec.Body.Bytes(), &second) != nil || second.ID == first.ID {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
}
