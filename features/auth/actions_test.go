package auth

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"fosyx-platform/platform"
)

var testNow = time.Date(2026, 3, 1, 9, 0, 0, 0, time.UTC)

func newEnv(t *testing.T) Env {
	t.Helper()
	t.Setenv("BOOTSTRAP_ADMIN_USER", "")
	t.Setenv("BOOTSTRAP_ADMIN_PASSWORD", "")
	t.Setenv("TEST_ACCOUNTS", "")
	t.Setenv("AUTH_TOKEN_TTL_SECONDS", "")
	env := NewTestEnv(testNow)
	env.Deps.KV = platform.NewMemoryKV(env.Now)
	return env
}

func addUser(t *testing.T, env Env, name, pw, role string) User {
	t.Helper()
	u := User{Username: name, PasswordHash: HashPassword(pw, []byte("salt1234")), Role: role, TenantID: 5, CreatedAt: testNow}
	if err := env.Store.CreateUser(context.Background(), &u); err != nil {
		t.Fatal(err)
	}
	return u
}

func login(t *testing.T, env Env, name, pw string) (LoginResult, error) {
	t.Helper()
	return Login(context.Background(), env, platform.Principal{}, LoginRequest{Body: LoginInput{Username: name, Password: pw}})
}

func principalFor(t *testing.T, env Env, token string) platform.Principal {
	t.Helper()
	p, ok := platform.LoadSession(context.Background(), env.Deps.KV, token)
	if !ok {
		t.Fatal("sessie niet gevonden")
	}
	return p
}

func TestLoginSuccessReturnsTokenTTLAndRole(t *testing.T) {
	env := newEnv(t)
	addUser(t, env, "admin", "juist", RoleAdmin)
	res, err := login(t, env, "admin", "juist")
	if err != nil {
		t.Fatal(err)
	}
	if res.Token == "" || res.ExpiresIn != 3600 || res.Role != "admin" {
		t.Errorf("antwoord: %+v", res)
	}
}

func TestLoginTTLConfigurable(t *testing.T) {
	env := newEnv(t)
	t.Setenv("AUTH_TOKEN_TTL_SECONDS", "120")
	addUser(t, env, "u", "pw", RoleUser)
	res, err := login(t, env, "u", "pw")
	if err != nil || res.ExpiresIn != 120 {
		t.Errorf("kreeg %+v %v", res, err)
	}
}

func TestLoginWrongPasswordOrUnknownUserIsInvalidCredentials(t *testing.T) {
	env := newEnv(t)
	addUser(t, env, "ann", "juist", RoleUser)
	for _, c := range [][2]string{{"ann", "fout"}, {"niemand", "juist"}} {
		_, err := login(t, env, c[0], c[1])
		if !errors.Is(err, ErrInvalidCredentials) {
			t.Errorf("%v: verwacht ErrInvalidCredentials, kreeg %v", c, err)
		}
	}
}

func TestLoginEmptyBodyExplainsEachField(t *testing.T) {
	env := newEnv(t)
	_, err := login(t, env, "", "")
	if !errors.Is(err, ErrValidation) {
		t.Fatalf("verwacht ErrValidation, kreeg %v", err)
	}
	if !strings.Contains(err.Error(), "username") || !strings.Contains(err.Error(), "password") {
		t.Errorf("uitleg per veld ontbreekt: %v", err)
	}
}

func TestMeReturnsIdUsernameRoleTenant(t *testing.T) {
	env := newEnv(t)
	u := addUser(t, env, "admin", "juist", RoleAdmin)
	res, _ := login(t, env, "admin", "juist")
	me, err := Me(context.Background(), env, principalFor(t, env, res.Token), MeRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if me.ID != u.ID || me.Username != "admin" || me.Role != "admin" || me.TenantID != 5 {
		t.Errorf("me: %+v", me)
	}
}

func TestMeUnknownUserIsNotFound(t *testing.T) {
	env := newEnv(t)
	_, err := Me(context.Background(), env, platform.Principal{ID: 999}, MeRequest{})
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("verwacht ErrNotFound, kreeg %v", err)
	}
}

func TestLogoutEndsSessionAndProtectRejectsToken(t *testing.T) {
	env := newEnv(t)
	addUser(t, env, "admin", "juist", RoleAdmin)
	res, _ := login(t, env, "admin", "juist")
	p := principalFor(t, env, res.Token)
	if err := Logout(context.Background(), env, p, LogoutRequest{}); err != nil {
		t.Fatal(err)
	}
	if _, ok := platform.LoadSession(context.Background(), env.Deps.KV, res.Token); ok {
		t.Error("token moet na logout ongeldig zijn (me geeft dan 401)")
	}
	if err := Logout(context.Background(), env, p, LogoutRequest{}); err != nil {
		t.Errorf("tweede logout is geen fout: %v", err)
	}
}

func TestSessionExpiresAfterTTL(t *testing.T) {
	now := testNow
	env := newEnv(t)
	env.Now = func() time.Time { return now }
	env.Deps.KV = platform.NewMemoryKV(env.Now)
	addUser(t, env, "u", "pw", RoleUser)
	res, _ := login(t, env, "u", "pw")
	now = now.Add(61 * time.Minute)
	if _, ok := platform.LoadSession(context.Background(), env.Deps.KV, res.Token); ok {
		t.Error("sessie hoort na 1 uur verlopen te zijn")
	}
}

func TestBootstrapAdminOnlyWhenNoUsers(t *testing.T) {
	env := newEnv(t)
	t.Setenv("BOOTSTRAP_ADMIN_USER", "root")
	t.Setenv("BOOTSTRAP_ADMIN_PASSWORD", "start123")
	res, err := login(t, env, "root", "start123")
	if err != nil || res.Role != "admin" {
		t.Fatalf("beginadmin moet inloggen: %+v %v", res, err)
	}
	n, _ := env.Store.CountUser(context.Background())
	if n != 1 {
		t.Errorf("verwacht 1 gebruiker, kreeg %d", n)
	}
	// tweede keer: geen dubbele aanmaak
	if _, err := login(t, env, "root", "start123"); err != nil {
		t.Fatal(err)
	}
	if n, _ := env.Store.CountUser(context.Background()); n != 1 {
		t.Errorf("nooit dubbel, kreeg %d", n)
	}
}

func TestBootstrapCreatedEvenWhenOtherUsersExist(t *testing.T) {
	env := newEnv(t)
	addUser(t, env, "ann", "pw", RoleUser)
	t.Setenv("BOOTSTRAP_ADMIN_USER", "root")
	t.Setenv("BOOTSTRAP_ADMIN_PASSWORD", "start123")
	res, err := login(t, env, "root", "start123")
	if err != nil || res.Role != "admin" {
		t.Fatalf("beginadmin moet ook bij bestaande gebruikers inloggen: %+v %v", res, err)
	}
	// een bestaand account wordt niet overschreven
	t.Setenv("BOOTSTRAP_ADMIN_PASSWORD", "ander")
	if _, err := login(t, env, "root", "ander"); !errors.Is(err, ErrInvalidCredentials) {
		t.Errorf("bestaand wachtwoord moet blijven, kreeg %v", err)
	}
	if n, _ := env.Store.CountUser(context.Background()); n != 2 {
		t.Errorf("verwacht 2 gebruikers, kreeg %d", n)
	}
}

func TestTestAccountsAreSeeded(t *testing.T) {
	env := newEnv(t)
	t.Setenv("TEST_ACCOUNTS", "test-admin:pw1:admin,test-user:pw2:user")
	res, err := login(t, env, "test-user", "pw2")
	if err != nil || res.Role != "user" {
		t.Fatalf("testaccount: %+v %v", res, err)
	}
	if res, err := login(t, env, "test-admin", "pw1"); err != nil || res.Role != "admin" {
		t.Errorf("testadmin: %+v %v", res, err)
	}
}
