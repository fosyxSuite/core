package main

import (
	"strings"
	"testing"
)

// De database-endpoints zijn gekoppeld, alleen voor admin; een antwoord bevat nooit een wachtwoord of DSN.
func TestModdbRoutesAreWiredAdminOnlyAndNeedConfirmation(t *testing.T) {
	h := serverMux(t)
	adminTok := loginToken(t, h, "boss", "AdminWachtwoord1!")
	userTok := loginToken(t, h, "ann", "OudWachtwoord123")
	path := "/api/v1/modules/FosyxLog/database"
	del := path + "?actie=verwijderen&bevestig=true"

	for _, tok := range []string{"", "ongeldig"} {
		if rec := doReq(h, "POST", path, tok, ""); rec.Code != 401 {
			t.Errorf("POST token %q: %d", tok, rec.Code)
		}
		if rec := doReq(h, "DELETE", del, tok, ""); rec.Code != 401 {
			t.Errorf("DELETE token %q: %d", tok, rec.Code)
		}
	}
	if rec := doReq(h, "POST", path, userTok, ""); rec.Code != 403 {
		t.Errorf("POST als user: %d", rec.Code)
	}
	if rec := doReq(h, "DELETE", del, userTok, ""); rec.Code != 403 {
		t.Errorf("DELETE als user: %d", rec.Code)
	}

	if rec := doReq(h, "DELETE", path+"?actie=verwijderen", adminTok, ""); rec.Code != 400 {
		t.Errorf("DELETE zonder bevestig: %d", rec.Code)
	}
	if rec := doReq(h, "DELETE", path+"?actie=weg&bevestig=true", adminTok, ""); rec.Code != 400 {
		t.Errorf("DELETE met onbekende actie: %d", rec.Code)
	}
	if rec := doReq(h, "DELETE", "/api/v1/modules/NietBekend/database?actie=bewaren&bevestig=true", adminTok, ""); rec.Code != 404 {
		t.Errorf("DELETE onbekende database: %d", rec.Code)
	}

	rec := doReq(h, "POST", path, adminTok, "")
	if rec.Code != 201 {
		t.Fatalf("POST als admin: %d %s", rec.Code, rec.Body)
	}
	body := strings.ToLower(rec.Body.String())
	for _, bad := range []string{"password", "wachtwoord", "postgres://", "dsn"} {
		if strings.Contains(body, bad) {
			t.Errorf("antwoord bevat %q: %s", bad, body)
		}
	}
	if !strings.Contains(body, "fosyx_fosyxlog") {
		t.Errorf("databasenaam ontbreekt: %s", body)
	}
}
