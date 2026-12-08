package huisstijl

import (
	"bytes"
	"embed"
	"encoding/json"
	"html/template"
	"io/fs"
	"log"
	"net/http"
	"strings"
)

//go:embed stijlgids/page.html stijlgids/stijlgids.css stijlgids/stijlgids.js
var stijlgidsFS embed.FS

//go:embed tokens.json
var tokensJSON []byte

var stijlgidsTpl = template.Must(template.ParseFS(stijlgidsFS, "stijlgids/page.html"))

const stijlgidsCSP = "default-src 'self'; img-src 'self' data:; style-src 'self'; script-src 'self'; frame-ancestors 'none'"

// mountStijlgids koppelt de publieke stijlgids: de pagina, haar stylesheet en haar script. Geen API nodig.
func mountStijlgids(mux *http.ServeMux) {
	mux.HandleFunc("GET /stijlgids", serveStijlgids)
	mux.HandleFunc("GET /assets/stijlgids.css", serveStijlgidsCSS)
	mux.HandleFunc("GET /assets/stijlgids.js", func(w http.ResponseWriter, r *http.Request) {
		data, _ := stijlgidsFS.ReadFile("stijlgids/stijlgids.js")
		serveBytes("text/javascript; charset=utf-8", data)(w, r)
	})
}

func loadTokens() (Tokens, error) {
	var t Tokens
	err := json.Unmarshal(tokensJSON, &t)
	return t, err
}

func spriteIDs() []string {
	data, err := fs.ReadFile(brandFS, "brand/menu-icons.svg")
	if err != nil {
		return nil
	}
	return MenuIconIDs(string(data))
}

// availableFaces geeft de meegeleverde lettertypen; zonder meegeleverde bestanden is dat geen enkele.
func availableFaces() []FontFace {
	return nil
}

func serveStijlgids(w http.ResponseWriter, r *http.Request) {
	tokens, err := loadTokens()
	if err != nil {
		log.Printf("waarschuwing: tokens.json onleesbaar: %v", err)
		http.Error(w, "stijlgids niet beschikbaar", http.StatusInternalServerError)
		return
	}
	page, err := RenderStijlgids(BuildPageData(tokens, availableFaces(), spriteIDs()))
	if err != nil {
		log.Printf("waarschuwing: stijlgids renderen mislukt: %v", err)
		http.Error(w, "stijlgids niet beschikbaar", http.StatusInternalServerError)
		return
	}
	h := w.Header()
	h.Set("Content-Type", "text/html; charset=utf-8")
	h.Set("Cache-Control", "no-cache")
	h.Set("Content-Security-Policy", stijlgidsCSP)
	h.Set("X-Content-Type-Options", "nosniff")
	_, _ = w.Write(page)
}

// serveStijlgidsCSS = vaste opmaak + per token een voorbeeldregel (PreviewCSS).
func serveStijlgidsCSS(w http.ResponseWriter, r *http.Request) {
	tokens, err := loadTokens()
	if err != nil {
		http.Error(w, "niet beschikbaar", http.StatusInternalServerError)
		return
	}
	static, _ := stijlgidsFS.ReadFile("stijlgids/stijlgids.css")
	css := string(static) + "\n/* Voorbeelden per token (gegenereerd) */\n" + PreviewCSS(TokenRows(tokens))
	w.Header().Set("Cache-Control", "no-cache")
	serveBytes("text/css; charset=utf-8", []byte(css))(w, r)
	w.Header().Set("Cache-Control", "no-cache")
}

func rowsOf(rows []TokenRow, groups ...string) []TokenRow {
	var out []TokenRow
	for _, r := range rows {
		for _, g := range groups {
			if r.Group == g {
				out = append(out, r)
				break
			}
		}
	}
	return out
}

// BuildPageData zet tokens, lettertypen en sprite-id's om in de gegevens voor het sjabloon.
func BuildPageData(tokens Tokens, faces []FontFace, spriteIDs []string) PageData {
	rows := TokenRows(tokens)
	d := PageData{
		Sections:   Sections,
		Colors:     rowsOf(rows, GroupColor),
		Typography: rowsOf(rows, GroupTypography),
		Spacing:    rowsOf(rows, GroupSpace),
		Shapes:     rowsOf(rows, GroupShape, GroupOther),
		Fonts:      faces,
		MenuIcons:  spriteIDs,
		UserMenu:   UserMenuLabels,
		TextStyles: []TextStyle{
			{"Kop 1", "sg-style-h1", "h1", "Een duidelijke hoofdkop"},
			{"Kop 2", "sg-style-h2", "h2", "Een sectiekop voor onderdelen"},
			{"Kop 3", "sg-style-h3", "h3", "Een kleine kop"},
			{"Lopende tekst", "sg-style-body", "p", "Lopende tekst staat in het systeemlettertype en blijft goed leesbaar op elk scherm, in licht en donker."},
			{"Klein", "sg-style-small", "small", "Kleine tekst voor toelichting en bijschriften."},
			{"Code", "sg-style-code", "code", "const thema = \"donker\";"},
		},
		Logos: []LogoView{
			{"Logo kleur", "/assets/logo.svg", ThemeLight},
			{"Logo zwart", "/assets/logo-black.svg", ThemeLight},
			{"Logo wit", "/assets/logo-white.svg", ThemeDark},
		},
	}
	for _, fn := range AppIconFunctions {
		if name, err := AppName(fn); err == nil {
			d.AppIcons = append(d.AppIcons, AppIconView{name, "/assets/app-icons/" + fn + ".svg"})
		}
	}
	d.Buttons = buttonDemos()
	return d
}

// buttonDemos geeft elke knopvariant in de toestanden standaard, hover, focus en uitgeschakeld.
func buttonDemos() []ButtonDemo {
	var out []ButtonDemo
	for _, v := range []string{"", "primary", "secondary", "danger"} {
		name := "Neutraal"
		if v != "" {
			name = strings.ToUpper(v[:1]) + v[1:]
		}
		out = append(out,
			ButtonDemo{name, v, "Standaard", "", false},
			ButtonDemo{name, v, "Hover", "sg-hover", false},
			ButtonDemo{name, v, "Focus", "sg-focus", false},
			ButtonDemo{name, v, "Uitgeschakeld", "", true},
		)
	}
	return out
}

// RenderStijlgids vult het sjabloon in.
func RenderStijlgids(d PageData) ([]byte, error) {
	var buf bytes.Buffer
	if err := stijlgidsTpl.ExecuteTemplate(&buf, "page.html", d); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
