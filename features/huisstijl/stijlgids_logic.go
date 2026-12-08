package huisstijl

import (
	"fmt"
	"math"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// PURE functies van de stijlgids: geen database, geen HTTP, geen klok.

// TokenRows maakt één TokenRow per token. De namen zijn de vereniging van alle sleutels in
// tokens.Shared, tokens.Light, tokens.Dark en de verplichte namen sharedNames en paletteNames
// (zo valt een ontbrekend token op in plaats van weg te vallen).
// Waarde per thema: staat de naam in de paletteblokken, dan die waarde (Light uit tokens.Light, Dark uit
// tokens.Dark); anders de waarde uit tokens.Shared voor beide thema's. Is de waarde afwezig of na
// strings.TrimSpace leeg, dan is de waarde "" en LightMissing/DarkMissing true.
// Group = TokenGroupOf(naam). Sortering: eerst groepvolgorde (kleur, typografie, ruimte, vorm, overig),
// binnen een groep alfabetisch op naam. Wijzig de invoer niet.
func TokenRows(tokens Tokens) []TokenRow {
	seen := make(map[string]struct{})
	add := func(name string) { seen[name] = struct{}{} }
	for name := range tokens.Shared {
		add(name)
	}
	for name := range tokens.Light {
		add(name)
	}
	for name := range tokens.Dark {
		add(name)
	}
	for _, name := range sharedNames {
		add(name)
	}
	for _, name := range paletteNames {
		add(name)
	}

	inPalette := make(map[string]struct{}, len(paletteNames))
	for _, name := range paletteNames {
		inPalette[name] = struct{}{}
	}
	for name := range tokens.Light {
		inPalette[name] = struct{}{}
	}
	for name := range tokens.Dark {
		inPalette[name] = struct{}{}
	}

	take := func(m map[string]string, name string) (string, bool) {
		v, ok := m[name]
		if !ok {
			return "", true
		}
		v = strings.TrimSpace(v)
		if v == "" {
			return "", true
		}
		return v, false
	}

	rows := make([]TokenRow, 0, len(seen))
	for name := range seen {
		row := TokenRow{Name: name, Group: TokenGroupOf(name)}
		if _, ok := inPalette[name]; ok {
			row.Light, row.LightMissing = take(tokens.Light, name)
			row.Dark, row.DarkMissing = take(tokens.Dark, name)
		} else {
			v, missing := take(tokens.Shared, name)
			row.Light, row.Dark = v, v
			row.LightMissing, row.DarkMissing = missing, missing
		}
		rows = append(rows, row)
	}

	rank := func(group string) int {
		switch group {
		case GroupColor:
			return 0
		case GroupTypography:
			return 1
		case GroupSpace:
			return 2
		case GroupShape:
			return 3
		case GroupOther:
			return 4
		default:
			return 5
		}
	}
	sort.Slice(rows, func(i, j int) bool {
		ri, rj := rank(rows[i].Group), rank(rows[j].Group)
		if ri != rj {
			return ri < rj
		}
		return rows[i].Name < rows[j].Name
	})
	return rows
}

// TokenGroupOf geeft de groep van een tokennaam (zonder prefix):
// "focus-color" en alles met voorvoegsel "color-" → GroupColor; "font-" of "line-height-" → GroupTypography;
// "space-" → GroupSpace; "radius-", "shadow-" of "focus-" → GroupShape; anders GroupOther.
// Let op: controleer "focus-color" vóór "focus-".
func TokenGroupOf(name string) string {
	switch {
	case name == "focus-color" || strings.HasPrefix(name, "color-"):
		return GroupColor
	case strings.HasPrefix(name, "font-") || strings.HasPrefix(name, "line-height-"):
		return GroupTypography
	case strings.HasPrefix(name, "space-"):
		return GroupSpace
	case strings.HasPrefix(name, "radius-") || strings.HasPrefix(name, "shadow-") || strings.HasPrefix(name, "focus-"):
		return GroupShape
	default:
		return GroupOther
	}
}

var previewNamePattern = regexp.MustCompile(`^[a-z0-9-]+$`)

// previewProperty geeft de CSS-eigenschap voor een tokennaam, of "" als er geen is.
func previewProperty(name string) string {
	switch {
	case name == "focus-color" || strings.HasPrefix(name, "color-"):
		return "background"
	case strings.HasPrefix(name, "font-size-"):
		return "font-size"
	case strings.HasPrefix(name, "line-height-"):
		return "line-height"
	case strings.HasPrefix(name, "font-"):
		return "font-family"
	case strings.HasPrefix(name, "space-"):
		return "width"
	case strings.HasPrefix(name, "radius-"):
		return "border-radius"
	case strings.HasPrefix(name, "shadow-"):
		return "box-shadow"
	}
	return ""
}

// PreviewCSS maakt CSS-regels waarmee de pagina elk token toont zonder inline style (CSP staat dat niet toe).
// Per rij met een geldige naam (alleen [a-z0-9-]; andere rijen overslaan) en minstens één aanwezige waarde,
// in de volgorde van rows, één regel op één lijn, bv.
//
//	.sg-t-color-primary{background:var(--fosyx-color-primary)}
//
// Eigenschap per naam: voorvoegsel "color-" of "focus-color" → background; "font-size-" → font-size;
// "line-height-" → line-height; "font-" (overige) → font-family; "space-" → width; "radius-" → border-radius;
// "shadow-" → box-shadow; andere namen (bv. focus-width) → geen regel. Eindig elke regel met "\n".
func PreviewCSS(rows []TokenRow) string {
	var sb strings.Builder
	for _, r := range rows {
		if !previewNamePattern.MatchString(r.Name) {
			continue
		}
		lightOK := !r.LightMissing && strings.TrimSpace(r.Light) != ""
		darkOK := !r.DarkMissing && strings.TrimSpace(r.Dark) != ""
		if !lightOK && !darkOK {
			continue
		}
		prop := previewProperty(r.Name)
		if prop == "" {
			continue
		}
		fmt.Fprintf(&sb, ".sg-t-%s{%s:var(--fosyx-%s)}\n", r.Name, prop, r.Name)
	}
	return sb.String()
}

// ContrastRatio berekent het WCAG-contrast (1..21) tussen twee kleuren "#RRGGBB" (hoofd- of kleine letters).
// Relatieve luminantie: lineariseer elk kanaal c/255 (c<=0.03928 → c/12.92, anders ((c+0.055)/1.055)^2.4),
// L = 0.2126 R + 0.7152 G + 0.0722 B; ratio = (Lhoog+0.05)/(Llaag+0.05), onafhankelijk van de volgorde.
// Een ongeldige kleur geeft een fout die de waarde noemt.
func ContrastRatio(fg, bg string) (float64, error) {
	lum := func(color string) (float64, error) {
		if len(color) != 7 || color[0] != '#' {
			return 0, fmt.Errorf("ongeldige kleur %s", color)
		}
		var ch [3]float64
		for i := 0; i < 3; i++ {
			v, err := strconv.ParseUint(color[1+2*i:3+2*i], 16, 8)
			if err != nil {
				return 0, fmt.Errorf("ongeldige kleur %s", color)
			}
			c := float64(v) / 255
			if c <= 0.03928 {
				ch[i] = c / 12.92
			} else {
				ch[i] = math.Pow((c+0.055)/1.055, 2.4)
			}
		}
		return 0.2126*ch[0] + 0.7152*ch[1] + 0.0722*ch[2], nil
	}
	lf, err := lum(fg)
	if err != nil {
		return 0, err
	}
	lb, err := lum(bg)
	if err != nil {
		return 0, err
	}
	if lb > lf {
		lf, lb = lb, lf
	}
	return (lf + 0.05) / (lb + 0.05), nil
}

// LowContrastPairs controleert AAPairs in het thema ("light" of "dark") van tokens en geeft per probleem
// één tekst "<fg> op <bg>: <reden>", waarbij de reden "ontbreekt" is (kleur afwezig/ongeldig) of
// "contrast X.XX < min" (twee decimalen) als ContrastRatio < min. Geen problemen geeft nil.
// Een ander thema dan light of dark geeft één regel "onbekend thema <naam>".
func LowContrastPairs(tokens Tokens, theme string, min float64) []string {
	var colors map[string]string
	switch theme {
	case ThemeLight:
		colors = tokens.Light
	case ThemeDark:
		colors = tokens.Dark
	default:
		return []string{"onbekend thema " + theme}
	}
	var problems []string
	for _, p := range AAPairs {
		ratio, err := ContrastRatio(colors[p.Fg], colors[p.Bg])
		if err != nil {
			problems = append(problems, fmt.Sprintf("%s op %s: %s", p.Fg, p.Bg, MissingText))
			continue
		}
		if ratio < min {
			problems = append(problems, fmt.Sprintf("%s op %s: contrast %.2f < %g", p.Fg, p.Bg, ratio, min))
		}
	}
	return problems
}

var (
	cssCommentPattern = regexp.MustCompile(`(?s)/\*.*?\*/`)
	tagNamePattern    = regexp.MustCompile(`(?:^|[^a-z0-9-])(fosyx-[a-z]+(?:-[a-z]+)*)`)
	classNamePattern  = regexp.MustCompile(`\.(fx-[a-z]+(?:-[a-z]+)*)`)
)

func isNameChar(c byte) bool {
	return c == '-' || (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9')
}

// containsWord zegt of name als heel woord in text staat.
func containsWord(text, name string) bool {
	for start := 0; ; {
		i := strings.Index(text[start:], name)
		if i < 0 {
			return false
		}
		i += start
		end := i + len(name)
		if (i == 0 || !isNameChar(text[i-1])) && (end == len(text) || !isNameChar(text[end])) {
			return true
		}
		start = i + 1
	}
}

// ComponentCoverage geeft de componentnamen uit css die niet in html voorkomen, alfabetisch en zonder dubbelen.
// Componentnamen: elk tag-selector "fosyx-<letters/koppeltekens>" (bv. fosyx-button) en elke klasse ".fx-<letters/koppeltekens>"
// (zonder punt, bv. fx-menu-item). Namen in ignore tellen niet mee. "Voorkomt in html" betekent als
// heel woord: de tekens voor en na zijn geen [a-z0-9-] (fx-menu staat dus niet in "fx-menu-item").
// Alles in CSS-commentaar (/* ... */) wordt genegeerd. Alles gedekt geeft nil.
func ComponentCoverage(css, html string, ignore []string) []string {
	css = cssCommentPattern.ReplaceAllString(css, " ")
	skip := make(map[string]bool, len(ignore))
	for _, n := range ignore {
		skip[n] = true
	}
	names := map[string]bool{}
	for _, m := range tagNamePattern.FindAllStringSubmatch(css, -1) {
		names[m[1]] = true
	}
	for _, m := range classNamePattern.FindAllStringSubmatch(css, -1) {
		names[m[1]] = true
	}
	var missing []string
	for n := range names {
		if skip[n] || containsWord(html, n) {
			continue
		}
		missing = append(missing, n)
	}
	sort.Strings(missing)
	return missing
}

// MenuIconIDs geeft de id's van alle <symbol id="..."> in de SVG-sprite, in bestandsvolgorde.
// Geen symbolen geeft nil.
func MenuIconIDs(svg string) []string {
	var ids []string
	attr := func(tag, name string) (string, bool) {
		for i := 0; i+len(name) <= len(tag); i++ {
			if tag[i:i+len(name)] != name {
				continue
			}
			if i > 0 {
				c := tag[i-1]
				if c != ' ' && c != '\t' && c != '\n' && c != '\r' && c != '/' {
					continue
				}
			}
			j := i + len(name)
			for j < len(tag) && (tag[j] == ' ' || tag[j] == '\t' || tag[j] == '\n' || tag[j] == '\r') {
				j++
			}
			if j >= len(tag) || tag[j] != '=' {
				continue
			}
			j++
			for j < len(tag) && (tag[j] == ' ' || tag[j] == '\t' || tag[j] == '\n' || tag[j] == '\r') {
				j++
			}
			if j >= len(tag) || tag[j] != '"' {
				continue
			}
			j++
			k := strings.IndexByte(tag[j:], '"')
			if k < 0 {
				return "", false
			}
			return tag[j : j+k], true
		}
		return "", false
	}
	s := svg
	for {
		i := strings.Index(s, "<symbol")
		if i < 0 {
			break
		}
		s = s[i+len("<symbol"):]
		if s == "" {
			break
		}
		c := s[0]
		if c != ' ' && c != '\t' && c != '\n' && c != '\r' && c != '>' && c != '/' {
			continue
		}
		end := strings.IndexByte(s, '>')
		if end < 0 {
			break
		}
		tag := s[:end]
		s = s[end+1:]
		if id, ok := attr(tag, "id"); ok {
			ids = append(ids, id)
		}
	}
	return ids
}
