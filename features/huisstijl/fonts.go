package huisstijl

import (
	_ "embed"
	"fmt"
	"io/fs"
	"net/http"
	"strings"
)

// FontFace beschrijft één meegeleverd lettertypebestand (woff2) en waar het vandaan komt.
type FontFace struct {
	Family  string // CSS-familienaam
	File    string // bestandsnaam in de embedded map met lettertypen
	Weight  int
	Style   string // "normal" of "italic"
	Source  string // herkomst
	License string // moet in AllowedFontLicenses staan
}

const (
	// TextFamily is het lettertype voor lopende tekst; leeg = systeemletter (geen bestanden meegeleverd).
	TextFamily = ""
	// HeadingFamily is het lettertype voor koppen; leeg betekent: dezelfde als de tekstletter.
	HeadingFamily = ""

	fontsURLPrefix = "/assets/fonts/"
	systemStack    = "var(--fosyx-font-sans, system-ui, sans-serif)"
)

// AllowedFontLicenses is de Fosyx-allowlist voor lettertypen.
var AllowedFontLicenses = []string{
	"MIT", "BSD-2-Clause", "BSD-3-Clause", "Apache License 2.0", "ISC", "0BSD", "Zlib", "Unlicense", "CC0",
}

// Fonts is het manifest van meegeleverde lettertypen. Het is bewust leeg: Core gebruikt de
// systeemlettertype-stack (--fosyx-font-sans in fosyx-tokens.css). Wie bestanden toevoegt moet ze
// ook echt embedden en meeleveren; zonder embed serveert deze feature ze niet.
var Fonts []FontFace

//go:embed fosyx-tokens.css
var tokensCSS []byte

// AvailableFonts geeft de lettertypen uit all waarvan het bestand in fsys staat.
func AvailableFonts(fsys fs.FS, all []FontFace) []FontFace {
	var out []FontFace
	for _, f := range all {
		if fsys == nil {
			break
		}
		if st, err := fs.Stat(fsys, f.File); err == nil && !st.IsDir() {
			out = append(out, f)
		}
	}
	return out
}

func hasFamily(faces []FontFace, family string) bool {
	for _, f := range faces {
		if family != "" && f.Family == family {
			return true
		}
	}
	return false
}

func faceRule(f FontFace) string {
	return fmt.Sprintf("@font-face {\n  font-family: %q;\n  font-style: %s;\n  font-weight: %d;\n  font-display: swap;\n  src: url(%q) format(\"woff2\");\n}\n",
		f.Family, f.Style, f.Weight, fontsURLPrefix+f.File)
}

// FontsCSS bouwt het stylesheet: @font-face per beschikbaar bestand, plus de variabelen
// --fosyx-font-text en --fosyx-font-heading en regels voor body en koppen.
// Zonder beschikbare lettertypen blijft alleen de systeemreeks over.
func FontsCSS(faces []FontFace, text, heading string) string {
	var sb strings.Builder
	sb.WriteString("/* Fosyx-lettertypen, zelf gehost. Terugval: systeemletters. */\n")
	for _, f := range faces {
		sb.WriteString(faceRule(f))
	}
	textStack := systemStack
	if hasFamily(faces, text) {
		textStack = fmt.Sprintf("%q, %s", text, systemStack)
	}
	headingStack := "var(--fosyx-font-text)"
	if hasFamily(faces, heading) {
		headingStack = fmt.Sprintf("%q, var(--fosyx-font-text)", heading)
	}
	fmt.Fprintf(&sb, ":root {\n  --fosyx-font-text: %s;\n  --fosyx-font-heading: %s;\n}\n", textStack, headingStack)
	sb.WriteString("body {\n  font-family: var(--fosyx-font-text);\n}\n")
	sb.WriteString("h1, h2, h3, h4, h5, h6 {\n  font-family: var(--fosyx-font-heading);\n}\n")
	return sb.String()
}

func serveBytes(contentType string, data []byte) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", contentType)
		if w.Header().Get("Cache-Control") == "" {
			w.Header().Set("Cache-Control", "public, max-age=86400")
		}
		_, _ = w.Write(data)
	}
}

// RegisterAssets koppelt /assets/fosyx-fonts.css, /assets/fosyx-tokens.css (als tokens gevuld is)
// en /assets/fonts/{file}. Alleen bestanden uit het manifest die in fsys staan worden geserveerd.
func RegisterAssets(mux *http.ServeMux, fsys fs.FS, tokens []byte) {
	faces := AvailableFonts(fsys, Fonts)
	css := []byte(FontsCSS(faces, TextFamily, HeadingFamily))
	mux.HandleFunc("GET /assets/fosyx-fonts.css", serveBytes("text/css; charset=utf-8", css))
	if len(tokens) > 0 {
		mux.HandleFunc("GET /assets/fosyx-tokens.css", serveBytes("text/css; charset=utf-8", tokens))
	}
	allowed := map[string]bool{}
	for _, f := range faces {
		allowed[f.File] = true
	}
	mux.HandleFunc("GET "+fontsURLPrefix+"{file}", func(w http.ResponseWriter, r *http.Request) {
		name := r.PathValue("file")
		if !allowed[name] {
			http.NotFound(w, r)
			return
		}
		data, err := fs.ReadFile(fsys, name)
		if err != nil {
			http.NotFound(w, r)
			return
		}
		serveBytes("font/woff2", data)(w, r)
	})
}

// Mount koppelt tokens, systeemlettertype-CSS, componentstijlen, logo, iconen en de stijlgids (/stijlgids) aan mux.
func Mount(mux *http.ServeMux) {
	mountBrand(mux)
	mountStijlgids(mux)
	RegisterAssets(mux, nil, tokensCSS)
}
