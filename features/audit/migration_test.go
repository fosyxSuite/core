package audit

import (
	"os"
	"strings"
	"testing"
)

func TestIndexMigrationHasIndexGrowthAndRetention(t *testing.T) {
	raw, err := os.ReadFile("../../migrations/audit_index.sql")
	if err != nil {
		t.Fatal(err)
	}
	s := string(raw)
	for _, want := range []string{
		"CREATE INDEX IF NOT EXISTS", "ON audit_events (tenant_id, id)", "Groei", "Bewaartermijn", "maand",
	} {
		if !strings.Contains(s, want) {
			t.Errorf("migratie mist %q", want)
		}
	}
	up := strings.ToUpper(s)
	for _, bad := range []string{"OFFSET", "AUTO_INCREMENT", "SERIAL", "IDENTITY", "`"} {
		if strings.Contains(up, bad) {
			t.Errorf("migratie bevat %q", bad)
		}
	}
}
