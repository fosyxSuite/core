package auth

import (
	"strings"
	"testing"
)

func TestUsersCreateAndGetOverHTTP(t *testing.T) {
	a := newAPI(t)
	admin := a.token("boss", "AdminWachtwoord1!")
	body := `{"username":"jan","email":"jan@example.com","password":"Geheim12345!","role":"user"}`
	rec := a.call("POST", "/api/v1/users", admin, body)
	if rec.Code != 201 || strings.Contains(rec.Body.String(), "assword") || !strings.Contains(rec.Body.String(), `"id"`) {
		t.Fatalf("create: %d %s", rec.Code, rec.Body.String())
	}
	if rec := a.call("POST", "/api/v1/users", admin, body); rec.Code != 409 {
		t.Errorf("dubbel: %d", rec.Code)
	}
	bad := a.call("POST", "/api/v1/users", admin, `{"username":"","email":"geen-email","role":"baas"}`)
	if bad.Code != 400 {
		t.Errorf("ongeldig: %d %s", bad.Code, bad.Body.String())
	}
	if rec := a.call("GET", "/api/v1/users/99999", admin, ""); rec.Code != 404 {
		t.Errorf("onbekend id: %d", rec.Code)
	}
}

func TestUsersCreateAndGetAreAdminOnly(t *testing.T) {
	a := newAPI(t)
	user := a.token("ann", "OudWachtwoord123")
	body := `{"username":"jan","email":"jan@example.com","password":"Geheim12345!","role":"user"}`
	if rec := a.call("POST", "/api/v1/users", user, body); rec.Code != 403 {
		t.Errorf("POST als user: %d", rec.Code)
	}
	if rec := a.call("GET", "/api/v1/users/1", user, ""); rec.Code != 403 {
		t.Errorf("GET als user: %d", rec.Code)
	}
}
