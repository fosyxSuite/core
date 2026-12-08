package auth

import (
	"encoding/json"
	"strings"
	"testing"
)

func createJan(a apiEnv, admin string) int64 {
	a.t.Helper()
	body := `{"username":"jan","email":"jan@example.com","password":"Geheim12345!","role":"user"}`
	rec := a.call("POST", "/api/v1/users", admin, body)
	var v UserView
	if rec.Code != 201 || json.Unmarshal(rec.Body.Bytes(), &v) != nil {
		a.t.Fatalf("create: %d %s", rec.Code, rec.Body.String())
	}
	return v.ID
}

func meID(a apiEnv, token string) int64 {
	a.t.Helper()
	var me CurrentUser
	rec := a.call("GET", "/api/v1/auth/me", token, "")
	_ = json.Unmarshal(rec.Body.Bytes(), &me)
	return me.ID
}

func idPath(id int64) string {
	b, _ := json.Marshal(id)
	return "/api/v1/users/" + string(b)
}

func TestBlockUserOverHTTPRevokesOldToken(t *testing.T) {
	a := newAPI(t)
	admin := a.token("boss", "AdminWachtwoord1!")
	id := createJan(a, admin)
	jan := a.token("jan", "Geheim12345!")
	if rec := a.call("GET", "/api/v1/auth/me", jan, ""); rec.Code != 200 {
		t.Fatalf("me voor blokkeren: %d", rec.Code)
	}
	rec := a.call("PATCH", idPath(id), admin, `{"active":false}`)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"blocked":true`) {
		t.Fatalf("patch: %d %s", rec.Code, rec.Body.String())
	}
	if rec := a.call("GET", "/api/v1/auth/me", jan, ""); rec.Code != 401 {
		t.Errorf("oud token: %d", rec.Code)
	}
	login := a.call("POST", "/api/v1/auth/login", "", `{"username":"jan","password":"Geheim12345!"}`)
	if login.Code != 401 && login.Code != 403 {
		t.Errorf("login geblokkeerd: %d", login.Code)
	}
}

func TestPatchUserInvalidIs400WithFields(t *testing.T) {
	a := newAPI(t)
	admin := a.token("boss", "AdminWachtwoord1!")
	id := createJan(a, admin)
	rec := a.call("PATCH", idPath(id), admin, `{"email":"geen-email","role":"baas"}`)
	if rec.Code != 400 || !strings.Contains(rec.Body.String(), "email") || !strings.Contains(rec.Body.String(), "role") {
		t.Errorf("kreeg %d %s", rec.Code, rec.Body.String())
	}
}

func TestPatchDuplicateEmailIs409(t *testing.T) {
	a := newAPI(t)
	admin := a.token("boss", "AdminWachtwoord1!")
	id := createJan(a, admin)
	a.call("POST", "/api/v1/users", admin, `{"username":"piet","email":"piet@example.com","password":"Geheim12345!","role":"user"}`)
	if rec := a.call("PATCH", idPath(id), admin, `{"email":"piet@example.com"}`); rec.Code != 409 {
		t.Errorf("kreeg %d %s", rec.Code, rec.Body.String())
	}
}

func TestLastAdminOverHTTPIs409(t *testing.T) {
	a := newAPI(t)
	admin := a.token("boss", "AdminWachtwoord1!")
	id := meID(a, admin)
	for _, body := range []string{`{"active":false}`, `{"role":"user"}`} {
		if rec := a.call("PATCH", idPath(id), admin, body); rec.Code != 409 {
			t.Errorf("patch %s: %d", body, rec.Code)
		}
	}
	if rec := a.call("DELETE", idPath(id), admin, ""); rec.Code != 409 {
		t.Errorf("delete: %d", rec.Code)
	}
}

func TestDeleteUserOverHTTP(t *testing.T) {
	a := newAPI(t)
	admin := a.token("boss", "AdminWachtwoord1!")
	id := createJan(a, admin)
	if rec := a.call("DELETE", idPath(id), admin, ""); rec.Code != 204 {
		t.Fatalf("delete: %d %s", rec.Code, rec.Body.String())
	}
	if rec := a.call("GET", idPath(id), admin, ""); rec.Code != 404 {
		t.Errorf("get na delete: %d", rec.Code)
	}
}

func TestPatchDeleteUnknownIdIs404(t *testing.T) {
	a := newAPI(t)
	admin := a.token("boss", "AdminWachtwoord1!")
	if rec := a.call("PATCH", "/api/v1/users/99999", admin, `{"active":false}`); rec.Code != 404 {
		t.Errorf("patch: %d", rec.Code)
	}
	if rec := a.call("DELETE", "/api/v1/users/99999", admin, ""); rec.Code != 404 {
		t.Errorf("delete: %d", rec.Code)
	}
}

func TestPatchDeleteAreAdminOnly(t *testing.T) {
	a := newAPI(t)
	user := a.token("ann", "OudWachtwoord123")
	if rec := a.call("PATCH", "/api/v1/users/1", user, `{"active":false}`); rec.Code != 403 {
		t.Errorf("patch: %d", rec.Code)
	}
	if rec := a.call("DELETE", "/api/v1/users/1", user, ""); rec.Code != 403 {
		t.Errorf("delete: %d", rec.Code)
	}
	if rec := a.call("PATCH", "/api/v1/users/1", "", `{"active":false}`); rec.Code != 401 {
		t.Errorf("zonder token: %d", rec.Code)
	}
}
