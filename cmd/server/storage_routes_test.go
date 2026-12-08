package main

import (
	"strings"
	"testing"
)

// De storage-API is in de echte server gekoppeld, alleen voor admin, met tenantcontext.
func TestStorageRoutesAreWiredAdminOnly(t *testing.T) {
	h := serverMux(t)
	adminTok := loginToken(t, h, "boss", "AdminWachtwoord1!")
	userTok := loginToken(t, h, "ann", "OudWachtwoord123")
	base := "/api/v1/storage"
	cases := []struct{ method, path string }{
		{"PUT", base + "/objects/a.txt"}, {"GET", base + "/objects/a.txt"}, {"DELETE", base + "/objects/a.txt"},
		{"GET", base + "/objects"}, {"GET", base + "/objects/a.txt/versies"}, {"GET", base + "/quota"},
	}
	for _, c := range cases {
		if rec := doReq(h, c.method, c.path, "", "x"); rec.Code != 401 {
			t.Errorf("%s %s anoniem: %d", c.method, c.path, rec.Code)
		}
		if rec := doReq(h, c.method, c.path, userTok, "x"); rec.Code != 403 {
			t.Errorf("%s %s als user: %d", c.method, c.path, rec.Code)
		}
	}
	if rec := doReq(h, "PUT", base+"/objects/a.txt", adminTok, "hallo"); rec.Code != 201 {
		t.Fatalf("PUT als admin: %d %s", rec.Code, rec.Body.String())
	}
	if rec := doReq(h, "GET", base+"/objects/a.txt", adminTok, ""); rec.Code != 200 || rec.Body.String() != "hallo" {
		t.Errorf("GET als admin: %d %q", rec.Code, rec.Body.String())
	}
	if rec := doReq(h, "GET", base+"/quota", adminTok, ""); rec.Code != 200 || !strings.Contains(rec.Body.String(), "quotum") {
		t.Errorf("quota: %d %s", rec.Code, rec.Body.String())
	}
	if rec := doReq(h, "GET", base+"/objects/onbekend", adminTok, ""); rec.Code != 404 {
		t.Errorf("onbekend: %d", rec.Code)
	}
}
