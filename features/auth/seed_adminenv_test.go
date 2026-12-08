package auth

import (
	"context"
	"regexp"
	"testing"
)

func TestAdminEnvCreatesLoginableAdminEvenWithTestAccounts(t *testing.T) {
	env := newEnv(t)
	t.Setenv("ADMIN_USERNAME", "Beheer")
	t.Setenv("ADMIN_PASSWORD", "Geheim-Wachtwoord-1")
	t.Setenv("TEST_ACCOUNTS", "test-admin:x-Pass-12345:admin,test-user:y-Pass-12345:user")
	if err := SeedUsers(context.Background(), env, seedConfigFromEnv()); err != nil {
		t.Fatal(err)
	}
	res, err := login(t, env, "beheer", "Geheim-Wachtwoord-1")
	if err != nil {
		t.Fatal(err)
	}
	if !regexp.MustCompile(`^[0-9a-f]{64}$`).MatchString(res.Token) || res.Role != RoleAdmin {
		t.Errorf("antwoord: %+v", res)
	}
}

func TestNoAdminPasswordInEnvCreatesNoAdmin(t *testing.T) {
	env := newEnv(t)
	t.Setenv("ADMIN_USERNAME", "beheer")
	t.Setenv("ADMIN_PASSWORD", "")
	if err := SeedUsers(context.Background(), env, seedConfigFromEnv()); err != nil {
		t.Fatal(err)
	}
	if n, _ := env.Store.CountUser(context.Background()); n != 0 {
		t.Errorf("verwacht geen gebruikers, kreeg %d", n)
	}
}
