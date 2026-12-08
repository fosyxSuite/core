package platform

import (
	"sort"
	"strconv"
	"strings"
)

// Meertalige berichten: catalogi voor nl en en (standaard en).

// DefaultLang is de taal als de header niets bruikbaars bevat.
const DefaultLang = "en"

// SupportedLangs zijn de talen waarvoor een catalogus bestaat.
var SupportedLangs = []string{"en", "nl"}

// Stabiele foutcodes (sleutels in de catalogi).
const (
	CodeNotFound         = "not_found"
	CodeUnauthorized     = "unauthorized"
	CodeForbidden        = "forbidden"
	CodeInvalidJSON      = "invalid_json"
	CodeValidationFailed = "validation_failed"
	CodeInvalidID        = "invalid_id"
	CodePayloadTooLarge  = "payload_too_large"
	CodeInternal         = "internal_error"
)

// ErrorBody is de foutstructuur van alle API-fouten.
type ErrorBody struct {
	Error  string            `json:"error"`
	Code   string            `json:"code,omitempty"`
	Fields map[string]string `json:"fields,omitempty"`
}

// ParseAcceptLanguage splitst een Accept-Language-header in taalcodes,
// op voorkeur (q-waarde aflopend, bij gelijke q de volgorde van de header).
// Alleen het hoofdtaaldeel in kleine letters ("nl-BE;q=0.8" -> "nl"),
// "*" wordt overgeslagen, q=0 of een ongeldige q wordt weggelaten,
// dubbelen komen één keer voor. Lege header geeft een lege lijst.
func ParseAcceptLanguage(header string) []string {
	if header == "" {
		return []string{}
	}
	type entry struct {
		lang string
		q    float64
		idx  int
	}
	var entries []entry
	parts := strings.Split(header, ",")
	for i, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		// split lang and optional q
		subparts := strings.Split(part, ";")
		langPart := strings.TrimSpace(subparts[0])
		if langPart == "*" {
			continue
		}
		// primary subtag
		if dash := strings.Index(langPart, "-"); dash != -1 {
			langPart = langPart[:dash]
		}
		langPart = strings.ToLower(langPart)
		q := 1.0
		if len(subparts) > 1 {
			// find q= value
			for _, opt := range subparts[1:] {
				opt = strings.TrimSpace(opt)
				if strings.HasPrefix(opt, "q=") {
					val := strings.TrimPrefix(opt, "q=")
					if f, err := strconv.ParseFloat(val, 64); err == nil {
						q = f
					}
					break
				}
			}
		}
		if q == 0 {
			continue
		}
		entries = append(entries, entry{lang: langPart, q: q, idx: i})
	}
	// sort by q desc, stable
	sort.SliceStable(entries, func(i, j int) bool {
		if entries[i].q == entries[j].q {
			return entries[i].idx < entries[j].idx
		}
		return entries[i].q > entries[j].q
	})
	// dedupe
	seen := make(map[string]bool)
	var result []string
	for _, e := range entries {
		if !seen[e.lang] {
			seen[e.lang] = true
			result = append(result, e.lang)
		}
	}
	return result
}

// NegotiateLang geeft de eerste taal uit ParseAcceptLanguage die in
// SupportedLangs staat, anders DefaultLang ("en").
func NegotiateLang(header string) string {
	langs := ParseAcceptLanguage(header)
	for _, l := range langs {
		if contains(SupportedLangs, l) {
			return l
		}
	}
	return DefaultLang
}

// Translate geeft de tekst voor key in lang. Onbekende taal of ontbrekende
// sleutel in die taal: val terug op de Engelse tekst; ontbreekt ook die: geef key zelf.
func Translate(lang, key string) string {
	m := Messages()
	// Probeer de gevraagde taal
	if t, ok := m[lang]; ok {
		if v, ok := t[key]; ok {
			return v
		}
	}
	// Val terug op Engels
	if t, ok := m["en"]; ok {
		if v, ok := t[key]; ok {
			return v
		}
	}
	// Geen vertaling gevonden, geef de key terug
	return key
}

// Messages geeft de catalogus per taal (voor tests en documentatie).
func Messages() map[string]map[string]string {
	return catalogs
}
