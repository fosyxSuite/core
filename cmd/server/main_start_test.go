package main

import (
	"encoding/json"
	"testing"
)

type usersPage struct {
	Items []struct {
		Username string `json:"username"`
		Role     string `json:"role"`
	} `json:"items"`
	Total  int `json:"total"`
	Limit  int `json:"limit"`
	Offset int `json:"offset"`
}

func TestMainPathSeededLoginThenListLimitOne(t *testing.T) {
	h := serverMux(t)
	tok := loginToken(t, h, "boss", "AdminWachtwoord1!")
	rec := doReq(h, "GET", "/api/v1/users?limit=1&offset=0", tok, "")
	var p usersPage
	if err := json.Unmarshal(rec.Body.Bytes(), &p); err != nil || rec.Code != 200 {
		t.Fatalf("lijst: %d %s", rec.Code, rec.Body.String())
	}
	if len(p.Items) != 1 || p.Total < 2 || p.Limit != 1 || p.Offset != 0 {
		t.Errorf("pagina: %+v", p)
	}
}

func TestMainPathListDefaultsRoleFilterAndErrors(t *testing.T) {
	h := serverMux(t)
	tok := loginToken(t, h, "boss", "AdminWachtwoord1!")
	var p usersPage
	rec := doReq(h, "GET", "/api/v1/users", tok, "")
	_ = json.Unmarshal(rec.Body.Bytes(), &p)
	if rec.Code != 200 || p.Limit != 50 || p.Offset != 0 {
		t.Errorf("defaults: %d %+v", rec.Code, p)
	}
	rec = doReq(h, "GET", "/api/v1/users?role=admin", tok, "")
	p = usersPage{}
	_ = json.Unmarshal(rec.Body.Bytes(), &p)
	if rec.Code != 200 || p.Total != 1 || len(p.Items) != 1 || p.Items[0].Role != "admin" {
		t.Errorf("role=admin: %d %s", rec.Code, rec.Body.String())
	}
	for _, q := range []string{"limit=500", "limit=0", "limit=abc", "offset=-1", "role=onbekend"} {
		if rec := doReq(h, "GET", "/api/v1/users?"+q, tok, ""); rec.Code != 400 {
			t.Errorf("%s: %d", q, rec.Code)
		}
	}
}
