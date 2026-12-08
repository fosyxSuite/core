package outbox

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func TestSourcesFollowDatabaseRules(t *testing.T) {
	bad := regexp.MustCompile(`AUTO_INCREMENT|SERIAL|IDENTITY|OFFSET|COUNT\(\*\)|SELECT|database/sql|sqlx`)
	files, _ := filepath.Glob("*.go")
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") || strings.HasPrefix(f, "gen_") || f == "actions.go" {
			continue
		}
		src, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		if m := bad.FindString(string(src)); m != "" {
			t.Errorf("%s bevat %q", f, m)
		}
	}
}

func TestFeatureHasNoEntitiesOrMigration(t *testing.T) {
	if _, err := os.Stat(filepath.Join("..", "..", "migrations", "outbox.sql")); err == nil {
		t.Fatal("outbox mag geen migratie hebben")
	}
	spec, _ := os.ReadFile("spec.yaml")
	if !strings.Contains(string(spec), "entities: {}") {
		t.Fatal("spec.yaml moet entities: {} hebben")
	}
}
