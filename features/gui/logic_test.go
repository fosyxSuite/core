package gui

import "testing"

func TestDecide(t *testing.T) {
	cases := []struct {
		name     string
		loggedIn bool
		role     string
		page     PageDef
		want     Decision
	}{
		{"anoniem op start", false, "", PageStart, Decision{302, "/login"}},
		{"anoniem op beheer", false, "", PageModules, Decision{302, "/login"}},
		{"anoniem met rolwaarde blijft anoniem", false, "admin", PageModules, Decision{302, "/login"}},
		{"admin op beheer", true, "admin", PageModules, Decision{Status: 200}},
		{"user op beheer", true, "user", PageModules, Decision{Status: 403}},
		{"Admin met hoofdletter is geen admin", true, "Admin", PageModules, Decision{Status: 403}},
		{"user op start", true, "user", PageStart, Decision{Status: 200}},
		{"admin op start", true, "admin", PageStart, Decision{Status: 200}},
	}
	for _, c := range cases {
		if got := Decide(c.loggedIn, c.role, c.page); got != c.want {
			t.Errorf("%s: %+v, wil %+v", c.name, got, c.want)
		}
	}
}

func TestMenuFor(t *testing.T) {
	admin := MenuFor("admin", "/modules")
	if len(admin) != 2 || admin[0].Label != "Start" || admin[0].Href != "/" || admin[0].Active ||
		admin[1].Label != "Modules" || admin[1].Href != "/modules" || !admin[1].Active {
		t.Fatalf("admin-menu onjuist: %+v", admin)
	}
	if admin[0].Icon != "home" || admin[1].Icon != "modules" {
		t.Errorf("iconen onjuist: %+v", admin)
	}
	user := MenuFor("user", "/")
	if len(user) != 1 || user[0].Label != "Start" || !user[0].Active {
		t.Fatalf("user-menu onjuist: %+v", user)
	}
	for _, m := range MenuFor("admin", "/onbekend") {
		if m.Active {
			t.Errorf("niets mag actief zijn bij onbekend pad: %+v", m)
		}
	}
}

func TestWantsJSON(t *testing.T) {
	cases := map[string]bool{
		"":                                false,
		"*/*":                             false,
		"application/json":                true,
		"Application/JSON, text/plain":    true,
		"text/html,application/xhtml+xml": false,
		"text/html, application/json":     false,
		"text/plain":                      false,
	}
	for in, want := range cases {
		if got := WantsJSON(in); got != want {
			t.Errorf("WantsJSON(%q) = %v, wil %v", in, got, want)
		}
	}
}

func TestInitial(t *testing.T) {
	cases := map[string]string{"admin": "A", "  jan": "J", "émile": "É", "": "?", "   ": "?"}
	for in, want := range cases {
		if got := Initial(in); got != want {
			t.Errorf("Initial(%q) = %q, wil %q", in, got, want)
		}
	}
}
