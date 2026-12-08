package gui

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"fosyx-platform/platform"
)

var t0 = time.Date(2026, 12, 7, 12, 0, 0, 0, time.UTC)

type env struct {
	mux *http.ServeMux
	kv  *platform.MemoryKV
}

func newEnv() env {
	kv := platform.NewMemoryKV(func() time.Time { return t0 })
	deps := platform.Deps{KV: kv, Now: func() time.Time { return t0 }}
	json := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		platform.WriteJSON(w, 200, map[string]string{"name": "Fosyx Platform"})
	})
	mux := http.NewServeMux()
	Mount(mux, deps, json)
	return env{mux, kv}
}

func (e env) login(t *testing.T, name, role string) string {
	t.Helper()
	tok := "tok-" + name
	p := platform.Principal{ID: 1, Username: name, Role: role}
	if err := platform.SaveSession(context.Background(), e.kv, tok, p, time.Hour); err != nil {
		t.Fatal(err)
	}
	return tok
}

func (e env) do(method, path, token string, hdr map[string]string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, path, nil)
	if token != "" {
		r.AddCookie(&http.Cookie{Name: CookieName, Value: token})
	}
	for k, v := range hdr {
		r.Header.Set(k, v)
	}
	w := httptest.NewRecorder()
	e.mux.ServeHTTP(w, r)
	return w
}

func TestAnonymousRootShowsLoginForm(t *testing.T) {
	e := newEnv()
	w := e.do("GET", "/", "", nil)
	b := w.Body.String()
	if w.Code != 200 || !strings.Contains(w.Header().Get("Content-Type"), "text/html") {
		t.Fatalf("status %d", w.Code)
	}
	for _, s := range []string{`name="username"`, `name="password"`, ">Inloggen</button>"} {
		if !strings.Contains(b, s) {
			t.Errorf("login mist %q", s)
		}
	}
	if strings.Contains(b, "Uitloggen") {
		t.Error("login toont de schil")
	}
}

func TestRootWithJSONAcceptKeepsOldJSON(t *testing.T) {
	w := newEnv().do("GET", "/", "", map[string]string{"Accept": "application/json"})
	if w.Code != 200 || !strings.Contains(w.Body.String(), "Fosyx Platform") {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
}

func TestAnonymousProtectedPageRedirects(t *testing.T) {
	w := newEnv().do("GET", "/modules", "", nil)
	if w.Code != 302 || w.Header().Get("Location") != "/login" {
		t.Fatalf("%d %q", w.Code, w.Header().Get("Location"))
	}
}

func TestInvalidOrExpiredTokenRedirectsAndClearsCookie(t *testing.T) {
	w := newEnv().do("GET", "/modules", "verlopen-token", nil)
	if w.Code != 302 || w.Header().Get("Location") != "/login" {
		t.Fatalf("%d", w.Code)
	}
	if c := w.Result().Cookies(); len(c) == 0 || c[0].MaxAge >= 0 {
		t.Errorf("cookie niet gewist: %+v", c)
	}
	w = newEnv().do("GET", "/", "verlopen-token", nil)
	if w.Code != 200 || !strings.Contains(w.Body.String(), `id="login-form"`) {
		t.Errorf("/ met ongeldig token moet login tonen: %d", w.Code)
	}
}

func TestUserGets403WithoutAdminContent(t *testing.T) {
	e := newEnv()
	tok := e.login(t, "jan", "user")
	w := e.do("GET", "/modules", tok, nil)
	b := w.Body.String()
	if w.Code != 403 || !strings.Contains(b, "U heeft geen toegang") {
		t.Fatalf("%d", w.Code)
	}
	if strings.Contains(b, `href="/modules"`) || strings.Contains(b, "Binnenkort beschikbaar") {
		t.Error("beheerinhoud zichtbaar voor user")
	}
	if w := e.do("GET", "/", tok, nil); w.Code != 200 || strings.Contains(w.Body.String(), `href="/modules"`) {
		t.Errorf("start voor user: %d", w.Code)
	}
}

func TestLoginPageRedirectsWhenLoggedIn(t *testing.T) {
	e := newEnv()
	w := e.do("GET", "/login", e.login(t, "beheer", "admin"), nil)
	if w.Code != 302 || w.Header().Get("Location") != "/" {
		t.Fatalf("%d", w.Code)
	}
	if w := e.do("GET", "/login", "", nil); w.Code != 200 {
		t.Errorf("login anoniem: %d", w.Code)
	}
}

func TestSessionEndpointSetsCookieOnlyForValidToken(t *testing.T) {
	e := newEnv()
	tok := e.login(t, "beheer", "admin")
	w := e.do("POST", "/gui/sessie", "", map[string]string{"Authorization": "Bearer " + tok})
	c := w.Result().Cookies()
	if w.Code != 204 || len(c) != 1 || c[0].Value != tok || !c[0].HttpOnly {
		t.Fatalf("%d %+v", w.Code, c)
	}
	if w := e.do("POST", "/gui/sessie", "", map[string]string{"Authorization": "Bearer fout"}); w.Code != 401 {
		t.Errorf("ongeldig token: %d", w.Code)
	}
}

func TestLogoutEndsSessionAndBackShowsNoAdminPage(t *testing.T) {
	e := newEnv()
	tok := e.login(t, "beheer", "admin")
	if w := e.do("POST", "/gui/uitloggen", tok, nil); w.Code != 204 {
		t.Fatalf("%d", w.Code)
	}
	if _, ok := platform.LoadSession(context.Background(), e.kv, tok); ok {
		t.Error("sessie nog actief")
	}
	if w := e.do("GET", "/modules", tok, nil); w.Code != 302 {
		t.Errorf("na uitloggen: %d", w.Code)
	}
}

func TestPagesAndStaticUseOnlyOwnHost(t *testing.T) {
	e := newEnv()
	tok := e.login(t, "beheer", "admin")
	bodies := []string{e.do("GET", "/", "", nil).Body.String(), e.do("GET", "/", tok, nil).Body.String()}
	for _, f := range []string{"gui.css", "gui.js"} {
		w := e.do("GET", "/gui/static/"+f, "", nil)
		if w.Code != 200 {
			t.Fatalf("%s: %d", f, w.Code)
		}
		bodies = append(bodies, w.Body.String())
	}
	for _, b := range bodies {
		if strings.Contains(b, "http://") || strings.Contains(b, "https://") || strings.Contains(b, "//cdn") {
			t.Error("verwijzing naar een externe host")
		}
	}
}

func TestScriptHasDutchMessagesAndCookieBasedCalls(t *testing.T) {
	js := e2(t, "/gui/static/gui.js")
	for _, s := range []string{
		"Onjuiste gebruikersnaam of wachtwoord", "Vul gebruikersnaam en wachtwoord in",
		"/api/v1/auth/login", "/gui/sessie", "/gui/uitloggen", "dt2_token", "removeItem",
	} {
		if !strings.Contains(js, s) {
			t.Errorf("gui.js mist %q", s)
		}
	}
	if strings.Contains(js, "/api/v1/auth/logout") {
		t.Error("uitloggen loopt via /gui/uitloggen met de cookie, niet met een token in de pagina")
	}
}

func e2(t *testing.T, path string) string {
	t.Helper()
	return newEnv().do("GET", path, "", nil).Body.String()
}
