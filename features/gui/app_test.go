package gui

import (
	"encoding/json"
	"io/fs"
	"strings"
	"testing"

	"fosyx-platform/web"
)

func TestLoggedInRootLoadsOnlyTheApp(t *testing.T) {
	e := newEnv()
	for _, role := range []string{"admin", "user"} {
		tok := e.login(t, "u-"+role, role)
		w := e.do("GET", "/", tok, nil)
		b := w.Body.String()
		if w.Code != 200 || w.Header().Get("Cache-Control") != "no-store" {
			t.Fatalf("%s: %d", role, w.Code)
		}
		for _, s := range []string{`id="app"`, `src="/gui/static/app.js"`, `href="/gui/static/app.css"`} {
			if !strings.Contains(b, s) {
				t.Errorf("%s: mist %q", role, s)
			}
		}
		if strings.Contains(b, "Hoofdmenu") || strings.Contains(b, tok) {
			t.Errorf("%s: schil of token in de paginabron", role)
		}
	}
}

func TestAppScriptNeedsSession(t *testing.T) {
	e := newEnv()
	for _, f := range []string{"app.js", "app.css"} {
		w := e.do("GET", "/gui/static/"+f, "", nil)
		if w.Code != 302 || w.Header().Get("Location") != "/login" {
			t.Errorf("%s anoniem: %d %q", f, w.Code, w.Header().Get("Location"))
		}
	}
	tok := e.login(t, "beheer", "admin")
	want := 404
	if _, err := fs.Stat(web.FS, "dist/app.js"); err == nil {
		want = 200
	}
	if w := e.do("GET", "/gui/static/app.js", tok, nil); w.Code != want {
		t.Errorf("app.js ingelogd: %d, verwacht %d", w.Code, want)
	}
}

func TestSessionInfoGivesTokenRoleAndName(t *testing.T) {
	e := newEnv()
	tok := e.login(t, "beheer", "admin")
	w := e.do("GET", "/gui/sessie", tok, nil)
	var got SessionInfo
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &got) != nil {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
	if got.Token != tok || got.Role != "admin" || got.Username != "beheer" {
		t.Errorf("%+v", got)
	}
	if w.Header().Get("Cache-Control") != "no-store" {
		t.Error("sessie-info moet no-store zijn")
	}
	if w := e.do("GET", "/gui/sessie", "", nil); w.Code != 401 {
		t.Errorf("anoniem: %d", w.Code)
	}
}

func TestModulesRouteSendsAdminToAppRoute(t *testing.T) {
	e := newEnv()
	w := e.do("GET", "/modules", e.login(t, "beheer", "admin"), nil)
	if w.Code != 302 || w.Header().Get("Location") != "/#/modules" {
		t.Fatalf("%d %q", w.Code, w.Header().Get("Location"))
	}
}
