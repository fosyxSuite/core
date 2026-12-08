package tenants

import (
	"encoding/json"
	"testing"

	"fosyx-platform/features/auth"
)

// De voorbereiding uit de acceptatiecriteria via de echte API: de platformadmin maakt in acme een admin aan met
// dezelfde naam als zijn eigen account; daarna werkt inloggen op de Host van acme.
func TestPlatformAdminPreparesAcmeAdminViaXTenant(t *testing.T) {
	e := newCtxEnv(t)
	boss := e.token("", "boss")
	body := `{"username":"boss","email":"acme-boss@example.com","password":"` + goodPW + `","role":"admin"}`
	rec := e.do("POST", "/api/v1/users", "", boss, map[string]string{"X-Tenant": "acme"}, body)
	if rec.Code != 201 {
		t.Fatalf("aanmaken in acme: %d %s", rec.Code, rec.Body.String())
	}
	var created auth.UserView
	if err := json.Unmarshal(rec.Body.Bytes(), &created); err != nil {
		t.Fatal(err)
	}

	// Niet zichtbaar in default.
	if names := e.usernames(e.do("GET", "/api/v1/users", "", boss, nil, "")); contains(names, "acmeboss") {
		t.Errorf("default ziet acme-gebruiker: %v", names)
	}

	// Login op Host acme geeft een token van acme.
	rec = e.login("acme.example.com", "boss")
	if rec.Code != 200 {
		t.Fatalf("login acme: %d %s", rec.Code, rec.Body.String())
	}
	var res auth.LoginResult
	_ = json.Unmarshal(rec.Body.Bytes(), &res)
	if res.TenantID != e.acme.ID || res.Token == "" {
		t.Fatalf("token hoort bij acme verwacht: %+v", res)
	}
	me := e.do("GET", "/api/v1/auth/me", "", res.Token, nil, "")
	var cu auth.CurrentUser
	_ = json.Unmarshal(me.Body.Bytes(), &cu)
	if me.Code != 200 || cu.TenantID != e.acme.ID || cu.ID != created.ID {
		t.Errorf("me: %d %+v", me.Code, cu)
	}

	// De acme-admin ziet alleen acme en krijgt 404 op een default-gebruiker.
	names := e.usernames(e.do("GET", "/api/v1/users", "", res.Token, nil, ""))
	if len(names) != 3 {
		t.Errorf("acme verwacht boss, acmeboss, acmeann: %v", names)
	}
	path := "/api/v1/users/" + itoa(int64(e.ids["boss"]))
	if rec := e.do("GET", path, "", res.Token, nil, ""); rec.Code != 404 {
		t.Errorf("default-gebruiker via acme: %d", rec.Code)
	}

	// Een X-Tenant-header van een acme-admin wordt genegeerd.
	hdr := map[string]string{"X-Tenant": "default"}
	if names := e.usernames(e.do("GET", "/api/v1/users", "", res.Token, hdr, "")); contains(names, "acmeann") == false {
		t.Errorf("header moet genegeerd worden: %v", names)
	}
}

func TestPlatformAdminLoginStillWinsWithoutHost(t *testing.T) {
	e := newCtxEnv(t)
	boss := e.token("", "boss")
	body := `{"username":"boss","email":"x@example.com","password":"` + goodPW + `","role":"admin"}`
	if rec := e.do("POST", "/api/v1/users", "", boss, map[string]string{"X-Tenant": "acme"}, body); rec.Code != 201 {
		t.Fatalf("aanmaken: %d %s", rec.Code, rec.Body.String())
	}
	rec := e.login("", "boss")
	var res auth.LoginResult
	_ = json.Unmarshal(rec.Body.Bytes(), &res)
	if rec.Code != 200 || res.TenantID != e.def.ID {
		t.Errorf("zonder host hoort de default-admin te winnen: %d %+v", rec.Code, res)
	}
}

func TestPrepareErrorsUnknownAndBlockedXTenant(t *testing.T) {
	e := newCtxEnv(t)
	boss := e.token("", "boss")
	for slug, want := range map[string]int{"onbekend": 404, "gone": 403} {
		rec := e.do("GET", "/api/v1/users", "", boss, map[string]string{"X-Tenant": slug}, "")
		if rec.Code != want {
			t.Errorf("X-Tenant %s: %d, verwacht %d", slug, rec.Code, want)
		}
	}
}

func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}
