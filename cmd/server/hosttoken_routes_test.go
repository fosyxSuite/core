package main

import "testing"

// POST /api/v1/hosts/token-setup is in de echte server gekoppeld: alleen admin, 401 zonder token, 403 voor user, 400 bij leeg adres.
func TestHosttokenRouteIsWiredAdminOnly(t *testing.T) {
	h := serverMux(t)
	adminTok := loginToken(t, h, "boss", "AdminWachtwoord1!")
	userTok := loginToken(t, h, "ann", "OudWachtwoord123")
	p := "/api/v1/hosts/token-setup"
	for _, tok := range []string{"", "ongeldig"} {
		if rec := doReq(h, "POST", p, tok, `{}`); rec.Code != 401 {
			t.Errorf("token %q: %d", tok, rec.Code)
		}
	}
	if rec := doReq(h, "POST", p, userTok, `{}`); rec.Code != 403 {
		t.Errorf("als user: %d", rec.Code)
	}
	if rec := doReq(h, "POST", p, adminTok, `{"admin_password":"x"}`); rec.Code != 400 {
		t.Errorf("zonder adres: %d", rec.Code)
	}
}
