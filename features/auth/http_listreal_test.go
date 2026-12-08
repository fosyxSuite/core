package auth

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"fosyx-platform/platform"
)

// realAPI bouwt de routes zoals cmd/server: SeedOnStart + RegisterWithStore op dezelfde opslag.
func realAPI(t *testing.T) *http.ServeMux {
	t.Helper()
	t.Setenv("BOOTSTRAP_ADMIN_USER", "root")
	t.Setenv("BOOTSTRAP_ADMIN_PASSWORD", "BeginWachtwoord1!")
	t.Setenv("TEST_ACCOUNTS", "test-admin:AdminPw-12345:admin,test-user:UserPw-123456:user")
	now := func() time.Time { return testNow }
	kv := platform.NewMemoryKV(now)
	deps := platform.Deps{Now: now, KV: kv, Auth: &platform.Auth{Secret: []byte("geheim"), Now: now, KV: kv}}
	store := NewMemStore()
	if err := SeedOnStart(context.Background(), deps, store); err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	RegisterWithStore(mux, deps, store)
	return mux
}

func realCall(mux *http.ServeMux, method, path, tok, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if tok != "" {
		req.Header.Set("Authorization", "Bearer "+tok)
	}
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	return rec
}

func realLogin(t *testing.T, mux *http.ServeMux, user, pw, role string) string {
	t.Helper()
	rec := realCall(mux, "POST", "/api/v1/auth/login", "", `{"username":"`+user+`","password":"`+pw+`"}`)
	var res LoginResult
	_ = json.Unmarshal(rec.Body.Bytes(), &res)
	if rec.Code != 200 || res.Token == "" || res.Role != role || res.ExpiresIn <= 0 {
		t.Fatalf("login %s: %d %s", user, rec.Code, rec.Body.String())
	}
	return res.Token
}

// Hersteld: met een admin in TEST_ACCOUNTS is die de enige admin (geen beginadmin 'root'), dus 2 gebruikers en 1 admin.
func TestSeededAccountsAllLoginAndListWorks(t *testing.T) {
	mux := realAPI(t)
	realLogin(t, mux, "test-user", "UserPw-123456", "user")
	tok := realLogin(t, mux, "test-admin", "AdminPw-12345", "admin")
	rec := realCall(mux, "GET", "/api/v1/users?limit=1&offset=0", tok, "")
	var p UserPage
	_ = json.Unmarshal(rec.Body.Bytes(), &p)
	if rec.Code != 200 || len(p.Items) != 1 || p.Total != 2 || p.Limit != 1 {
		t.Fatalf("kreeg %d %s", rec.Code, rec.Body.String())
	}
	rec = realCall(mux, "GET", "/api/v1/users?limit=200&offset=99", tok, "")
	_ = json.Unmarshal(rec.Body.Bytes(), &p)
	if rec.Code != 200 || p.Limit != 200 || len(p.Items) != 0 || p.Total != 2 {
		t.Fatalf("voorbij einde: %d %s", rec.Code, rec.Body.String())
	}
}

func TestListQueryErrorsNameTheFieldOverRealRoutes(t *testing.T) {
	mux := realAPI(t)
	tok := realLogin(t, mux, "test-admin", "AdminPw-12345", "admin")
	bad := map[string]string{
		"limit=500": "limit", "limit=0": "limit", "limit=-1": "limit", "limit=abc": "limit",
		"offset=-1": "offset", "offset=abc": "offset", "role=onbekend": "role",
	}
	for q, field := range bad {
		rec := realCall(mux, "GET", "/api/v1/users?"+q, tok, "")
		var body struct {
			Fields map[string]string `json:"fields"`
		}
		_ = json.Unmarshal(rec.Body.Bytes(), &body)
		if rec.Code != 400 || body.Fields[field] == "" {
			t.Errorf("%s: %d %s", q, rec.Code, rec.Body.String())
		}
	}
}

func TestListRealRoutesAuthAndRoleFilter(t *testing.T) {
	mux := realAPI(t)
	if rec := realCall(mux, "GET", "/api/v1/users?limit=abc", "", ""); rec.Code != 401 {
		t.Errorf("zonder token: %d", rec.Code)
	}
	user := realLogin(t, mux, "test-user", "UserPw-123456", "user")
	if rec := realCall(mux, "GET", "/api/v1/users", user, ""); rec.Code != 403 {
		t.Errorf("als user: %d", rec.Code)
	}
	tok := realLogin(t, mux, "test-admin", "AdminPw-12345", "admin")
	rec := realCall(mux, "GET", "/api/v1/users?role=admin", tok, "")
	var p UserPage
	_ = json.Unmarshal(rec.Body.Bytes(), &p)
	if rec.Code != 200 || p.Total != 1 || len(p.Items) != 1 || strings.Contains(rec.Body.String(), "pbkdf2") {
		t.Fatalf("rolfilter: %d %s", rec.Code, rec.Body.String())
	}
}
