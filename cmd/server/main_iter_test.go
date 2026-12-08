package main

import (
	"os"
	"testing"

	"fosyx-platform/features/auth"
)

// Hersteld: de tests liepen tegen de time-out omdat elke login/seed 600000 PBKDF2-rondes deed (±4,5 s); net als in features/auth verlaagt TestMain dit voor de tests.
func TestMain(m *testing.M) {
	auth.PasswordIterations = 1000
	os.Exit(m.Run())
}
