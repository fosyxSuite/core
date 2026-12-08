package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"fosyx-platform/features/auth"
	"fosyx-platform/platform"
)

// serverMux zet de routing op zoals main() doet: newMux met de gedeelde, geseede opslag, in Wrap.
func serverMux(t *testing.T) http.Handler {
	t.Helper()
	t.Setenv("BOOTSTRAP_ADMIN_USER", "")
	t.Setenv("BOOTSTRAP_ADMIN_PASSWORD", "")
	t.Setenv("TEST_ACCOUNTS", "boss:AdminWachtwoord1!:admin,ann:OudWachtwoord123:user")
	// Hersteld: zonder DATA_DIR schrijft de opslag naar "data" in de werkmap; die is alleen-lezen en PUT geeft dan 500.
	t.Setenv("DATA_DIR", t.TempDir())
	now := func() time.Time { return time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC) }
	kv := platform.NewMemoryKV(now)
	deps := platform.Deps{Now: now, KV: kv, Auth: &platform.Auth{Secret: []byte("geheim"), Now: now, KV: kv}}
	store := auth.NewStore(deps)
	if err := auth.SeedOnStart(context.Background(), deps, store); err != nil {
		t.Fatal(err)
	}
	return platform.Wrap(auth.ValidateLoginBody(newMux(deps, store)))
}

func doReq(h http.Handler, method, path, token, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func loginToken(t *testing.T, h http.Handler, user, pw string) string {
	t.Helper()
	rec := doReq(h, "POST", "/api/v1/auth/login", "", `{"username":"`+user+`","password":"`+pw+`"}`)
	body := rec.Body.String()
	i := strings.Index(body, `"token":"`)
	if rec.Code != 200 || i < 0 {
		t.Fatalf("login: %d %s", rec.Code, body)
	}
	rest := body[i+len(`"token":"`):]
	return rest[:strings.Index(rest, `"`)]
}

func TestServerRoutingCreateAndGetUser(t *testing.T) {
	h := serverMux(t)
	admin := loginToken(t, h, "boss", "AdminWachtwoord1!")
	body := `{"username":"jan","email":"jan@example.com","password":"Geheim12345!","role":"user"}`
	rec := doReq(h, "POST", "/api/v1/users", admin, body)
	if rec.Code != 201 || strings.Contains(strings.ToLower(rec.Body.String()), "password") ||
		!strings.Contains(rec.Body.String(), `"blocked":false`) || !strings.Contains(rec.Body.String(), `"email":"jan@example.com"`) {
		t.Fatalf("create: %d %s", rec.Code, rec.Body.String())
	}
	if rec := doReq(h, "POST", "/api/v1/users", admin, body); rec.Code != 409 {
		t.Errorf("dubbele username: %d", rec.Code)
	}
	other := `{"username":"piet","email":"JAN@example.com","password":"Geheim12345!","role":"user"}`
	if rec := doReq(h, "POST", "/api/v1/users", admin, other); rec.Code != 409 {
		t.Errorf("dubbel email: %d", rec.Code)
	}
	bad := doReq(h, "POST", "/api/v1/users", admin, `{"username":"","email":"geen-email","password":"","role":"baas"}`)
	if bad.Code != 400 {
		t.Errorf("ongeldig: %d", bad.Code)
	}
	if rec := doReq(h, "GET", "/api/v1/users/99999", admin, ""); rec.Code != 404 {
		t.Errorf("onbekend id: %d", rec.Code)
	}
	if rec := doReq(h, "GET", "/api/v1/users/abc", admin, ""); rec.Code != 400 {
		t.Errorf("niet-numeriek id: %d", rec.Code)
	}
	list := doReq(h, "GET", "/api/v1/users", admin, "")
	if list.Code != 200 || !strings.Contains(list.Body.String(), `"email"`) || !strings.Contains(list.Body.String(), `"blocked"`) {
		t.Errorf("lijst: %d %s", list.Code, list.Body.String())
	}
}

func TestServerRoutingUserRoleAndNoToken(t *testing.T) {
	h := serverMux(t)
	user := loginToken(t, h, "ann", "OudWachtwoord123")
	body := `{"username":"jan","email":"jan@example.com","password":"Geheim12345!","role":"user"}`
	if rec := doReq(h, "POST", "/api/v1/users", user, body); rec.Code != 403 {
		t.Errorf("POST als user: %d", rec.Code)
	}
	if rec := doReq(h, "GET", "/api/v1/users/1", user, ""); rec.Code != 403 {
		t.Errorf("GET als user: %d", rec.Code)
	}
	for _, tok := range []string{"", "ongeldig"} {
		if rec := doReq(h, "POST", "/api/v1/users", tok, body); rec.Code != 401 {
			t.Errorf("POST token %q: %d", tok, rec.Code)
		}
		if rec := doReq(h, "GET", "/api/v1/users/1", tok, ""); rec.Code != 401 {
			t.Errorf("GET token %q: %d", tok, rec.Code)
		}
	}
}

// Hersteld: newMux geeft een buitenste mux (MountAuth) die alles via "/" doorgeeft aan de binnenste, dus mux.Handler
// meldt altijd "/". Nu wordt echt een verzoek gedaan: een gekoppelde route geeft nooit 404 of 405.
func TestServerRoutingRegistersEveryGeneratedRoute(t *testing.T) {
	deps := platform.Deps{Now: time.Now, Auth: &platform.Auth{Secret: []byte("x"), Now: time.Now}}
	mux := newMux(deps, auth.NewMemStore())
	for _, p := range auth.Routes {
		parts := strings.SplitN(p, " ", 2)
		req := httptest.NewRequest(parts[0], strings.ReplaceAll(parts[1], "{id}", "1"), strings.NewReader("{}"))
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		if rec.Code == http.StatusNotFound || rec.Code == http.StatusMethodNotAllowed {
			t.Errorf("route %q niet gekoppeld in newMux (kreeg %d)", p, rec.Code)
		}
	}
}
