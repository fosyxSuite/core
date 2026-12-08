package main

import "testing"

// POST /api/v1/databases/clusters en de opruim-endpoints zijn in de echte server gekoppeld, met de juiste rollen en controles.
func TestDbinstallRoutesAreWiredWithRoles(t *testing.T) {
	h := serverMux(t)
	adminTok := loginToken(t, h, "boss", "AdminWachtwoord1!")
	userTok := loginToken(t, h, "ann", "OudWachtwoord123")
	create := "/api/v1/databases/clusters"
	valid := `{"host":99,"naam":"crm-db","nodes":1}`
	cases := []struct{ path, body string }{
		{create, valid},
		{"/api/v1/databases/operations/abc/cleanup", ""},
		{"/api/v1/databases/operations/abc/keep", ""},
	}
	for _, c := range cases {
		for _, tok := range []string{"", "ongeldig"} {
			if rec := doReq(h, "POST", c.path, tok, c.body); rec.Code != 401 {
				t.Errorf("%s token %q: %d", c.path, tok, rec.Code)
			}
		}
		if rec := doReq(h, "POST", c.path, userTok, c.body); rec.Code != 403 {
			t.Errorf("%s als user: %d", c.path, rec.Code)
		}
	}
	if rec := doReq(h, "POST", create, adminTok, `{"host":1,"naam":"","nodes":1}`); rec.Code != 400 {
		t.Errorf("lege naam: %d", rec.Code)
	}
	if rec := doReq(h, "POST", create, adminTok, `{"host":1,"naam":"x","nodes":0}`); rec.Code != 400 {
		t.Errorf("nodes 0: %d", rec.Code)
	}
	if rec := doReq(h, "POST", create, adminTok, valid); rec.Code != 404 {
		t.Errorf("onbekende host: %d", rec.Code)
	}
	if rec := doReq(h, "POST", "/api/v1/databases/operations/onbekend/cleanup", adminTok, ""); rec.Code != 404 {
		t.Errorf("cleanup onbekend: %d", rec.Code)
	}
}
