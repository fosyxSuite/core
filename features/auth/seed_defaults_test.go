package auth

import (
	"context"
	"net/http"
	"testing"
	"time"

	"fosyx-platform/platform"
)

func TestDefaultAccountsOnlyInTestModeWithoutPassword(t *testing.T) {
	t.Setenv("TEST_MODE", "")
	t.Setenv("APP_ENV", "")
	if got := withDefaultAccounts(SeedConfig{}); got != (SeedConfig{}) {
		t.Fatalf("buiten testmodus geen standaardwachtwoord: %+v", got)
	}
	t.Setenv("TEST_MODE", "1")
	got := withDefaultAccounts(SeedConfig{})
	accs := ParseTestAccounts(got.TestAccounts)
	if len(accs) != 2 || accs[0].Username != "test-admin" || accs[0].Role != RoleAdmin || accs[1].Username != "test-user" {
		t.Fatalf("defaults ontbreken: %+v", got)
	}
	for _, c := range []SeedConfig{{TestAccounts: "a:b:user"}} {
		if withDefaultAccounts(c) != c {
			t.Errorf("config %+v mag niet wijzigen", c)
		}
	}
	only := withDefaultAccounts(SeedConfig{BootstrapUser: "root", BootstrapPassword: "x"})
	if a := ParseTestAccounts(only.TestAccounts); len(a) != 1 || a[0].Role != "user" {
		t.Errorf("met bootstrapwachtwoord alleen een user erbij: %+v", only)
	}
}

func TestDefaultAdminCanManageUsersOverHTTP(t *testing.T) {
	t.Setenv("TEST_MODE", "1")
	t.Setenv("BOOTSTRAP_ADMIN_USER", "")
	t.Setenv("BOOTSTRAP_ADMIN_PASSWORD", "")
	t.Setenv("TEST_ACCOUNTS", "")
	t.Setenv("AUTH_TOKEN_TTL_SECONDS", "")
	captureLog(t)
	now := func() time.Time { return testNow }
	kv := platform.NewMemoryKV(now)
	deps := platform.Deps{Now: now, KV: kv, Auth: &platform.Auth{Secret: []byte("s"), Now: now, KV: kv}}
	store := NewStore(deps)
	if err := SeedOnStart(context.Background(), deps, store); err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	RegisterWithStore(mux, deps, store)
	a := apiEnv{t: t, mux: mux}
	admin := a.token(DefaultAdminUser, DefaultAdminPassword)
	user := a.token(DefaultUserName, DefaultUserPassword)
	uid := meID(a, user)
	aid := meID(a, admin)
	if n, _ := store.ListUsersByRole(context.Background(), RoleAdmin); len(n) != 1 {
		t.Fatalf("verwacht precies één admin, kreeg %d", len(n))
	}
	if rec := a.call("PATCH", idPath(uid), user, `{"active":false}`); rec.Code != 403 {
		t.Errorf("user patch: %d", rec.Code)
	}
	if rec := a.call("DELETE", idPath(uid), "", ""); rec.Code != 401 {
		t.Errorf("zonder token: %d", rec.Code)
	}
	if rec := a.call("PATCH", idPath(uid), admin, `{}`); rec.Code != 400 {
		t.Errorf("lege body: %d", rec.Code)
	}
	if rec := a.call("PATCH", idPath(uid), admin, `{"email":"geen-email","role":"superuser"}`); rec.Code != 400 {
		t.Errorf("ongeldig: %d", rec.Code)
	}
	if rec := a.call("PATCH", "/api/v1/users/999999", admin, `{"active":false}`); rec.Code != 404 {
		t.Errorf("onbekend id: %d", rec.Code)
	}
	if rec := a.call("PATCH", idPath(uid), admin, `{"active":false}`); rec.Code != 200 {
		t.Fatalf("blokkeren: %d %s", rec.Code, rec.Body.String())
	}
	if rec := a.call("GET", "/api/v1/auth/me", user, ""); rec.Code != 401 {
		t.Errorf("oud token: %d", rec.Code)
	}
	if rec := a.call("PATCH", idPath(aid), admin, `{"role":"user"}`); rec.Code != 409 {
		t.Errorf("laatste admin degraderen: %d", rec.Code)
	}
	if rec := a.call("DELETE", idPath(aid), admin, ""); rec.Code != 409 {
		t.Errorf("laatste admin verwijderen: %d", rec.Code)
	}
	if rec := a.call("DELETE", idPath(uid), admin, ""); rec.Code != 204 {
		t.Errorf("delete: %d", rec.Code)
	}
	if rec := a.call("GET", idPath(uid), admin, ""); rec.Code != 404 {
		t.Errorf("get na delete: %d", rec.Code)
	}
}

func TestOutsideTestModeNoDefaultAccountsAreCreated(t *testing.T) {
	t.Setenv("TEST_MODE", "")
	t.Setenv("APP_ENV", "")
	t.Setenv("BOOTSTRAP_ADMIN_USER", "")
	t.Setenv("BOOTSTRAP_ADMIN_PASSWORD", "")
	t.Setenv("TEST_ACCOUNTS", "")
	captureLog(t)
	now := func() time.Time { return testNow }
	deps := platform.Deps{Now: now, KV: platform.NewMemoryKV(now)}
	store := NewStore(deps)
	if err := SeedOnStart(context.Background(), deps, store); err != nil {
		t.Fatal(err)
	}
	if n, _ := store.CountUser(context.Background()); n != 0 {
		t.Fatalf("verwacht geen gebruikers, kreeg %d", n)
	}
}
