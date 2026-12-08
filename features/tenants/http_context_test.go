package tenants

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"fosyx-platform/features/auth"
	"fosyx-platform/platform"
)

type ctxEnv struct {
	t               *testing.T
	h               http.Handler
	def, acme, gone Tenant
	ids             map[string]int64
}

func newCtxEnv(t *testing.T) ctxEnv {
	t.Helper()
	for _, k := range []string{"BOOTSTRAP_ADMIN_USER", "BOOTSTRAP_ADMIN_PASSWORD", "TEST_ACCOUNTS", "AUTH_TOKEN_TTL_SECONDS", "TEST_MODE", "APP_ENV"} {
		t.Setenv(k, "")
	}
	old := auth.PasswordIterations
	auth.PasswordIterations = 1000
	t.Cleanup(func() { auth.PasswordIterations = old })
	now := func() time.Time { return testNow }
	kv := platform.NewMemoryKV(now)
	deps := platform.Deps{Now: now, KV: kv, Auth: &platform.Auth{Secret: []byte("geheim"), Now: now, KV: kv}}
	authStore, ts := auth.NewMemStore(), NewMemStore()
	ctx := context.Background()
	def, err := EnsureDefault(ctx, ts, testNow)
	if err != nil {
		t.Fatal(err)
	}
	acme := Tenant{Name: "Acme", Slug: "acme", Domain: "acme.example.com", Status: StatusActive, CreatedAt: testNow}
	gone := Tenant{Name: "Gone", Slug: "gone", Domain: "gone.example.com", Status: StatusBlocked, CreatedAt: testNow}
	for _, x := range []*Tenant{&acme, &gone} {
		if err := ts.CreateTenant(ctx, x); err != nil {
			t.Fatal(err)
		}
	}
	mux := http.NewServeMux()
	auth.RegisterWithStore(mux, deps, authStore)
	RegisterWithStore(mux, deps, ts)
	e := ctxEnv{t: t, h: MountContext(MountAuth(mux, authStore, ts), deps, ts), def: def, acme: acme, gone: gone, ids: map[string]int64{}}
	hash := auth.HashPassword(goodPW, []byte("zoutzoutzout1234"))
	for _, u := range []auth.User{
		{Username: "boss", TenantID: def.ID, Role: "admin"},
		{Username: "acmeboss", TenantID: acme.ID, Role: "admin"},
		{Username: "acmeann", TenantID: acme.ID, Role: "user"},
		{Username: "gonebob", TenantID: gone.ID, Role: "user"},
	} {
		u.PasswordHash, u.CreatedAt, u.Email = hash, testNow, u.Username+"@example.com"
		if err := authStore.CreateUser(ctx, &u); err != nil {
			t.Fatal(err)
		}
		e.ids[u.Username] = u.ID
	}
	return e
}

func (e ctxEnv) do(method, path, host, token string, hdr map[string]string, body string) *httptest.ResponseRecorder {
	e.t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if host != "" {
		req.Host = host
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	for k, v := range hdr {
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	e.h.ServeHTTP(rec, req)
	return rec
}

func (e ctxEnv) login(host, user string) *httptest.ResponseRecorder {
	return e.do("POST", loginPath, host, "", nil, `{"username":"`+user+`","password":"`+goodPW+`"}`)
}

func (e ctxEnv) token(host, user string) string {
	e.t.Helper()
	rec := e.login(host, user)
	if rec.Code != 200 {
		e.t.Fatalf("login %s: %d %s", user, rec.Code, rec.Body.String())
	}
	var res auth.LoginResult
	_ = json.Unmarshal(rec.Body.Bytes(), &res)
	return res.Token
}

func (e ctxEnv) usernames(rec *httptest.ResponseRecorder) []string {
	e.t.Helper()
	var page auth.UserPage
	if rec.Code != 200 || json.Unmarshal(rec.Body.Bytes(), &page) != nil {
		e.t.Fatalf("lijst: %d %s", rec.Code, rec.Body.String())
	}
	var names []string
	for _, v := range page.Items {
		names = append(names, v.Username)
	}
	return names
}

func TestAcmeAdminSeesOnlyAcmeUsers(t *testing.T) {
	e := newCtxEnv(t)
	tok := e.token("", "acmeboss")
	names := e.usernames(e.do("GET", "/api/v1/users", "", tok, nil, ""))
	if len(names) != 2 || names[0] != "acmeboss" || names[1] != "acmeann" {
		t.Errorf("acme ziet: %v", names)
	}
}

func TestAcmeAdminGetsDefaultUserAs404(t *testing.T) {
	e := newCtxEnv(t)
	tok := e.token("", "acmeboss")
	rec := e.do("GET", "/api/v1/users/"+itoa(e.ids["boss"]), "", tok, nil, "")
	if rec.Code != 404 {
		t.Errorf("andere tenant: %d %s", rec.Code, rec.Body.String())
	}
	if rec := e.do("GET", "/api/v1/users/"+itoa(e.ids["acmeann"]), "", tok, nil, ""); rec.Code != 200 {
		t.Errorf("eigen tenant: %d", rec.Code)
	}
}

// De isolatietest over HTTP: A ziet B niet en B ziet A niet.
func TestTenantIsolationOverHTTP(t *testing.T) {
	e := newCtxEnv(t)
	boss, acme := e.token("", "boss"), e.token("", "acmeboss")
	if names := e.usernames(e.do("GET", "/api/v1/users", "", boss, nil, "")); len(names) != 1 || names[0] != "boss" {
		t.Errorf("default ziet: %v", names)
	}
	id := itoa(e.ids["acmeann"])
	for _, m := range []string{"GET", "PATCH", "DELETE"} {
		if rec := e.do(m, "/api/v1/users/"+id, "", boss, nil, `{"active":false}`); rec.Code != 404 {
			t.Errorf("default %s acme-gebruiker: %d", m, rec.Code)
		}
	}
	if rec := e.do("GET", "/api/v1/users/"+itoa(e.ids["boss"]), "", acme, nil, ""); rec.Code != 404 {
		t.Errorf("acme ziet default: %d", rec.Code)
	}
}

func TestLoginViaTenantHostGivesTenantToken(t *testing.T) {
	e := newCtxEnv(t)
	rec := e.login("acme.example.com:8080", "acmeboss")
	var res auth.LoginResult
	if rec.Code != 200 || json.Unmarshal(rec.Body.Bytes(), &res) != nil || res.TenantID != e.acme.ID || res.Token == "" {
		t.Fatalf("login: %d %s", rec.Code, rec.Body.String())
	}
	me := e.do("GET", "/api/v1/auth/me", "", res.Token, nil, "")
	if !strings.Contains(me.Body.String(), `"tenant_id":`+itoa(e.acme.ID)) {
		t.Errorf("me: %s", me.Body.String())
	}
	if rec := e.login("acme.example.com", "boss"); rec.Code != 401 {
		t.Errorf("default-gebruiker via acme-host: %d", rec.Code)
	}
}

func TestLoginViaBlockedTenantHostIs403(t *testing.T) {
	e := newCtxEnv(t)
	if rec := e.login("gone.example.com", "gonebob"); rec.Code != 403 {
		t.Errorf("geblokkeerde host: %d %s", rec.Code, rec.Body.String())
	}
}

func TestXTenantHeaderOnlyForPlatformAdmin(t *testing.T) {
	e := newCtxEnv(t)
	boss, acme := e.token("", "boss"), e.token("", "acmeboss")
	hdr := func(slug string) map[string]string { return map[string]string{"X-Tenant": slug} }
	if names := e.usernames(e.do("GET", "/api/v1/users", "", boss, hdr("acme"), "")); len(names) != 2 {
		t.Errorf("platformadmin met header: %v", names)
	}
	if names := e.usernames(e.do("GET", "/api/v1/users", "", acme, hdr("default"), "")); len(names) != 2 || names[0] != "acmeboss" {
		t.Errorf("acme-admin negeert header: %v", names)
	}
	if rec := e.do("GET", "/api/v1/users", "", boss, hdr("nope"), ""); rec.Code != 404 {
		t.Errorf("onbekende slug: %d", rec.Code)
	}
	if rec := e.do("GET", "/api/v1/users", "", boss, hdr("gone"), ""); rec.Code != 403 {
		t.Errorf("geblokkeerde slug: %d", rec.Code)
	}
}

func TestPathsOutsideAPIIgnoreTenantContext(t *testing.T) {
	e := newCtxEnv(t)
	if rec := e.do("GET", "/nergens", "gone.example.com", "", nil, ""); rec.Code == 403 {
		t.Errorf("buiten /api/ mag geen tenantcontrole gelden: %d", rec.Code)
	}
}
