package huisstijl

import (
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

func sgMux() *http.ServeMux {
	mux := http.NewServeMux()
	Mount(mux)
	return mux
}

func sgGet(t *testing.T, path string) (int, string, http.Header) {
	t.Helper()
	rec := httptest.NewRecorder()
	sgMux().ServeHTTP(rec, httptest.NewRequest("GET", path, nil))
	return rec.Code, rec.Body.String(), rec.Header()
}

func sgTokens(t *testing.T) Tokens {
	t.Helper()
	tk, err := loadTokens()
	if err != nil {
		t.Fatal(err)
	}
	return tk
}

func TestStijlgidsIsPublicWithAllSectionsAndToc(t *testing.T) {
	code, body, h := sgGet(t, "/stijlgids") // geen token
	if code != 200 || !strings.HasPrefix(h.Get("Content-Type"), "text/html") {
		t.Fatalf("status %d type %q", code, h.Get("Content-Type"))
	}
	for _, s := range []string{"Kleuren", "Typografie", "Ruimte en vormen", "Logo en app-iconen", "Lettertypen", "Iconen", "Menu", "Componenten"} {
		if !strings.Contains(body, "<h2 id=\"h-") || !strings.Contains(body, ">"+s+"</h2>") {
			t.Errorf("sectie %q ontbreekt", s)
		}
		if !strings.Contains(body, ">"+s+"</a>") {
			t.Errorf("inhoudsopgave mist %q", s)
		}
	}
	for _, sec := range Sections {
		if !strings.Contains(body, `id="`+sec.ID+`"`) || !strings.Contains(body, `href="#`+sec.ID+`"`) {
			t.Errorf("anker %s ontbreekt", sec.ID)
		}
	}
}

func TestEveryTokenShowsNameAndValueInBothThemes(t *testing.T) {
	tk := sgTokens(t)
	_, body, _ := sgGet(t, "/stijlgids")
	for name, v := range tk.Light {
		if !strings.Contains(body, "--fosyx-"+name) || !strings.Contains(body, v) {
			t.Errorf("licht token %s=%s niet getoond", name, v)
		}
	}
	for name, v := range tk.Dark {
		if !strings.Contains(body, v) {
			t.Errorf("donker token %s=%s niet getoond", name, v)
		}
	}
	for name := range tk.Shared {
		if !strings.Contains(body, "--fosyx-"+name) {
			t.Errorf("gedeeld token %s niet getoond", name)
		}
	}
}

func TestMissingTokenIsMarkedNotDropped(t *testing.T) {
	tk := Tokens{Shared: map[string]string{}, Light: map[string]string{"color-text": "#172438", "color-brand": " "}, Dark: map[string]string{"color-text": "#F4F7FC"}}
	out, err := RenderStijlgids(BuildPageData(tk, nil, nil))
	if err != nil {
		t.Fatal(err)
	}
	s := string(out)
	if !strings.Contains(s, "ontbreekt") || !strings.Contains(s, "--fosyx-color-brand") || !strings.Contains(s, "--fosyx-color-primary") {
		t.Error("ontbrekende waarde niet gemarkeerd")
	}
	if !strings.Contains(s, "#172438") {
		t.Error("aanwezige waarde ontbreekt")
	}
}

func TestNewTokenAppearsWithoutChangingThePage(t *testing.T) {
	tk := sgTokens(t)
	tk.Light["color-brand"], tk.Dark["color-brand"] = "#123456", "#654321"
	out, err := RenderStijlgids(BuildPageData(tk, nil, []string{"menu-nieuw"}))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"--fosyx-color-brand", "#123456", "#654321", "menu-nieuw"} {
		if !strings.Contains(string(out), want) {
			t.Errorf("%q ontbreekt", want)
		}
	}
	if css := PreviewCSS(TokenRows(tk)); !strings.Contains(css, ".sg-t-color-brand{background:var(--fosyx-color-brand)}") {
		t.Error("voorbeeldregel voor nieuw token ontbreekt")
	}
}

func TestOnlyOwnResourcesAreLoaded(t *testing.T) {
	_, body, _ := sgGet(t, "/stijlgids")
	_, css, _ := sgGet(t, "/assets/stijlgids.css")
	_, js, _ := sgGet(t, "/assets/stijlgids.js")
	for name, s := range map[string]string{"html": body, "css": css, "js": js} {
		if strings.Contains(s, "http://") || strings.Contains(s, "https://") || strings.Contains(s, "//fonts.") {
			t.Errorf("%s verwijst naar een externe host", name)
		}
	}
	for _, l := range []string{"/assets/fosyx-tokens.css", "/assets/fosyx-fonts.css", "/assets/fosyx-components.css", "/assets/stijlgids.css"} {
		if !strings.Contains(body, `href="`+l+`"`) {
			t.Errorf("stylesheet %s niet geladen", l)
		}
	}
	if strings.Contains(body, "style=") || strings.Contains(body, "<style") {
		t.Error("inline stijl is niet toegestaan")
	}
	if !strings.Contains(css, "var(--fosyx-") {
		t.Error("CSS gebruikt geen tokens")
	}
	if re := regexp.MustCompile(`#[0-9A-Fa-f]{3,8}\b`); re.MatchString(strings.Split(css, "Voorbeelden per token")[0]) {
		t.Error("vaste opmaak bevat een eigen kleur buiten de tokens")
	}
}

func TestLogosAppIconsAndFaviconAreShown(t *testing.T) {
	_, body, _ := sgGet(t, "/stijlgids")
	for _, u := range []string{"/assets/logo.svg", "/assets/logo-white.svg", "/assets/logo-black.svg", "/assets/favicon.svg"} {
		if !strings.Contains(body, `src="`+u+`"`) {
			t.Errorf("%s ontbreekt", u)
		}
	}
	for _, fn := range AppIconFunctions {
		if _, err := AppName(fn); err != nil {
			t.Errorf("ongeldige app-functie %q", fn)
		}
		u := "/assets/app-icons/" + fn + ".svg"
		if strings.Count(body, `src="`+u+`"`) < 2 {
			t.Errorf("%s moet op licht én donker vlak staan", u)
		}
		if code, _, _ := sgGet(t, u); code != 200 {
			t.Errorf("%s geeft %d", u, code)
		}
	}
	if !strings.Contains(body, `data-fosyx-theme="light"`) || !strings.Contains(body, `data-fosyx-theme="dark"`) {
		t.Error("vlakken voor licht en donker ontbreken")
	}
}

func TestTypographyStylesAndFonts(t *testing.T) {
	_, body, _ := sgGet(t, "/stijlgids")
	for _, c := range []string{"sg-style-h1", "sg-style-body", "sg-style-small", "sg-style-code"} {
		if !strings.Contains(body, c) {
			t.Errorf("tekststijl %s ontbreekt", c)
		}
	}
	for _, f := range availableFaces() {
		if !strings.Contains(body, "/assets/fonts/"+f.File) {
			t.Errorf("lettertype %s niet getoond", f.File)
		}
	}
}

func TestMenuSectionHasHeaderMenusAndKeyboardSupport(t *testing.T) {
	_, body, _ := sgGet(t, "/stijlgids")
	for _, want := range []string{"fx-header", "Apps", "Anna de Vries", "fx-sidebar", `aria-expanded="false"`, `aria-current="page"`, "Geen beschikbare apps", "Apps konden niet worden geladen"} {
		if !strings.Contains(body, want) {
			t.Errorf("menu mist %q", want)
		}
	}
	last := -1
	for _, l := range UserMenuLabels {
		i := strings.Index(body, ">"+l+"<")
		if i < 0 || i < last {
			t.Errorf("gebruikersmenu-item %q ontbreekt of staat in de verkeerde volgorde", l)
		}
		last = i
	}
	if UserMenuLabels[len(UserMenuLabels)-1] != "Uitloggen" {
		t.Error("Uitloggen moet laatst staan")
	}
	_, js, _ := sgGet(t, "/assets/stijlgids.js")
	for _, k := range []string{"Escape", "ArrowDown", "ArrowUp", "Home", "End", "keydown"} {
		if !strings.Contains(js, k) {
			t.Errorf("toetsenbordafhandeling mist %s", k)
		}
	}
}

func TestEveryComponentSelectorHasADemo(t *testing.T) {
	_, body, _ := sgGet(t, "/stijlgids")
	if missing := ComponentCoverage(string(componentsCSS), body, ComponentIgnore); len(missing) != 0 {
		t.Errorf("componenten zonder voorbeeld op de stijlgids: %v", missing)
	}
	for _, state := range []string{"Standaard", "Hover", "Focus", "Uitgeschakeld", "Fout", "Leeg", "disabled", `aria-invalid="true"`} {
		if !strings.Contains(body, state) {
			t.Errorf("toestand %q ontbreekt", state)
		}
	}
}

func TestThemeSwitchIsStoredAndFollowsSystem(t *testing.T) {
	_, body, _ := sgGet(t, "/stijlgids")
	_, js, _ := sgGet(t, "/assets/stijlgids.js")
	if !strings.Contains(body, "data-sg-theme-toggle") {
		t.Error("themaschakelaar ontbreekt")
	}
	for _, k := range []string{`"fosyx-theme"`, "localStorage.setItem", "prefers-color-scheme: dark", "fosyxTheme"} {
		if !strings.Contains(js, k) {
			t.Errorf("thema-script mist %s", k)
		}
	}
	if strings.Index(body, "stijlgids.js") > strings.Index(body, "<body") {
		t.Error("het thema-script hoort in de head, tegen flitsen")
	}
}

func TestTransitionsAreAtMost200msAndLayoutIsResponsive(t *testing.T) {
	_, css, _ := sgGet(t, "/assets/stijlgids.css")
	for _, m := range regexp.MustCompile(`transition:[^;]*?(\d+)ms`).FindAllStringSubmatch(css, -1) {
		if n, _ := strconv.Atoi(m[1]); n > 200 {
			t.Errorf("overgang van %d ms", n)
		}
	}
	for _, want := range []string{"min-width: 80rem", "min-height: 2.75rem", "prefers-reduced-motion", "grid-template-columns: repeat(auto-fill"} {
		if !strings.Contains(css, want) {
			t.Errorf("CSS mist %q", want)
		}
	}
	for _, bad := range []string{"overflow: hidden", "overflow-x: hidden"} {
		if strings.Contains(css, bad) {
			t.Errorf("CSS bevat %q", bad)
		}
	}
	if src, err := os.ReadFile("fosyx-components.css"); err == nil && !strings.Contains(string(src), "min-height: 2.75rem") {
		t.Error("componenten halen 44 px niet")
	}
}

func TestSecurityHeaders(t *testing.T) {
	_, _, h := sgGet(t, "/stijlgids")
	csp := h.Get("Content-Security-Policy")
	if !strings.Contains(csp, "default-src 'self'") || strings.Contains(csp, "unsafe-inline") {
		t.Errorf("CSP %q", csp)
	}
}

func TestTokenRowsMissingGroupsAndOrder(t *testing.T) {
	tk := Tokens{Shared: map[string]string{"space-2": "0.5rem", "font-mono": " "}, Light: map[string]string{"color-text": "#111111"}, Dark: map[string]string{}}
	rows := TokenRows(tk)
	by := map[string]TokenRow{}
	for _, r := range rows {
		by[r.Name] = r
	}
	if r := by["space-2"]; r.Light != "0.5rem" || r.Dark != "0.5rem" || r.Group != GroupSpace || r.LightMissing || r.DarkMissing {
		t.Errorf("space-2: %+v", r)
	}
	if r := by["color-text"]; r.Light != "#111111" || r.Dark != "" || r.LightMissing || !r.DarkMissing {
		t.Errorf("color-text: %+v", r)
	}
	if r := by["font-mono"]; !r.LightMissing || r.Group != GroupTypography {
		t.Errorf("font-mono: %+v", r)
	}
	if r := by["color-primary"]; !r.LightMissing || !r.DarkMissing {
		t.Errorf("verplicht token moet als ontbrekend verschijnen: %+v", r)
	}
	if len(rows) != len(sharedNames)+len(paletteNames) {
		t.Errorf("verwacht %d rijen, kreeg %d", len(sharedNames)+len(paletteNames), len(rows))
	}
	if rows[0].Group != GroupColor {
		t.Errorf("kleuren eerst, kreeg %s", rows[0].Group)
	}
}

func TestTokenGroupOf(t *testing.T) {
	cases := map[string]string{
		"color-primary": GroupColor, "focus-color": GroupColor, "font-sans": GroupTypography, "font-size-sm": GroupTypography,
		"line-height-tight": GroupTypography, "space-4": GroupSpace, "radius-md": GroupShape, "shadow-sm": GroupShape,
		"focus-width": GroupShape, "iets-anders": GroupOther,
	}
	for name, want := range cases {
		if got := TokenGroupOf(name); got != want {
			t.Errorf("%s: %s, verwacht %s", name, got, want)
		}
	}
}

func TestPreviewCSSPerProperty(t *testing.T) {
	rows := []TokenRow{
		{Name: "color-primary", Light: "#5928A2", Dark: "#D3B7FF"},
		{Name: "font-size-lg", Light: "1.25rem", Dark: "1.25rem"},
		{Name: "space-4", Light: "1rem", Dark: "1rem"},
		{Name: "radius-md", Light: "0.5rem", Dark: "0.5rem"},
		{Name: "shadow-sm", Light: "x", Dark: "x"},
		{Name: "focus-width", Light: "2px", Dark: "2px"},
		{Name: "kwaad}name", Light: "x", Dark: "x"},
		{Name: "color-leeg", LightMissing: true, DarkMissing: true},
	}
	css := PreviewCSS(rows)
	for _, want := range []string{
		".sg-t-color-primary{background:var(--fosyx-color-primary)}\n",
		".sg-t-font-size-lg{font-size:var(--fosyx-font-size-lg)}\n",
		".sg-t-space-4{width:var(--fosyx-space-4)}\n",
		".sg-t-radius-md{border-radius:var(--fosyx-radius-md)}\n",
		".sg-t-shadow-sm{box-shadow:var(--fosyx-shadow-sm)}\n",
	} {
		if !strings.Contains(css, want) {
			t.Errorf("mist %q in %q", want, css)
		}
	}
	for _, bad := range []string{"focus-width", "kwaad", "color-leeg"} {
		if strings.Contains(css, bad) {
			t.Errorf("%s hoort niet in de CSS", bad)
		}
	}
}

func TestContrastRatio(t *testing.T) {
	r, err := ContrastRatio("#000000", "#FFFFFF")
	if err != nil || r < 20.99 || r > 21.01 {
		t.Fatalf("zwart op wit: %v %v", r, err)
	}
	if r2, _ := ContrastRatio("#ffffff", "#000000"); r2 != r {
		t.Error("volgorde mag niet uitmaken")
	}
	if r3, _ := ContrastRatio("#777777", "#777777"); r3 < 0.99 || r3 > 1.01 {
		t.Errorf("gelijk: %v", r3)
	}
	if _, err := ContrastRatio("rood", "#FFFFFF"); err == nil || !strings.Contains(err.Error(), "rood") {
		t.Errorf("fout verwacht met waarde: %v", err)
	}
}

func TestTextContrastIsAtLeastAAInBothThemes(t *testing.T) {
	tk := sgTokens(t)
	for _, theme := range []string{ThemeLight, ThemeDark} {
		if problems := LowContrastPairs(tk, theme, MinTextContrast); len(problems) != 0 {
			t.Errorf("%s: %v", theme, problems)
		}
	}
}

func TestLowContrastPairsReportsProblems(t *testing.T) {
	tk := Tokens{Light: map[string]string{"color-text": "#777777", "color-background": "#808080"}}
	got := LowContrastPairs(tk, ThemeLight, MinTextContrast)
	joined := strings.Join(got, "\n")
	if !strings.Contains(joined, "color-text op color-background: contrast ") || !strings.Contains(joined, "< 4.5") {
		t.Errorf("laag contrast niet gemeld: %v", got)
	}
	if !strings.Contains(joined, "color-primary op color-background: ontbreekt") {
		t.Errorf("ontbrekende kleur niet gemeld: %v", got)
	}
	if g := LowContrastPairs(tk, "sepia", 4.5); len(g) != 1 || g[0] != "onbekend thema sepia" {
		t.Errorf("onbekend thema: %v", g)
	}
}

func TestComponentCoverage(t *testing.T) {
	css := "/* fosyx-oud .fx-oud */ fosyx-button button {} .fx-menu-item:hover {} .fx-menu {} .fx-demo {} fosyx-nieuw {}"
	html := `<fosyx-button><div class="fx-menu-item"></div>`
	got := ComponentCoverage(css, html, []string{"fx-demo"})
	if len(got) != 2 || got[0] != "fosyx-nieuw" || got[1] != "fx-menu" {
		t.Errorf("kreeg %v", got)
	}
	if g := ComponentCoverage(css, html+` fx-menu fosyx-nieuw`, []string{"fx-demo"}); g != nil {
		t.Errorf("alles gedekt, kreeg %v", g)
	}
}

func TestMenuIconIDs(t *testing.T) {
	svg := `<svg><symbol id="a-1" viewBox="0 0 1 1"/><symbol viewBox="0 0 1 1" id="menu-b"></symbol></svg>`
	if got := MenuIconIDs(svg); len(got) != 2 || got[0] != "a-1" || got[1] != "menu-b" {
		t.Errorf("kreeg %v", got)
	}
	if MenuIconIDs("<svg></svg>") != nil {
		t.Error("geen symbolen moet nil geven")
	}
	_, body, _ := sgGet(t, "/stijlgids")
	if !strings.Contains(body, "menu-icons.svg#menu-home") {
		t.Error("iconen uit de sprite ontbreken")
	}
}
