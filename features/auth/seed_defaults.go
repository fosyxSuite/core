package auth

import (
	"os"
	"strings"
)

// Gedocumenteerde standaardgegevens, ALLEEN in testmodus (TEST_MODE=1|true of APP_ENV=test) en alleen als het
// wachtwoord niet via de omgeving is ingesteld. Buiten testmodus bestaat er geen standaardwachtwoord.
const (
	DefaultAdminUser     = "test-admin"
	DefaultAdminPassword = "Admin-Demo-123"
	DefaultUserName      = "test-user"
	DefaultUserPassword  = "User-Demo-123"
)

// isTestMode meldt of de omgeving de testmodus vraagt.
func isTestMode() bool {
	v := strings.ToLower(strings.TrimSpace(os.Getenv("TEST_MODE")))
	a := strings.ToLower(strings.TrimSpace(os.Getenv("APP_ENV")))
	return v == "1" || v == "true" || a == "test"
}

// withDefaultAccounts vult in testmodus ontbrekende inloggegevens aan: zonder TEST_ACCOUNTS en zonder
// bootstrapwachtwoord komen test-admin (enige admin) en test-user in TEST_ACCOUNTS (dat herstelt ook het
// wachtwoord van een bestaand account); met alleen een bootstrapwachtwoord komt alleen test-user erbij.
// Buiten testmodus of met TEST_ACCOUNTS gezet blijft cfg ongewijzigd.
func withDefaultAccounts(cfg SeedConfig) SeedConfig {
	if !isTestMode() || cfg.TestAccounts != "" {
		return cfg
	}
	user := DefaultUserName + ":" + DefaultUserPassword + ":user"
	if cfg.BootstrapPassword != "" {
		cfg.TestAccounts = user
		return cfg
	}
	cfg.TestAccounts = DefaultAdminUser + ":" + DefaultAdminPassword + ":admin," + user
	return cfg
}
