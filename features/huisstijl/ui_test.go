package huisstijl

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
)

const uiPkgDir = "../../web/src/features/huisstijl/"

// guidePath: de huisstijlgids staat in het pakket zelf (docs/ bestaat niet in deze repo).
const guidePath = "huisstijl.md"

func uiRead(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("lezen %s: %v", path, err)
	}
	return string(data)
}

func uiSection(t *testing.T, doc, heading string) string {
	t.Helper()
	_, rest, ok := strings.Cut(doc, "\n"+heading+"\n")
	if !ok {
		t.Fatalf("%s mist de kop %q", guidePath, heading)
	}
	if i := strings.Index(rest, "\n## "); i >= 0 {
		rest = rest[:i]
	}
	return rest
}

func requireOrder(t *testing.T, text string, items ...string) {
	t.Helper()
	last := -1
	for _, it := range items {
		i := strings.Index(text, "`"+it+"`")
		if i < 0 {
			t.Fatalf("%q ontbreekt", it)
		}
		if i < last {
			t.Fatalf("%q staat niet in de juiste volgorde", it)
		}
		last = i
	}
}

// Rechtgezet: de gids wordt gelezen uit features/huisstijl/huisstijl.md in plaats van het niet-bestaande docs/huisstijl.md.
func TestDocsDescribeMenusInOrder(t *testing.T) {
	doc := uiRead(t, guidePath)
	requireOrder(t, uiSection(t, doc, "## Gebruikersmenu"), "Profiel", "Taal", "Tijdzone", "Tenant", "Uitloggen")
	if !strings.Contains(uiSection(t, doc, "## Kopbalk"), "`Apps`") {
		t.Error("kopbalk noemt `Apps` niet")
	}
	for _, msg := range []string{"Geen beschikbare apps", "Apps konden niet worden geladen"} {
		if !strings.Contains(doc, msg) {
			t.Errorf("gids mist de tekst %q", msg)
		}
	}
	side := uiSection(t, doc, "## Zijmenu")
	if !strings.Contains(side, "aangeleverd") {
		t.Error("zijmenu moet zeggen dat de app de items aanlevert")
	}
	requireOrder(t, side, "Start", "Gebruikers", "Tenants", "Licenties", "Audit", "Instellingen")
}

func TestComponentsCSSUsesTokensFocusAndShortTransitions(t *testing.T) {
	css := string(componentsCSS)
	if m := regexp.MustCompile(`#[0-9a-fA-F]{3,8}\b`).FindString(css); m != "" {
		t.Errorf("componenten gebruiken een vaste kleur %s in plaats van een token", m)
	}
	if !strings.Contains(css, "outline: var(--fosyx-focus-width) solid var(--fosyx-focus-color)") {
		t.Error("focusrand moet --fosyx-focus-width en --fosyx-focus-color gebruiken")
	}
	if !strings.Contains(css, "prefers-reduced-motion") {
		t.Error("reduced motion ontbreekt")
	}
	dur := regexp.MustCompile(`(\d+(?:\.\d+)?)(ms|s)\b`)
	for _, line := range strings.Split(css, "\n") {
		if !strings.Contains(line, "transition") || strings.Contains(line, "transition: none") {
			continue
		}
		for _, m := range dur.FindAllStringSubmatch(line, -1) {
			v, _ := strconv.ParseFloat(m[1], 64)
			if m[2] == "s" {
				v *= 1000
			}
			if v > 200 {
				t.Errorf("overgang langer dan 200 ms: %s", strings.TrimSpace(line))
			}
		}
	}
	tokens := string(tokensCSS)
	for _, name := range regexp.MustCompile(`var\((--fosyx-[a-z0-9-]+)`).FindAllStringSubmatch(css, -1) {
		if !strings.Contains(tokens, name[1]+":") {
			t.Errorf("onbekend token %s", name[1])
		}
	}
}

func TestMountServesCSSLogoIconsAndAppIcons(t *testing.T) {
	mux := http.NewServeMux()
	Mount(mux)
	cases := map[string]int{
		"/assets/fosyx-components.css": 200, "/assets/fosyx-tokens.css": 200, "/assets/fosyx-fonts.css": 200,
		"/assets/logo.svg": 200, "/assets/logo-white.svg": 200, "/assets/menu-icons.svg": 200,
		"/assets/app-icons/CRM.svg": 200, "/assets/app-icons/Core.svg": 200,
		"/assets/app-icons/1x.svg": 404, "/assets/app-icons/CRM": 404, "/assets/app-icons/..%2Fx.svg": 404,
	}
	for path, want := range cases {
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest("GET", path, nil))
		if rec.Code != want {
			t.Errorf("%s: %d, verwacht %d", path, rec.Code, want)
		}
	}
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest("GET", "/assets/app-icons/CRM.svg", nil))
	if !strings.Contains(rec.Body.String(), "FosyxCRM") || rec.Header().Get("Content-Type") != svgType {
		t.Error("app-icoon moet de appnaam en het SVG-type hebben")
	}
}

type uiPackage struct {
	Name, Version, License string
	Dependencies           map[string]string `json:"dependencies"`
	DevDependencies        map[string]string `json:"devDependencies"`
	PeerDependencies       map[string]string `json:"peerDependencies"`
	OptionalDependencies   map[string]string `json:"optionalDependencies"`
	Fosyx                  struct {
		Licenses []struct{ Component, License string } `json:"licenses"`
	} `json:"fosyx"`
}

func TestPackageHasPinnedVersionNoDependenciesAndAllowedLicenses(t *testing.T) {
	var pkg uiPackage
	if err := json.Unmarshal([]byte(uiRead(t, uiPkgDir+"package.json")), &pkg); err != nil {
		t.Fatal(err)
	}
	if !regexp.MustCompile(`^\d+\.\d+\.\d+$`).MatchString(pkg.Version) || pkg.Name != "@fosyx/ui" {
		t.Errorf("naam of versie ongeldig: %s %s", pkg.Name, pkg.Version)
	}
	if !strings.Contains(uiRead(t, uiPkgDir+"index.ts"), `UI_VERSION = "`+pkg.Version+`"`) {
		t.Error("UI_VERSION in index.ts moet gelijk zijn aan package.json")
	}
	for _, deps := range []map[string]string{pkg.Dependencies, pkg.DevDependencies, pkg.PeerDependencies, pkg.OptionalDependencies} {
		if len(deps) > 0 {
			t.Errorf("het pakket mag geen afhankelijkheden hebben: %v", deps)
		}
	}
	allowed := []string{"MIT", "BSD-2-Clause", "BSD-3-Clause", "Apache-2.0", "ISC", "0BSD", "Zlib", "Unlicense", "CC0-1.0"}
	if !slices.Contains(allowed, pkg.License) {
		t.Errorf("pakketlicentie %q niet toegestaan", pkg.License)
	}
	if len(pkg.Fosyx.Licenses) < 4 {
		t.Error("licentielijst van meegeleverde onderdelen is onvolledig")
	}
	for _, c := range pkg.Fosyx.Licenses {
		if !slices.Contains(allowed, c.License) {
			t.Errorf("onderdeel %s heeft niet-toegestane licentie %q", c.Component, c.License)
		}
	}
}
