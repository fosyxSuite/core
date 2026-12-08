package auth

import (
	"bytes"
	"context"
	"log"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	"fosyx-platform/platform"
)

func captureLog(t *testing.T) *bytes.Buffer {
	t.Helper()
	var buf bytes.Buffer
	log.SetOutput(&buf)
	t.Cleanup(func() { log.SetOutput(os.Stderr) })
	return &buf
}

func TestSeedOnStartCreatesHashedBootstrapAdminInMemory(t *testing.T) {
	t.Setenv("BOOTSTRAP_ADMIN_USER", "root")
	t.Setenv("BOOTSTRAP_ADMIN_PASSWORD", "geheim-1")
	t.Setenv("TEST_ACCOUNTS", "")
	buf := captureLog(t)
	store := NewMemStore()
	deps := platform.Deps{Now: func() time.Time { return testNow }}
	if err := SeedOnStart(context.Background(), deps, store); err != nil {
		t.Fatal(err)
	}
	u, err := store.GetUserByUsername(context.Background(), "root")
	if err != nil {
		t.Fatal(err)
	}
	if u.Role != RoleAdmin || u.TenantID != 0 || u.PasswordHash == "geheim-1" || !VerifyPassword("geheim-1", u.PasswordHash) {
		t.Fatalf("beginadmin onjuist: %+v", u)
	}
	out := buf.String()
	if !strings.Contains(out, "startgebruikers gereed (1 gebruikers)") || strings.Contains(out, "geheim-1") {
		t.Fatalf("log: %q", out)
	}
}

func TestSeedOnStartWithoutBootstrapWarnsAndCreatesNoAdmin(t *testing.T) {
	t.Setenv("BOOTSTRAP_ADMIN_USER", "root")
	t.Setenv("BOOTSTRAP_ADMIN_PASSWORD", "")
	t.Setenv("TEST_ACCOUNTS", "")
	buf := captureLog(t)
	store := NewMemStore()
	deps := platform.Deps{Now: func() time.Time { return testNow }}
	if err := SeedOnStart(context.Background(), deps, store); err != nil {
		t.Fatal(err)
	}
	if n, _ := store.CountUser(context.Background()); n != 0 {
		t.Fatalf("geen gebruikers verwacht, kreeg %d", n)
	}
	if !strings.Contains(buf.String(), "waarschuwing") {
		t.Fatalf("waarschuwing ontbreekt: %q", buf.String())
	}
}

func TestSeedUsersAtStartIsIdempotentAndKeepsPassword(t *testing.T) {
	env := NewTestEnv(time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC))
	ctx := context.Background()
	cfg := SeedConfig{BootstrapUser: "root", BootstrapPassword: "geheim-1", TestAccounts: "test-user:pw-user:user"}
	if err := SeedUsers(ctx, env, cfg); err != nil {
		t.Fatal(err)
	}
	// herstart met ander wachtwoord: niets verandert
	cfg.BootstrapPassword = "ander-2"
	if err := SeedUsers(ctx, env, cfg); err != nil {
		t.Fatal(err)
	}
	n, _ := env.Store.CountUser(ctx)
	if n != 2 {
		t.Fatalf("verwacht 2 gebruikers, kreeg %d", n)
	}
	u, err := env.Store.GetUserByUsername(ctx, "root")
	if err != nil {
		t.Fatal(err)
	}
	if u.Role != RoleAdmin || u.TenantID != 0 {
		t.Fatalf("beginadmin: rol %q tenant %d", u.Role, u.TenantID)
	}
	if u.PasswordHash == "geheim-1" || !VerifyPassword("geheim-1", u.PasswordHash) {
		t.Fatal("wachtwoord moet gehasht zijn en ongewijzigd blijven")
	}
}

func TestBootstrapAdminCanLoginOverSharedStoreBeforeFirstRequest(t *testing.T) {
	t.Setenv("BOOTSTRAP_ADMIN_USER", "root")
	t.Setenv("BOOTSTRAP_ADMIN_PASSWORD", "geheim-1")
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
	api := apiEnv{t: t, mux: mux}
	tok := api.token("root", "geheim-1")
	rec := api.call("GET", "/api/v1/auth/me", tok, "")
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"role":"admin"`) || !strings.Contains(rec.Body.String(), `"tenant_id":0`) {
		t.Fatalf("me: %d %s", rec.Code, rec.Body.String())
	}
	if rec := api.call("POST", "/api/v1/auth/logout", tok, ""); rec.Code != 204 {
		t.Fatalf("logout: %d", rec.Code)
	}
	if rec := api.call("GET", "/api/v1/auth/me", tok, ""); rec.Code != 401 {
		t.Fatalf("na logout: %d", rec.Code)
	}
}
