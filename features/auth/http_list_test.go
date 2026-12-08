package auth

import (
	"encoding/json"
	"strings"
	"testing"
)

func getPage(t *testing.T, a apiEnv, path, tok string) (int, UserPage, string) {
	t.Helper()
	rec := a.call("GET", path, tok, "")
	var p UserPage
	_ = json.Unmarshal(rec.Body.Bytes(), &p)
	return rec.Code, p, rec.Body.String()
}

func TestUsersListLimitOneKeepsTotal(t *testing.T) {
	a := newAPI(t)
	code, p, raw := getPage(t, a, "/api/v1/users?limit=1&offset=0", a.token("boss", "AdminWachtwoord1!"))
	if code != 200 || len(p.Items) != 1 || p.Total < 2 {
		t.Fatalf("kreeg %d %s", code, raw)
	}
}

func TestUsersListDefaultsAreFiftyAndZero(t *testing.T) {
	a := newAPI(t)
	code, p, raw := getPage(t, a, "/api/v1/users", a.token("boss", "AdminWachtwoord1!"))
	if code != 200 || p.Limit != 50 || p.Offset != 0 {
		t.Fatalf("kreeg %d %s", code, raw)
	}
	for _, k := range []string{`"items"`, `"total"`, `"limit"`, `"offset"`} {
		if !strings.Contains(raw, k) {
			t.Errorf("%s ontbreekt in %s", k, raw)
		}
	}
}

func TestUsersListLimitTooLargeIs400WithFieldError(t *testing.T) {
	a := newAPI(t)
	tok := a.token("boss", "AdminWachtwoord1!")
	code, _, raw := getPage(t, a, "/api/v1/users?limit=500", tok)
	if code != 400 || !strings.Contains(raw, "limit") {
		t.Errorf("limit=500: %d %s", code, raw)
	}
	if code, _, _ := getPage(t, a, "/api/v1/users?offset=-1", tok); code != 400 {
		t.Errorf("offset=-1: %d", code)
	}
	if code, _, _ := getPage(t, a, "/api/v1/users?limit=abc", tok); code != 400 {
		t.Errorf("limit=abc: %d", code)
	}
}

func TestUsersListRoleFilterOnlyReturnsThatRole(t *testing.T) {
	a := newAPI(t)
	code, p, raw := getPage(t, a, "/api/v1/users?role=admin", a.token("boss", "AdminWachtwoord1!"))
	if code != 200 || len(p.Items) == 0 || p.Total != len(p.Items) {
		t.Fatalf("kreeg %d %s", code, raw)
	}
	for _, it := range p.Items {
		if it.Role != "admin" {
			t.Errorf("verkeerde rol: %+v", it)
		}
	}
	if code, _, _ := getPage(t, a, "/api/v1/users?role=baas", a.token("boss", "AdminWachtwoord1!")); code != 400 {
		t.Errorf("onbekende rol: %d", code)
	}
}

func TestUsersListAsUserIs403(t *testing.T) {
	a := newAPI(t)
	if code, _, raw := getPage(t, a, "/api/v1/users", a.token("ann", "OudWachtwoord123")); code != 403 {
		t.Errorf("kreeg %d %s", code, raw)
	}
}
