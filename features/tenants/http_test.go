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

type httpEnv struct {
	t         *testing.T
	h         http.Handler
	tenants   Store
	authStore auth.Store
}

// storeOf geeft de auth-opslag die de test deelt met de mux.
func storeOf(e httpEnv) auth.Store { return e.authStore }

func newHTTPEnv(t *testing.T) httpEnv {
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
	mux := http.NewServeMux()
	auth.RegisterWithStore(mux, deps, authStore)
	RegisterWithStore(mux, deps, ts)
	e := httpEnv{t: t, h: MountAuth(mux, authStore, ts), tenants: ts, authStore: authStore}
	hash := auth.HashPassword(goodPW, []byte("zoutzoutzout1234"))
	for _, u := range []auth.User{
		{Username: "boss", PasswordHash: hash, Role: "admin", CreatedAt: testNow},
		{Username: "ann", PasswordHash: hash, Role: "user", CreatedAt: testNow},
	} {
		u := u
		if err := authStore.CreateUser(context.Background(), &u); err != nil {
			t.Fatal(err)
		}
	}
	return e
}

func (e httpEnv) do(method, path, token, body string) *httptest.ResponseRecorder {
	e.t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	e.h.ServeHTTP(rec, req)
	return rec
}

func (e httpEnv) login(user, pw string) *httptest.ResponseRecorder {
	return e.do("POST", loginPath, "", `{"username":"`+user+`","password":"`+pw+`"}`)
}

func (e httpEnv) token(user string) string {
	e.t.Helper()
	rec := e.login(user, goodPW)
	if rec.Code != 200 {
		e.t.Fatalf("login %s: %d %s", user, rec.Code, rec.Body.String())
	}
	var res auth.LoginResult
	_ = json.Unmarshal(rec.Body.Bytes(), &res)
	return res.Token
}

func TestTenantLifecycleOverHTTP(t *testing.T) {
	e := newHTTPEnv(t)
	admin := e.token("boss")

	rec := e.do("POST", "/api/v1/tenants", admin, `{"name":"Acme","slug":"acme","domain":"acme.example.com"}`)
	if rec.Code != 201 {
		t.Fatalf("create: %d %s", rec.Code, rec.Body.String())
	}
	var v TenantView
	_ = json.Unmarshal(rec.Body.Bytes(), &v)
	if v.ID == 0 || v.Slug != "acme" || v.Status != "active" {
		t.Fatalf("view: %+v", v)
	}

	if rec := e.do("POST", "/api/v1/tenants", admin, `{"name":"Acme","slug":"Acme!"}`); rec.Code != 400 || !strings.Contains(rec.Body.String(), "slug") {
		t.Errorf("slug: %d %s", rec.Code, rec.Body.String())
	}
	if rec := e.do("POST", "/api/v1/tenants", admin, `{"name":"Acme 2","slug":"acme"}`); rec.Code != 409 {
		t.Errorf("dubbel: %d", rec.Code)
	}

	id := "/api/v1/tenants/" + itoa(v.ID)
	if rec := e.do("GET", id, admin, ""); rec.Code != 200 {
		t.Errorf("get: %d", rec.Code)
	}
	if rec := e.do("GET", "/api/v1/tenants/9999", admin, ""); rec.Code != 404 {
		t.Errorf("get onbekend: %d", rec.Code)
	}
	if rec := e.do("PATCH", id, admin, `{"name":"Acme BV"}`); rec.Code != 200 || !strings.Contains(rec.Body.String(), "Acme BV") {
		t.Errorf("patch: %d %s", rec.Code, rec.Body.String())
	}
	if rec := e.do("POST", id+"/block", admin, ""); rec.Code != 200 || !strings.Contains(rec.Body.String(), `"blocked"`) {
		t.Errorf("block: %d %s", rec.Code, rec.Body.String())
	}
	if rec := e.do("POST", id+"/unblock", admin, ""); rec.Code != 200 || !strings.Contains(rec.Body.String(), `"active"`) {
		t.Errorf("unblock: %d %s", rec.Code, rec.Body.String())
	}
}

func TestListOverHTTPHasPagingEnvelopeAndIsAdminOnly(t *testing.T) {
	e := newHTTPEnv(t)
	admin, user := e.token("boss"), e.token("ann")
	e.do("POST", "/api/v1/tenants", admin, `{"name":"Acme","slug":"acme"}`)
	rec := e.do("GET", "/api/v1/tenants?limit=10&offset=0", admin, "")
	if rec.Code != 200 {
		t.Fatalf("list: %d %s", rec.Code, rec.Body.String())
	}
	var page map[string]json.RawMessage
	_ = json.Unmarshal(rec.Body.Bytes(), &page)
	for _, k := range []string{"items", "total", "limit", "offset"} {
		if _, ok := page[k]; !ok {
			t.Errorf("veld %s ontbreekt: %s", k, rec.Body.String())
		}
	}
	if rec := e.do("GET", "/api/v1/tenants", user, ""); rec.Code != 403 {
		t.Errorf("user: %d", rec.Code)
	}
	if rec := e.do("GET", "/api/v1/tenants", "", ""); rec.Code != 401 {
		t.Errorf("zonder token: %d", rec.Code)
	}
}

func TestBlockDefaultOverHTTPIsRefused(t *testing.T) {
	e := newHTTPEnv(t)
	admin := e.token("boss")
	ctx := context.Background()
	e.do("GET", "/api/v1/tenants", admin, "") // maakt 'default' aan
	def, err := e.tenants.GetTenantBySlug(ctx, DefaultSlug)
	if err != nil {
		t.Fatal(err)
	}
	rec := e.do("POST", "/api/v1/tenants/"+itoa(def.ID)+"/block", admin, "")
	if rec.Code != 409 && rec.Code != 400 {
		t.Fatalf("verwacht 409 of 400, kreeg %d", rec.Code)
	}
	if got, _ := e.tenants.GetTenant(ctx, def.ID); got.Status != StatusActive {
		t.Errorf("default moet actief blijven: %s", got.Status)
	}
}

func TestBlockedTenantUserLoginAndSessions(t *testing.T) {
	e := newHTTPEnv(t)
	admin := e.token("boss")
	ctx := context.Background()
	tn := Tenant{Name: "Acme", Slug: "acme", Status: StatusActive, CreatedAt: testNow}
	if err := e.tenants.CreateTenant(ctx, &tn); err != nil {
		t.Fatal(err)
	}
	userID := tenantUser(t, e, admin, tn.ID, "carla")

	tok := e.token("carla") // actieve tenant: 200, geen panic
	if rec := e.do("GET", "/api/v1/auth/me", tok, ""); rec.Code != 200 {
		t.Fatalf("me: %d", rec.Code)
	}
	if rec := e.do("POST", "/api/v1/tenants/"+itoa(tn.ID)+"/block", admin, ""); rec.Code != 200 {
		t.Fatalf("block: %d", rec.Code)
	}
	if rec := e.login("carla", goodPW); rec.Code != 403 {
		t.Errorf("geblokkeerd + juist wachtwoord: %d", rec.Code)
	}
	if rec := e.login("  CARLA ", goodPW); rec.Code != 403 {
		t.Errorf("hoofdletters/spaties: %d", rec.Code)
	}
	if rec := e.login("carla", "fout-wachtwoord"); rec.Code != 401 {
		t.Errorf("fout wachtwoord: %d", rec.Code)
	}
	if rec := e.do("GET", "/api/v1/auth/me", tok, ""); rec.Code != 401 {
		t.Errorf("oude sessie moet ingetrokken zijn: %d", rec.Code)
	}
	if rec := e.do("POST", "/api/v1/tenants/"+itoa(tn.ID)+"/unblock", admin, ""); rec.Code != 200 {
		t.Fatalf("unblock: %d", rec.Code)
	}
	if rec := e.login("carla", goodPW); rec.Code != 200 {
		t.Errorf("na deblokkeren: %d", rec.Code)
	}
	_ = userID
}

func TestAdminOfOtherTenantGets403OverHTTP(t *testing.T) {
	e := newHTTPEnv(t)
	admin := e.token("boss")
	tn := Tenant{Name: "Acme", Slug: "acme", Status: StatusActive, CreatedAt: testNow}
	if err := e.tenants.CreateTenant(context.Background(), &tn); err != nil {
		t.Fatal(err)
	}
	tenantUserWithRole(t, e, admin, tn.ID, "adm2", "admin")
	tok := e.token("adm2")
	if rec := e.do("GET", "/api/v1/tenants", tok, ""); rec.Code != 403 {
		t.Errorf("admin van andere tenant: %d", rec.Code)
	}
}

func itoa(n int64) string {
	b, _ := json.Marshal(n)
	return string(b)
}
