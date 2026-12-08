package auth

import (
	"context"
	"crypto/rand"
	"errors"
	"os"
	"strings"
	"time"

	"fosyx-platform/platform"
)

// seedConfigFromEnv leest de omgevingsvariabelen van auth (zonder omringende witruimte of aanhalingstekens).
// Beginadmin: ADMIN_USERNAME / ADMIN_PASSWORD, met BOOTSTRAP_ADMIN_USER / BOOTSTRAP_ADMIN_PASSWORD als terugval.
// Is alleen ADMIN_PASSWORD gezet, dan heet het account "admin". Zonder wachtwoord komt er geen beginadmin.
func seedConfigFromEnv() SeedConfig {
	user := cleanEnvValue(os.Getenv("ADMIN_USERNAME"))
	pass := cleanPassword(os.Getenv("ADMIN_PASSWORD"))
	explicit := pass != ""
	if user == "" {
		user = cleanEnvValue(os.Getenv("BOOTSTRAP_ADMIN_USER"))
	}
	if pass == "" {
		pass = cleanPassword(os.Getenv("BOOTSTRAP_ADMIN_PASSWORD"))
	}
	if explicit && user == "" {
		user = "admin"
	}
	return SeedConfig{
		ExplicitAdmin:     explicit,
		BootstrapUser:     user,
		BootstrapPassword: pass,
		TestAccounts:      cleanEnvValue(os.Getenv("TEST_ACCOUNTS")),
		TokenTTLSeconds:   os.Getenv("AUTH_TOKEN_TTL_SECONDS"),
	}
}

// newPasswordHash hasht password met een nieuwe willekeurige salt van 16 bytes.
func newPasswordHash(password string) (string, error) {
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}
	return HashPassword(password, salt), nil
}

// createSeedUser maakt één gebruiker (tenant 0) met een nieuwe hash; env.Now() is CreatedAt.
func createSeedUser(ctx context.Context, env Env, a SeedAccount) error {
	hash, err := newPasswordHash(a.Password)
	if err != nil {
		return err
	}
	u := User{TenantID: 0, Username: a.Username, PasswordHash: hash, Role: a.Role, CreatedAt: env.Now()}
	return env.Store.CreateUser(ctx, &u)
}

// seedOne maakt het account aan als de gebruikersnaam nog niet bestaat; bestaand account blijft ongewijzigd.
func seedOne(ctx context.Context, env Env, a SeedAccount) error {
	_, err := env.Store.GetUserByUsername(ctx, a.Username)
	if err == nil {
		return nil
	}
	if errors.Is(err, ErrNotFound) {
		return createSeedUser(ctx, env, a)
	}
	return err
}

// hasAdminAccount meldt of de TEST_ACCOUNTS-lijst een account met rol admin bevat.
func hasAdminAccount(accounts []SeedAccount) bool {
	for _, a := range accounts {
		if a.Role == RoleAdmin {
			return true
		}
	}
	return false
}

// SeedUsers maakt startgebruikers aan:
//  1. Zijn BootstrapUser en BootstrapPassword beide gevuld, dan wordt de beginadmin (RoleAdmin) aangemaakt als die
//     gebruikersnaam nog niet bestaat (een bestaand account wordt niet overschreven). De naam wordt in kleine letters
//     opgeslagen (inloggen is hoofdletterongevoelig voor dit account). Komt het wachtwoord uit
//     ADMIN_PASSWORD (ExplicitAdmin) dan gebeurt dat altijd; anders alleen als TEST_ACCOUNTS geen admin bevat
//     (dan is dat account de enige admin).
//  2. Voor elk account uit ParseTestAccounts(cfg.TestAccounts): aanmaken of bijwerken (wachtwoord, rol, deblokkeren)
//     via seedTestAccount, zodat die logins altijd bekend en werkend zijn.
//
// Idempotent: nooit dubbele gebruikers. Een fout bij één account stopt de rest niet; geef de eerste fout terug.
func SeedUsers(ctx context.Context, env Env, cfg SeedConfig) error {
	var first error
	accounts := ParseTestAccounts(cfg.TestAccounts)
	if cfg.BootstrapUser != "" && cfg.BootstrapPassword != "" && (cfg.ExplicitAdmin || !hasAdminAccount(accounts)) {
		// Hersteld: beginadmin in kleine letters opslaan zodat inloggen met "beheer" voor "Beheer" werkt.
		name := strings.ToLower(NormalizeUsername(cfg.BootstrapUser))
		seed := SeedAccount{Username: name, Password: cfg.BootstrapPassword, Role: RoleAdmin}
		if err := seedOne(ctx, env, seed); err != nil {
			first = err
		}
	}
	for _, a := range accounts {
		if err := seedTestAccount(ctx, env, a); err != nil && first == nil {
			first = err
		}
	}
	return first
}

var _ = time.Second // tijd komt uit env.Now, nooit time.Now
var _ platform.Principal
