package main

import "testing"

// De databasehealth-endpoints zijn in de echte server gekoppeld: zonder token 401, onbekend cluster 404 voor admin én user.
func TestDbhealthRoutesAreWired(t *testing.T) {
	h := serverMux(t)
	adminTok := loginToken(t, h, "boss", "AdminWachtwoord1!")
	userTok := loginToken(t, h, "ann", "OudWachtwoord123")
	for _, p := range []string{"/api/v1/databases/clusters/1/health", "/api/v1/databases/clusters/1/health/trend"} {
		for _, tok := range []string{"", "ongeldig"} {
			if rec := doReq(h, "GET", p, tok, ""); rec.Code != 401 {
				t.Errorf("%s token %q: %d", p, tok, rec.Code)
			}
		}
		for _, tok := range []string{adminTok, userTok} {
			if rec := doReq(h, "GET", p, tok, ""); rec.Code != 404 {
				t.Errorf("%s onbekend cluster: %d", p, rec.Code)
			}
		}
	}
}
