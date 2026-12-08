package edition

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestFeatureHasNoMigrationAndNoSQL(t *testing.T) {
	if _, err := os.Stat(filepath.Join("..", "..", "migrations", "edition.sql")); err == nil {
		t.Fatal("de feature edition mag geen migratie hebben")
	}
	spec, err := os.ReadFile("spec.yaml")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(spec), "entities: {}") {
		t.Fatal("spec.yaml moet entities: {} hebben")
	}
	files, _ := filepath.Glob("*.go")
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") || strings.HasPrefix(f, "gen_") {
			continue
		}
		src, _ := os.ReadFile(f)
		s := string(src)
		for _, bad := range []string{"database/sql", "sqlx", "SELECT ", "INSERT INTO", "CREATE TABLE"} {
			if strings.Contains(s, bad) {
				t.Errorf("%s bevat %q", f, bad)
			}
		}
	}
}

func TestActivateIsAdminOnlyAndGetNeedsLogin(t *testing.T) {
	spec, err := os.ReadFile("spec.yaml")
	if err != nil {
		t.Fatal(err)
	}
	s := string(spec)
	i := strings.Index(s, "path: /api/v1/edition/activate")
	if i < 0 {
		t.Fatal("activate ontbreekt in spec")
	}
	if !strings.Contains(s[i:i+120], "auth: [admin]") {
		t.Fatal("activate moet auth: [admin] hebben (403 voor user)")
	}
	j := strings.Index(s, "path: /api/v1/edition\n")
	if j < 0 || !strings.Contains(s[j:j+120], "auth: login") {
		t.Fatal("GET /api/v1/edition moet auth: login hebben")
	}
}
