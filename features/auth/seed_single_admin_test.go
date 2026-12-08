package auth

import (
	"context"
	"testing"
	"time"
)

// Met een admin in TEST_ACCOUNTS is dat account de enige admin; een herstart met een nieuw wachtwoord
// werkt het wachtwoord bij (nieuw geldt, oud niet).
func TestTestAccountAdminIsOnlyAdminAndPasswordFollowsEnv(t *testing.T) {
	env := NewTestEnv(time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC))
	ctx := context.Background()
	cfg := SeedConfig{BootstrapUser: "admin", BootstrapPassword: "x-1",
		TestAccounts: "test-admin:eerste-1:admin,test-user:user-1:user"}
	if err := SeedUsers(ctx, env, cfg); err != nil {
		t.Fatal(err)
	}
	cfg.TestAccounts = "test-admin:tweede-2:admin,test-user:user-1:user"
	if err := SeedUsers(ctx, env, cfg); err != nil {
		t.Fatal(err)
	}
	admins, _ := env.Store.ListUsersByRole(ctx, RoleAdmin)
	if len(admins) != 1 || admins[0].Username != "test-admin" {
		t.Fatalf("verwacht alleen test-admin als admin, kreeg %+v", admins)
	}
	if !VerifyPassword("tweede-2", admins[0].PasswordHash) || VerifyPassword("eerste-1", admins[0].PasswordHash) {
		t.Fatal("alleen het nieuwe wachtwoord moet werken")
	}
	if n, _ := env.Store.CountUser(ctx); n != 2 {
		t.Fatalf("verwacht 2 gebruikers, kreeg %d", n)
	}
}
