package auth

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"fosyx-platform/platform"
)

type apiEnv struct {
	t   *testing.T
	mux *http.ServeMux
}

func newAPI(t *testing.T) apiEnv {
	t.Helper()
	t.Setenv("BOOTSTRAP_ADMIN_USER", "")
	t.Setenv("BOOTSTRAP_ADMIN_PASSWORD", "")
	t.Setenv("AUTH_TOKEN_TTL_SECONDS", "")
	t.Setenv("TEST_ACCOUNTS", "boss:AdminWachtwoord1!:admin,ann:OudWachtwoord123:user")
	now := func() time.Time { return testNow }
	kv := platform.NewMemoryKV(now)
	deps := platform.Deps{
		Now:  now,
		KV:   kv,
		Auth: &platform.Auth{Secret: []byte("geheim"), Now: now, KV: kv},
	}
	mux := http.NewServeMux()
	Register(mux, deps)
	return apiEnv{t: t, mux: mux}
}

func (a apiEnv) call(method, path, token, body string) *httptest.ResponseRecorder {
	a.t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	a.mux.ServeHTTP(rec, req)
	return rec
}

func (a apiEnv) token(user, pw string) string {
	a.t.Helper()
	rec := a.call("POST", "/api/v1/auth/login", "", `{"username":"`+user+`","password":"`+pw+`"}`)
	if rec.Code != 200 {
		a.t.Fatalf("login %s: %d %s", user, rec.Code, rec.Body.String())
	}
	var res LoginResult
	_ = json.Unmarshal(rec.Body.Bytes(), &res)
	return res.Token
}

func TestUsersListIsAdminOnly(t *testing.T) {
	a := newAPI(t)
	if rec := a.call("GET", "/api/v1/users", a.token("ann", "OudWachtwoord123"), ""); rec.Code != 403 || !strings.Contains(rec.Body.String(), `"error"`) {
		t.Errorf("user: %d %s", rec.Code, rec.Body.String())
	}
	if rec := a.call("GET", "/api/v1/users", a.token("boss", "AdminWachtwoord1!"), ""); rec.Code != 200 {
		t.Errorf("admin: %d %s", rec.Code, rec.Body.String())
	}
}

func TestMissingOrInvalidTokenIs401(t *testing.T) {
	a := newAPI(t)
	for _, tok := range []string{"", "verzonnen-token"} {
		if rec := a.call("GET", "/api/v1/users", tok, ""); rec.Code != 401 {
			t.Errorf("token %q: %d", tok, rec.Code)
		}
	}
}

func TestUserMayReadOwnData(t *testing.T) {
	a := newAPI(t)
	tok := a.token("ann", "OudWachtwoord123")
	if rec := a.call("GET", "/api/v1/auth/me", tok, ""); rec.Code != 200 {
		t.Errorf("me: %d", rec.Code)
	}
}

func TestPasswordChangeOverHTTP(t *testing.T) {
	a := newAPI(t)
	tok := a.token("ann", "OudWachtwoord123")
	short := a.call("POST", "/api/v1/auth/password", tok, `{"current_password":"OudWachtwoord123","new_password":"kort"}`)
	if short.Code != 400 || !strings.Contains(short.Body.String(), "new_password") {
		t.Errorf("te kort: %d %s", short.Code, short.Body.String())
	}
	ok := a.call("POST", "/api/v1/auth/password", tok, `{"current_password":"OudWachtwoord123","new_password":"NieuwWachtwoord123!"}`)
	if ok.Code != 204 {
		t.Fatalf("wijzigen: %d %s", ok.Code, ok.Body.String())
	}
	if rec := a.call("POST", "/api/v1/auth/login", "", `{"username":"ann","password":"OudWachtwoord123"}`); rec.Code != 401 {
		t.Errorf("oud wachtwoord: %d", rec.Code)
	}
	if rec := a.call("POST", "/api/v1/auth/login", "", `{"username":"ann","password":"NieuwWachtwoord123!"}`); rec.Code != 200 {
		t.Errorf("nieuw wachtwoord: %d", rec.Code)
	}
}

func TestPasswordChangeRequiresLogin(t *testing.T) {
	a := newAPI(t)
	if rec := a.call("POST", "/api/v1/auth/password", "nep", `{}`); rec.Code != 401 {
		t.Errorf("kreeg %d", rec.Code)
	}
}
