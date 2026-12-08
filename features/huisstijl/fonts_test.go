package huisstijl

import (
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
)

var sampleFonts = []FontFace{
	{Family: "Roboto", File: "r-400.woff2", Weight: 400, Style: "normal"},
	{Family: "Slab", File: "s-700.woff2", Weight: 700, Style: "normal"},
}

func TestFontsCSSTextAndHeadingFamilies(t *testing.T) {
	css := FontsCSS(sampleFonts, "Roboto", "")
	for _, want := range []string{
		`font-family: "Roboto";`, `font-display: swap;`, `url("/assets/fonts/r-400.woff2") format("woff2")`,
		`--fosyx-font-text: "Roboto", var(--fosyx-font-sans, system-ui, sans-serif);`,
		`--fosyx-font-heading: var(--fosyx-font-text);`,
		"body {\n  font-family: var(--fosyx-font-text);",
		"h1, h2, h3, h4, h5, h6 {\n  font-family: var(--fosyx-font-heading);",
	} {
		if !strings.Contains(css, want) {
			t.Errorf("CSS mist %q", want)
		}
	}
	css = FontsCSS(sampleFonts, "Roboto", "Slab")
	if !strings.Contains(css, `--fosyx-font-heading: "Slab", var(--fosyx-font-text);`) {
		t.Errorf("aparte koptekstletter ontbreekt:\n%s", css)
	}
}

func TestFontsCSSWithoutFilesFallsBackToSystemFonts(t *testing.T) {
	css := FontsCSS(nil, "Roboto", "Slab")
	if strings.Contains(css, "@font-face") || strings.Contains(css, `"Roboto"`) {
		t.Errorf("zonder bestanden geen @font-face of familienaam:\n%s", css)
	}
	if !strings.Contains(css, "--fosyx-font-text: var(--fosyx-font-sans, system-ui, sans-serif);") {
		t.Errorf("systeemterugval ontbreekt:\n%s", css)
	}
}

func TestFontsCSSHasNoExternalReferences(t *testing.T) {
	css := FontsCSS(sampleFonts, "Roboto", "Slab")
	for _, bad := range []string{"http:", "https:", "//", "@import"} {
		if strings.Contains(css, bad) {
			t.Errorf("CSS bevat %q", bad)
		}
	}
}

func TestAvailableFontsOnlyListsExistingFiles(t *testing.T) {
	fsys := fstest.MapFS{"r-400.woff2": {Data: []byte("wOF2x")}}
	got := AvailableFonts(fsys, sampleFonts)
	if len(got) != 1 || got[0].File != "r-400.woff2" {
		t.Errorf("AvailableFonts = %v", got)
	}
	if got := AvailableFonts(nil, sampleFonts); len(got) != 0 {
		t.Errorf("zonder bestandssysteem geen lettertypen, kreeg %v", got)
	}
}

func TestMountServesSystemFontStackAndNoFontFiles(t *testing.T) {
	mux := http.NewServeMux()
	Mount(mux)
	get := func(path string) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest("GET", path, nil))
		return rec
	}
	rec := get("/assets/fosyx-fonts.css")
	body := rec.Body.String()
	if rec.Code != 200 || !strings.Contains(body, "--fosyx-font-heading") ||
		strings.Contains(body, "@font-face") || strings.Contains(body, "http") {
		t.Fatalf("fonts.css: %d\n%s", rec.Code, body)
	}
	if !strings.Contains(body, "var(--fosyx-font-sans, system-ui, sans-serif)") {
		t.Errorf("systeemstack ontbreekt:\n%s", body)
	}
	tokens := get("/assets/fosyx-tokens.css")
	if tokens.Code != 200 || !strings.Contains(tokens.Body.String(), "--fosyx-font-sans:") {
		t.Errorf("tokens.css mist de systeemstack: %d", tokens.Code)
	}
	for _, p := range []string{"/assets/fonts/roboto-latin-400-normal.woff2", "/assets/fonts/README.txt", "/assets/fonts/onbekend.woff2"} {
		if rec := get(p); rec.Code != 404 {
			t.Errorf("%s hoort 404 te geven, kreeg %d", p, rec.Code)
		}
	}
}

func TestAssetsServeOnlyManifestFilesFromFS(t *testing.T) {
	old := Fonts
	defer func() { Fonts = old }()
	Fonts = []FontFace{{Family: "Roboto", File: "r-400.woff2", Weight: 400, Style: "normal"}}
	fsys := fstest.MapFS{
		"r-400.woff2": {Data: []byte("wOF2data")},
		"README.txt":  {Data: []byte("geheim")},
	}
	mux := http.NewServeMux()
	RegisterAssets(mux, fsys, nil)
	get := func(path string) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest("GET", path, nil))
		return rec
	}
	if rec := get("/assets/fonts/r-400.woff2"); rec.Code != 200 ||
		rec.Header().Get("Content-Type") != "font/woff2" || rec.Body.String() != "wOF2data" {
		t.Errorf("font: %d %s", rec.Code, rec.Header().Get("Content-Type"))
	}
	if rec := get("/assets/fonts/README.txt"); rec.Code != 404 {
		t.Errorf("README.txt hoort 404 te geven, kreeg %d", rec.Code)
	}
}

func TestManifestIsEmptyAndLicensesAreOnAllowlist(t *testing.T) {
	if len(Fonts) != 0 {
		t.Errorf("manifest hoort leeg te zijn zolang er geen woff2-bestanden ingebed zijn, kreeg %d", len(Fonts))
	}
	for _, f := range Fonts {
		if !slices.Contains(AllowedFontLicenses, f.License) {
			t.Errorf("%s: licentie %q niet toegestaan", f.File, f.License)
		}
	}
	if slices.Contains(AllowedFontLicenses, "SIL OFL") || slices.Contains(AllowedFontLicenses, "OFL-1.1") {
		t.Error("SIL OFL mag niet op de allowlist staan")
	}
}

func TestGuideDescribesSystemFontStack(t *testing.T) {
	data, err := os.ReadFile("huisstijl.md")
	if err != nil {
		t.Fatal(err)
	}
	guide := string(data)
	if !strings.Contains(guide, "## Lettertypen") {
		t.Fatal("gids mist de paragraaf Lettertypen")
	}
	if !strings.Contains(guide, "systeemlettertype") {
		t.Error("gids moet de systeemlettertype-stack beschrijven")
	}
	for _, f := range Fonts {
		for _, want := range []string{f.Family, "`" + f.File + "`", f.License, f.Source} {
			if !strings.Contains(guide, want) {
				t.Errorf("gids vermeldt %q niet (lettertype %s)", want, f.File)
			}
		}
	}
}
