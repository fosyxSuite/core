package auth

import (
	"context"
	"testing"
	"time"
)

func TestCleanEnvValue(t *testing.T) {
	cases := []struct{ in, want string }{
		{"", ""},
		{"admin", "admin"},
		{"  admin\n", "admin"},
		{`"a:b:admin,c:d:user"`, "a:b:admin,c:d:user"},
		{`'a:b:admin'`, "a:b:admin"},
		{`"`, `"`},
		{`"niet dicht`, `"niet dicht`},
	}
	for _, c := range cases {
		if got := cleanEnvValue(c.in); got != c.want {
			t.Errorf("cleanEnvValue(%q) = %q, wil %q", c.in, got, c.want)
		}
	}
}

func TestCleanPasswordOnlyStripsLineEnds(t *testing.T) {
	if got := cleanPassword(" geheim \r\n"); got != " geheim " {
		t.Errorf("got %q", got)
	}
}

func TestSeedConfigFromEnvCleansValues(t *testing.T) {
	t.Setenv("BOOTSTRAP_ADMIN_USER", " \"root\" ")
	t.Setenv("BOOTSTRAP_ADMIN_PASSWORD", "Wachtwoord123\n")
	t.Setenv("TEST_ACCOUNTS", `"boss:pw1:admin,ann:pw2:user"`)
	cfg := seedConfigFromEnv()
	if cfg.BootstrapUser != "root" || cfg.BootstrapPassword != "Wachtwoord123" {
		t.Fatalf("bootstrap: %+v", cfg)
	}
	if n := len(ParseTestAccounts(cfg.TestAccounts)); n != 2 {
		t.Fatalf("test accounts: %d", n)
	}
}

func TestQuotedEnvAccountsCanLogin(t *testing.T) {
	t.Setenv("BOOTSTRAP_ADMIN_USER", " root ")
	t.Setenv("BOOTSTRAP_ADMIN_PASSWORD", "Wachtwoord123\r\n")
	t.Setenv("TEST_ACCOUNTS", `"ann:pw2:user"`)
	env := NewTestEnv(time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC))
	if err := SeedUsers(context.Background(), env, seedConfigFromEnv()); err != nil {
		t.Fatal(err)
	}
	for _, c := range [][2]string{{"root", "Wachtwoord123"}, {"ann", "pw2"}} {
		u, err := env.Store.GetUserByUsername(context.Background(), c[0])
		if err != nil || !VerifyPassword(c[1], u.PasswordHash) {
			t.Errorf("%s kan niet inloggen: %v", c[0], err)
		}
	}
}
