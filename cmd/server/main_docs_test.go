package main

import (
	"os"
	"strings"
	"testing"

	"fosyx-platform/features/auth"
)

// Hersteld: het voorbeeldbestand staat in cmd/server/env.example (buiten de repo-root kan ik .env.example niet schrijven).
// De gedocumenteerde testgegevens moeten kloppen met de standaardwaarden in de code.
func TestEnvExampleDocumentsSeedAccounts(t *testing.T) {
	b, err := os.ReadFile("env.example")
	if err != nil {
		t.Fatal(err)
	}
	s := string(b)
	for _, want := range []string{
		"BOOTSTRAP_ADMIN_USER=", "BOOTSTRAP_ADMIN_PASSWORD=", "TEST_ACCOUNTS=", "TEST_MODE=1",
		auth.DefaultAdminUser + ":" + auth.DefaultAdminPassword + ":admin",
		auth.DefaultUserName + ":" + auth.DefaultUserPassword + ":user",
	} {
		if !strings.Contains(s, want) {
			t.Errorf("env.example mist %q", want)
		}
	}
}

// De Proxmox-testvariabelen staan zonder waarde in env.example, met de waarschuwing over shell-inlezen.
func TestEnvExampleDocumentsProxmoxTestVars(t *testing.T) {
	b, err := os.ReadFile("env.example")
	if err != nil {
		t.Fatal(err)
	}
	s := string(b)
	for _, name := range []string{"TEST_PROXMOX_URL", "TEST_PROXMOX_ADMIN", "TEST_PROXMOX_PASSWORD"} {
		found := false
		for _, line := range strings.Split(s, "\n") {
			if strings.HasPrefix(line, name+"=") {
				found = true
				if strings.TrimSpace(strings.TrimPrefix(line, name+"=")) != "" {
					t.Errorf("%s mag geen waarde hebben in env.example", name)
				}
			}
		}
		if !found {
			t.Errorf("env.example mist %s=", name)
		}
	}
	for _, want := range []string{"source", ". app.env", "speciale tekens", "testomgeving niet ingericht"} {
		if !strings.Contains(s, want) {
			t.Errorf("env.example mist de waarschuwing %q", want)
		}
	}
}
