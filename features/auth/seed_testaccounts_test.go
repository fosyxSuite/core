package auth

import (
	"context"
	"testing"
	"time"
)

func TestTestAccountsAreRepairedAtStart(t *testing.T) {
	env := NewTestEnv(time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC))
	ctx := context.Background()
	old, _ := newPasswordHash("onbekend")
	u := User{Username: "test-user", PasswordHash: old, Role: RoleAdmin, Blocked: true}
	if err := env.Store.CreateUser(ctx, &u); err != nil {
		t.Fatal(err)
	}
	cfg := SeedConfig{TestAccounts: "test-user:pw-user:user"}
	for i := 0; i < 2; i++ { // tweemaal: idempotent
		if err := SeedUsers(ctx, env, cfg); err != nil {
			t.Fatal(err)
		}
	}
	got, _ := env.Store.GetUserByUsername(ctx, "test-user")
	if !VerifyPassword("pw-user", got.PasswordHash) || got.Role != RoleUser || got.Blocked {
		t.Fatalf("testaccount niet hersteld: %+v", got)
	}
	if n, _ := env.Store.CountUser(ctx); n != 1 {
		t.Fatalf("verwacht 1 gebruiker, kreeg %d", n)
	}
}
