package huisstijl

import (
	"encoding/json"
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

const libDir = "../../web/src/features/huisstijl/lib/"

func readLib(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("lezen van %s: %v", path, err)
	}
	return string(b)
}

func TestMenuDocFixesPositionAndOrder(t *testing.T) {
	doc := readLib(t, "menu.md")
	order := []string{"- `Apps`", "1. `Profiel`", "2. `Taal`", "3. `Tijdzone`", "4. `Tenant`", "5. `Uitloggen`"}
	last := -1
	for _, item := range order {
		i := strings.Index(doc, item)
		if i < 0 {
			t.Fatalf("menu.md mist %q", item)
		}
		if i <= last {
			t.Fatalf("%q staat niet in de vaste volgorde", item)
		}
		last = i
	}
	for _, want := range []string{"Zijmenu", "Geen beschikbare apps", "Apps konden niet worden geladen"} {
		if !strings.Contains(doc, want) {
			t.Errorf("menu.md mist %q", want)
		}
	}
}

func TestLibraryPackageHasAllowedLicenseAndNoDependencies(t *testing.T) {
	var pkg struct {
		Name            string            `json:"name"`
		Version         string            `json:"version"`
		License         string            `json:"license"`
		Dependencies    map[string]string `json:"dependencies"`
		DevDependencies map[string]string `json:"devDependencies"`
		PeerDeps        map[string]string `json:"peerDependencies"`
	}
	if err := json.Unmarshal([]byte(readLib(t, libDir+"package.json")), &pkg); err != nil {
		t.Fatal(err)
	}
	allowed := map[string]bool{"MIT": true, "BSD-2-Clause": true, "BSD-3-Clause": true, "Apache-2.0": true, "ISC": true, "0BSD": true, "Zlib": true, "Unlicense": true, "CC0-1.0": true}
	if !allowed[pkg.License] {
		t.Errorf("licentie %q niet toegestaan", pkg.License)
	}
	if pkg.Version == "" || pkg.Name == "" {
		t.Error("pakket heeft naam en versie nodig")
	}
	if len(pkg.Dependencies)+len(pkg.DevDependencies)+len(pkg.PeerDeps) != 0 {
		t.Error("het pakket mag geen afhankelijkheden hebben")
	}
	third := readLib(t, libDir+"THIRD_PARTY.md")
	for _, want := range []string{"Roboto", "Apache"} {
		if !strings.Contains(third, want) {
			t.Errorf("THIRD_PARTY.md mist %q", want)
		}
	}
}

func TestComponentCSSUsesTokensFocusAndShortTransitions(t *testing.T) {
	css := readLib(t, libDir+"components.css")
	if !strings.Contains(css, "outline: var(--fosyx-focus-width) solid var(--fosyx-focus-color)") {
		t.Error("focusrand moet --fosyx-focus-width en --fosyx-focus-color gebruiken")
	}
	if strings.Contains(css, "http") || strings.Contains(css, "@import") {
		t.Error("de CSS mag niets extern laden")
	}
	dur := regexp.MustCompile(`(\d+(?:\.\d+)?)(ms|s)\b`)
	for _, line := range regexp.MustCompile(`transition[^;]*;`).FindAllString(css, -1) {
		for _, m := range dur.FindAllStringSubmatch(line, -1) {
			v, _ := strconv.ParseFloat(m[1], 64)
			if m[2] == "s" {
				v *= 1000
			}
			if v > 200 {
				t.Errorf("overgang langer dan 200 ms: %s", line)
			}
		}
	}
}
