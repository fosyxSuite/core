package main

import "testing"

// De hostperms-endpoints zijn in de echte server gekoppeld: alleen admin, 401 zonder token, 400 bij ongeldige invoer, 404 bij onbekende host.
func TestHostpermsRoutesAreWiredWithRoles(t *testing.T) {
	h := serverMux(t)
	adminTok := loginToken(t, h, "boss", "AdminWachtwoord1!")
	userTok := loginToken(t, h, "ann", "OudWachtwoord123")
	get := "/api/v1/hosts/1/permissions"
	fix := get + "/fix"
	body := `{"wachtwoord":"x"}`
	for _, c := range []struct{ method, path, body string }{{"GET", get, ""}, {"POST", fix, body}} {
		for _, tok := range []string{"", "ongeldig"} {
			if rec := doReq(h, c.method, c.path, tok, c.body); rec.Code != 401 {
				t.Errorf("%s %s token %q: %d", c.method, c.path, tok, rec.Code)
			}
		}
		if rec := doReq(h, c.method, c.path, userTok, c.body); rec.Code != 403 {
			t.Errorf("%s %s als user: %d", c.method, c.path, rec.Code)
		}
	}
	if rec := doReq(h, "GET", get, adminTok, ""); rec.Code != 404 {
		t.Errorf("permissions onbekende host: %d", rec.Code)
	}
	if rec := doReq(h, "POST", fix, adminTok, `{}`); rec.Code != 400 {
		t.Errorf("fix zonder sleutel of wachtwoord: %d", rec.Code)
	}
}
