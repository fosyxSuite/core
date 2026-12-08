package main

import (
	"strings"
	"testing"

	"fosyx-platform/features/modules"
)

// De installatie-endpoints zijn in de echte server gekoppeld, met de juiste rollen.
func TestInstallRoutesAreWiredWithRoles(t *testing.T) {
	h := serverMux(t)
	adminTok := loginToken(t, h, "boss", "AdminWachtwoord1!")
	userTok := loginToken(t, h, "ann", "OudWachtwoord123")
	cat := modules.CurrentCatalog()
	if len(cat) == 0 {
		t.Fatal("de catalogus is leeg")
	}
	m := cat[0]
	path := "/api/v1/modules/" + m.Naam + "/install"
	body := `{"host":"pve1","versie":"` + m.Versie + `"}`

	for _, tok := range []string{"", "ongeldig"} {
		if rec := doReq(h, "POST", path, tok, body); rec.Code != 401 {
			t.Errorf("POST token %q: %d", tok, rec.Code)
		}
		if rec := doReq(h, "GET", path, tok, ""); rec.Code != 401 {
			t.Errorf("GET token %q: %d", tok, rec.Code)
		}
	}
	if rec := doReq(h, "POST", path, userTok, body); rec.Code != 403 {
		t.Errorf("POST als user: %d", rec.Code)
	}
	if rec := doReq(h, "GET", path, userTok, ""); rec.Code != 403 {
		t.Errorf("GET als user: %d", rec.Code)
	}
	if rec := doReq(h, "POST", path, adminTok, `{}`); rec.Code != 400 {
		t.Errorf("POST zonder host en versie: %d", rec.Code)
	}
	if rec := doReq(h, "POST", path, adminTok, body); rec.Code != 404 {
		t.Errorf("POST met onbekende host: %d", rec.Code)
	}
	if rec := doReq(h, "POST", "/api/v1/modules/bestaat-niet/install", adminTok, body); rec.Code != 404 {
		t.Errorf("POST onbekende module: %d", rec.Code)
	}
	rec := doReq(h, "GET", path, adminTok, "")
	if rec.Code != 200 || strings.TrimSpace(rec.Body.String()) != "null" {
		t.Errorf("GET zonder installatie: %d %s", rec.Code, rec.Body)
	}
	if rec := doReq(h, "GET", "/api/v1/modules/bestaat-niet/install", adminTok, ""); rec.Code != 404 {
		t.Errorf("GET onbekende module: %d", rec.Code)
	}
}
