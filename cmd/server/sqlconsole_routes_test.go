package main

import "testing"

// De SQL-console is in de echte server gekoppeld en alleen voor admin.
func TestSqlconsoleRoutesAreWiredAdminOnly(t *testing.T) {
	h := serverMux(t)
	adminTok := loginToken(t, h, "boss", "AdminWachtwoord1!")
	userTok := loginToken(t, h, "ann", "OudWachtwoord123")
	base := "/api/v1/databases/sqlconsole"
	cases := []struct{ method, path, body string }{
		{"POST", base + "/sessions", `{"cluster_id":1}`},
		{"POST", base + "/sessions/x/query", `{"sql":"SELECT 1"}`},
		{"DELETE", base + "/sessions/x", ""},
		{"GET", base + "/history?cluster=1", ""},
	}
	for _, c := range cases {
		if rec := doReq(h, c.method, c.path, "", c.body); rec.Code != 401 {
			t.Errorf("%s %s anoniem: %d", c.method, c.path, rec.Code)
		}
		if rec := doReq(h, c.method, c.path, userTok, c.body); rec.Code != 403 {
			t.Errorf("%s %s als user: %d", c.method, c.path, rec.Code)
		}
	}
	if rec := doReq(h, "POST", base+"/sessions", adminTok, `{"cluster_id":1}`); rec.Code != 404 {
		t.Errorf("onbekend cluster als admin: %d", rec.Code)
	}
	if rec := doReq(h, "DELETE", base+"/sessions/x", adminTok, ""); rec.Code != 204 {
		t.Errorf("sluiten is idempotent: %d", rec.Code)
	}
}
