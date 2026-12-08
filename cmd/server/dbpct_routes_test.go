package main

import "testing"

// De dbpct- en template-endpoints zijn in de echte server gekoppeld, met de juiste rollen en invoercontroles.
func TestDbpctAndTemplateRoutesAreWiredWithRoles(t *testing.T) {
	h := serverMux(t)
	adminTok := loginToken(t, h, "boss", "AdminWachtwoord1!")
	userTok := loginToken(t, h, "ann", "OudWachtwoord123")
	execPath := "/api/v1/hosts/1/containers/101/exec"
	execBody := `{"program":"mkdir","args":["-p","/opt/x"]}`
	listPath := "/api/v1/hosts/1/templates"
	downPath := listPath + "/download"
	downBody := `{"template":"debian-12-standard_12.7-1_amd64.tar.zst","storage":"local"}`

	cases := []struct{ method, path, body string }{
		{"POST", execPath, execBody},
		{"GET", listPath, ""},
		{"POST", downPath, downBody},
	}
	for _, c := range cases {
		for _, tok := range []string{"", "ongeldig"} {
			if rec := doReq(h, c.method, c.path, tok, c.body); rec.Code != 401 {
				t.Errorf("%s %s token %q: %d", c.method, c.path, tok, rec.Code)
			}
		}
		if rec := doReq(h, c.method, c.path, userTok, c.body); rec.Code != 403 {
			t.Errorf("%s %s als user: %d", c.method, c.path, rec.Code)
		}
	}

	if rec := doReq(h, "POST", execPath, adminTok, execBody); rec.Code != 404 {
		t.Errorf("exec met onbekende host: %d", rec.Code)
	}
	if rec := doReq(h, "POST", execPath, adminTok, `{"program":"rm","args":["-rf","/"]}`); rec.Code != 400 {
		t.Errorf("exec rm -rf /: %d", rec.Code)
	}
	if rec := doReq(h, "POST", execPath, adminTok, `{"program":"cat","args":["a;b"]}`); rec.Code != 400 {
		t.Errorf("exec met shell-teken: %d", rec.Code)
	}
	if rec := doReq(h, "POST", "/api/v1/hosts/1/containers/abc/exec", adminTok, execBody); rec.Code != 400 {
		t.Errorf("exec met ongeldige vmid: %d", rec.Code)
	}
	if rec := doReq(h, "GET", listPath, adminTok, ""); rec.Code != 404 {
		t.Errorf("templates met onbekende host: %d", rec.Code)
	}
	if rec := doReq(h, "POST", downPath, adminTok, `{}`); rec.Code != 400 {
		t.Errorf("download zonder template en storage: %d", rec.Code)
	}
	if rec := doReq(h, "POST", downPath, adminTok, downBody); rec.Code != 404 {
		t.Errorf("download met onbekende host: %d", rec.Code)
	}
}
