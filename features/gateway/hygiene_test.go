package gateway

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestFeatureHasNoSQLNoMigrationNoFosyxDB(t *testing.T) {
	if _, err := os.Stat(filepath.Join("..", "..", "migrations", "gateway.sql")); err == nil {
		t.Fatal("de feature gateway mag geen migratie hebben")
	}
	spec, err := os.ReadFile("spec.yaml")
	if err != nil {
		t.Fatal(err)
	}
	s := string(spec)
	if !strings.Contains(s, "entities: {}") {
		t.Fatal("spec.yaml moet entities: {} hebben")
	}
	if strings.Contains(s, "fosyxdb") {
		t.Fatal("geen fosyxdb in spec.yaml")
	}
	if strings.Contains(s, "auth: login") || strings.Contains(s, "auth: public") {
		t.Fatal("alle gateway-endpoints zijn alleen voor admin")
	}
	files, _ := filepath.Glob("*.go")
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") || strings.HasPrefix(f, "gen_") {
			continue
		}
		src, _ := os.ReadFile(f)
		for _, bad := range []string{"database/sql", "sqlx", "SELECT ", "INSERT INTO", "CREATE TABLE", "OFFSET"} {
			if strings.Contains(string(src), bad) {
				t.Errorf("%s bevat %q", f, bad)
			}
		}
	}
}

func TestConfigRouteIsAdminOnly(t *testing.T) {
	src, err := os.ReadFile("register.go")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(src), `configHandler(deps, os.Getenv), "admin")`) {
		t.Fatal("het YAML-eindpunt moet met Protect(..., \"admin\") gekoppeld zijn")
	}
}
