package gui

import (
	"strings"
	"testing"
)

func TestSplitToken(t *testing.T) {
	cases := []struct {
		in, tok, rest string
		found         bool
	}{
		{"", "", "", false},
		{"a=1", "", "a=1", false},
		{"token=abc", "abc", "", true},
		{"dt_token=abc&x=1", "abc", "x=1", true},
		{"x=1&token=abc", "abc", "x=1", true},
		{"token=", "", "", true},
	}
	for _, c := range cases {
		tok, rest, found := SplitToken(c.in)
		if tok != c.tok || rest != c.rest || found != c.found {
			t.Errorf("%q: %q %q %v", c.in, tok, rest, found)
		}
	}
}

func TestQueryTokenIsStrippedForAdminAndUser(t *testing.T) {
	e := newEnv()
	for _, role := range []string{"admin", "user"} {
		tok := e.login(t, "n-"+role, role)
		for _, path := range []string{"/?token=" + tok, "/?dt_token=" + tok, "/login?token=" + tok} {
			w := e.do("GET", path, "", nil)
			loc := w.Header().Get("Location")
			if w.Code != 302 || strings.Contains(loc, tok) || strings.Contains(loc, "token") {
				t.Fatalf("%s: %d %q", path, w.Code, loc)
			}
			c := w.Result().Cookies()
			if len(c) != 1 || c[0].Value != tok || !c[0].HttpOnly {
				t.Errorf("%s: cookie %+v", path, c)
			}
		}
	}
}

func TestQueryTokenOnProtectedPageKeepsOtherParams(t *testing.T) {
	e := newEnv()
	tok := e.login(t, "beheer", "admin")
	w := e.do("GET", "/modules?x=1&token="+tok, "", nil)
	if w.Code != 302 || w.Header().Get("Location") != "/modules?x=1" {
		t.Fatalf("%d %q", w.Code, w.Header().Get("Location"))
	}
}

func TestInvalidQueryTokenGivesNoSessionAndNoTokenInLocation(t *testing.T) {
	e := newEnv()
	w := e.do("GET", "/modules?token=fout", "", nil)
	if w.Code != 302 || strings.Contains(w.Header().Get("Location"), "fout") || len(w.Result().Cookies()) != 0 {
		t.Fatalf("%d %q %v", w.Code, w.Header().Get("Location"), w.Result().Cookies())
	}
	if w := e.do("GET", w.Header().Get("Location"), "", nil); w.Code != 302 || w.Header().Get("Location") != "/login" {
		t.Errorf("daarna: %d", w.Code)
	}
}

func TestPageSourceHasNoTokenAndScriptStripsFragment(t *testing.T) {
	e := newEnv()
	tok := e.login(t, "beheer", "admin")
	for _, path := range []string{"/", "/modules"} {
		b := e.do("GET", path, tok, nil).Body.String()
		if strings.Contains(b, tok) || strings.Contains(b, "fosyx-sessie") {
			t.Errorf("%s: token in de paginabron", path)
		}
	}
	js := e2(t, "/gui/static/gui.js")
	for _, s := range []string{"history.replaceState", "dt_token", "/gui/sessie"} {
		if !strings.Contains(js, s) {
			t.Errorf("gui.js mist %q", s)
		}
	}
	// Hersteld: gui.js mag een oud token uit de opslag wissen (removeItem, zie gui_test), maar nooit een token opslaan.
	for _, bad := range []string{"setItem", "sessionStorage"} {
		if strings.Contains(js, bad) {
			t.Errorf("gui.js bewaart een token in browseropslag (%s)", bad)
		}
	}
}
