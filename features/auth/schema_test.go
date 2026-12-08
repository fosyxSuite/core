package auth

import (
	"context"
	"os"
	"regexp"
	"strings"
	"testing"

	"fosyx-platform/platform"
)

// mysqlOnly vangt MariaDB/MySQL-syntax die PostgreSQL weigert.
var mysqlOnly = regexp.MustCompile("(?i)`|AUTO_INCREMENT|DATETIME|TINYINT|MEDIUMTEXT|LONGTEXT|ENGINE *=|ADD +UNIQUE +INDEX|DROP +INDEX")

func TestColumnsMigrationIsSingleCleanStatement(t *testing.T) {
	b, err := os.ReadFile("../../migrations/auth_users_columns.sql")
	if err != nil {
		t.Fatal(err)
	}
	s := strings.TrimSpace(string(b))
	if strings.Count(s, ";") != 1 || !strings.HasSuffix(s, ";") {
		t.Fatalf("precies één statement met één eindpuntkomma verwacht: %q", s)
	}
	if strings.Contains(s, "--") {
		t.Fatalf("geen commentaar in de migratie (uitrol splitst op puntkomma): %q", s)
	}
	if strings.Contains(s, "$$") {
		t.Fatalf("geen DO $$-blok: de uitrol splitst op puntkomma: %q", s)
	}
	if mysqlOnly.MatchString(s) {
		t.Fatalf("PostgreSQL-syntax verwacht, geen MariaDB/MySQL: %q", s)
	}
	for _, want := range []string{`ADD COLUMN IF NOT EXISTS "email" VARCHAR(255)`, `ADD COLUMN IF NOT EXISTS "blocked" BOOLEAN`} {
		if !strings.Contains(s, want) {
			t.Fatalf("kolom ontbreekt (%s): %q", want, s)
		}
	}
}

func TestSchemaStatementsAreSeparateAndIdempotent(t *testing.T) {
	if len(schemaStatements) != 5 {
		t.Fatalf("verwacht 5 statements, kreeg %d", len(schemaStatements))
	}
	for _, q := range schemaStatements {
		if strings.Contains(q, ";") {
			t.Fatalf("één statement per aanroep: %q", q)
		}
		if !strings.Contains(q, "IF NOT EXISTS") && !strings.Contains(q, "IF EXISTS") {
			t.Fatalf("moet idempotent zijn: %q", q)
		}
	}
}

func TestSchemaStatementsArePostgreSQL(t *testing.T) {
	for _, q := range schemaStatements {
		if mysqlOnly.MatchString(q) {
			t.Fatalf("PostgreSQL-syntax verwacht, geen MariaDB/MySQL: %q", q)
		}
	}
}

func TestUsernameIsUniquePerTenantNotGlobally(t *testing.T) {
	create := schemaStatements[0]
	if strings.Contains(create, "UNIQUE") {
		t.Fatalf("username mag niet globaal uniek zijn: %q", create)
	}
	all := strings.Join(schemaStatements, "\n")
	if !strings.Contains(all, `CREATE UNIQUE INDEX IF NOT EXISTS uq_users_tenant_username ON "users" ("tenant_id", "username")`) ||
		!strings.Contains(all, `DROP CONSTRAINT IF EXISTS "users_username_key"`) {
		t.Fatalf("unieke index per tenant en het laten vallen van de globale beperking ontbreken: %s", all)
	}
}

func TestEnsureSchemaWithoutDatabaseIsNoOp(t *testing.T) {
	if err := EnsureSchema(context.Background(), platform.Deps{}); err != nil {
		t.Fatal(err)
	}
}
