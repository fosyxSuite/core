package main

import (
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

const dbWebDir = "../../web/src/features/databases"

func dbCSS(t *testing.T) string {
	t.Helper()
	return readText(t, filepath.Join(dbWebDir, "databases.css"))
}

func TestDatabasesCSSHasNoAnimationsAndShortTransitions(t *testing.T) {
	css := dbCSS(t)
	if strings.Contains(css, "@keyframes") {
		t.Error("@keyframes niet toegestaan")
	}
	if regexp.MustCompile(`(^|[;{\s])animation[a-z-]*\s*:`).MatchString(css) {
		t.Error("animation-eigenschappen niet toegestaan")
	}
	for _, m := range regexp.MustCompile(`transition[a-z-]*\s*:[^;}]*`).FindAllString(css, -1) {
		for _, d := range regexp.MustCompile(`(\d*\.?\d+)(ms|s)\b`).FindAllStringSubmatch(m, -1) {
			v, _ := strconv.ParseFloat(d[1], 64)
			if d[2] == "s" {
				v *= 1000
			}
			if v > 200 {
				t.Errorf("transitie langer dan 200ms: %s", m)
			}
		}
	}
}

func TestDatabasesCSSUsesTokensNotHex(t *testing.T) {
	css := dbCSS(t)
	if regexp.MustCompile(`#[0-9a-fA-F]{3,8}\b`).MatchString(css) {
		t.Error("losse hex-kleur in databases.css; gebruik var(--fosyx-...)")
	}
	if !strings.Contains(css, "var(--fosyx-color-secondary)") {
		t.Error("petroleumaccent (secondary-token) ontbreekt")
	}
	if !regexp.MustCompile(`h1,[^{]*h2[^{]*\{[^}]*(serif|--db-serif)`).MatchString(css) {
		t.Error("koppen moeten de schreefletter gebruiken")
	}
}

func TestDatabasesCSSIsResponsive(t *testing.T) {
	css := dbCSS(t)
	for _, want := range []string{"overflow-x: auto", "@media (max-width: 46rem)", "min-height: 44px"} {
		if !strings.Contains(css, want) {
			t.Errorf("verwacht %q in databases.css", want)
		}
	}
	if !strings.Contains(css, "attr(data-label)") {
		t.Error("tabellen moeten op mobiel als kaarten verschijnen")
	}
}

func TestDatabasesViewsHaveNoExternalHostsOrMedia(t *testing.T) {
	files, err := filepath.Glob(filepath.Join(dbWebDir, "*.ts"))
	if err != nil || len(files) == 0 {
		t.Fatalf("geen bronbestanden: %v", err)
	}
	bad := regexp.MustCompile(`https?://|<audio|<video|createElement\("(audio|video)"\)|new Audio\(|gen/sfx|@keyframes`)
	for _, f := range files {
		if strings.HasSuffix(f, ".test.ts") {
			continue
		}
		b, _ := os.ReadFile(f)
		if m := bad.Find(b); m != nil {
			t.Errorf("%s bevat %q", f, m)
		}
	}
}

func TestLayoutHasViewportMeta(t *testing.T) {
	html := readText(t, "../../features/gui/templates/layout.html")
	if !strings.Contains(html, `name="viewport" content="width=device-width, initial-scale=1"`) {
		t.Error("viewport-meta ontbreekt")
	}
}
