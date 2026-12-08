package main

import (
	"database/sql"
	"strings"
	"testing"
)

func TestDBDriverIsPgx(t *testing.T) {
	if dbDriver != "pgx" {
		t.Fatalf("PostgreSQL via pgx verwacht, kreeg driver %q", dbDriver)
	}
	found := false
	for _, d := range sql.Drivers() {
		if d == dbDriver {
			found = true
		}
		if strings.Contains(d, "mysql") {
			t.Fatalf("de MySQL-driver mag niet meer geregistreerd zijn: %v", sql.Drivers())
		}
	}
	if !found {
		t.Fatalf("driver %q niet geregistreerd: %v", dbDriver, sql.Drivers())
	}
}

func TestConnectDBRejectsInvalidDSN(t *testing.T) {
	if db, err := connectDB("dit is geen dsn"); err == nil {
		db.Close()
		t.Fatal("een ongeldige DSN moet een fout geven")
	}
}
