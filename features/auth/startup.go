package auth

import (
	"context"
	"log"

	"fosyx-platform/platform"
)

// SeedOnStart maakt bij het opstarten (vóór het eerste verzoek) de beginadmin en de TEST_ACCOUNTS aan in store.
// Dit is dezelfde opslag die RegisterWithStore gebruikt (SQL of geheugen).
// Met een database wordt eerst de users-tabel gecontroleerd en zo nodig hersteld (EnsureSchema).
// In testmodus (TEST_MODE=1 of APP_ENV=test) en zonder ingesteld wachtwoord komen de standaardaccounts
// uit seed_defaults.go (test-admin als enige admin en test-user). Buiten testmodus is er geen standaardwachtwoord.
// Idempotent: herstarten geeft geen dubbele gebruikers.
// Zijn er daarna nog geen gebruikers, dan volgt een waarschuwing in de log; nooit met wachtwoord.
func SeedOnStart(ctx context.Context, deps platform.Deps, store Store) error {
	ensureSchemaLogged(ctx, deps)
	env := Env{Store: store, Now: deps.Now, Events: deps.Events, Deps: deps}
	raw := seedConfigFromEnv()
	cfg := withDefaultAccounts(raw)
	if cfg != raw {
		log.Printf("waarschuwing: testmodus zonder ingesteld wachtwoord; standaardaccounts 'test-admin' en 'test-user' gebruikt")
	}
	warnSeedConfig(cfg)
	if err := SeedUsers(ctx, env, cfg); err != nil {
		return err
	}
	n, err := store.CountUser(ctx)
	if err != nil {
		return err
	}
	if n == 0 {
		log.Printf("waarschuwing: geen gebruikers en geen beginadmin: stel BOOTSTRAP_ADMIN_USER en BOOTSTRAP_ADMIN_PASSWORD in")
	} else {
		log.Printf("startgebruikers gereed (%d gebruikers)", n)
	}
	return nil
}

// warnSeedConfig meldt in de log (nooit met wachtwoorden) waarom inloggen straks kan falen:
// TEST_ACCOUNTS gevuld maar zonder geldig account, of helemaal geen inloggegevens ingesteld.
func warnSeedConfig(cfg SeedConfig) {
	valid := len(ParseTestAccounts(cfg.TestAccounts))
	if cfg.TestAccounts != "" && valid == 0 {
		log.Printf("waarschuwing: TEST_ACCOUNTS bevat geen geldig account (verwacht 'naam:wachtwoord:rol', rol admin of user)")
	}
	if valid == 0 && (cfg.BootstrapUser == "" || cfg.BootstrapPassword == "") {
		log.Printf("waarschuwing: geen BOOTSTRAP_ADMIN_USER/BOOTSTRAP_ADMIN_PASSWORD en geen TEST_ACCOUNTS: inloggen is niet mogelijk")
	}
}
