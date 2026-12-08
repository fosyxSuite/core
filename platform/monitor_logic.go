package platform

import (
	"encoding/json"
	"strconv"
	"strings"
)

// Rechtgezet: de stubs zijn uitgewerkt; FormatSample gebruikt nu EscapeLabel (ook voor nieuwe regels).

// EscapeLabel maakt een labelwaarde veilig voor het Prometheus-tekstformaat: backslash -> \\, dubbele
// aanhalingsteken -> \", nieuwe regel -> \n (backslash + n). Andere tekens blijven.
func EscapeLabel(s string) string {
	var sb strings.Builder
	for _, ch := range s {
		switch ch {
		case '\\':
			sb.WriteString(`\\`)
		case '"':
			sb.WriteString(`\"`)
		case '\n':
			sb.WriteString(`\n`)
		default:
			sb.WriteRune(ch)
		}
	}
	return sb.String()
}

// FormatSample geeft één meetregel zonder slotnieuwe regel: `naam{a="1",b="2"} waarde` of, zonder labels,
// `naam waarde`. De labels komen in de gegeven volgorde, waarden via EscapeLabel. De waarde via
// strconv.FormatFloat(v, 'g', -1, 64) (3 -> "3", 0.5 -> "0.5"); +Inf -> "+Inf", NaN -> "NaN".
func FormatSample(name string, labels [][2]string, value float64) string {
	var sb strings.Builder
	sb.WriteString(name)
	if len(labels) > 0 {
		sb.WriteByte('{')
		for i, kv := range labels {
			if i > 0 {
				sb.WriteByte(',')
			}
			sb.WriteString(kv[0])
			sb.WriteString(`="`)
			sb.WriteString(EscapeLabel(kv[1]))
			sb.WriteByte('"')
		}
		sb.WriteByte('}')
	}
	sb.WriteByte(' ')
	sb.WriteString(strconv.FormatFloat(value, 'g', -1, 64))
	return sb.String()
}

func isDigits(s string) bool {
	if s == "" {
		return false
	}
	for _, c := range s {
		if c < '0' || c > '9' {
			return false
		}
	}
	return true
}

func isHex(s string) bool {
	if s == "" {
		return false
	}
	for _, c := range s {
		if !(c >= '0' && c <= '9' || c >= 'a' && c <= 'f' || c >= 'A' && c <= 'F') {
			return false
		}
	}
	return true
}

func isUUIDSegment(s string) bool {
	parts := strings.Split(s, "-")
	if len(parts) != 5 {
		return false
	}
	for i, n := range []int{8, 4, 4, 4, 12} {
		if len(parts[i]) != n || !isHex(parts[i]) {
			return false
		}
	}
	return true
}

func NormalizePath(path string) string {
	if path == "" {
		return "/"
	}
	segs := strings.Split(path, "/")
	for i, s := range segs {
		if isDigits(s) || isUUIDSegment(s) || (len(s) >= 16 && isHex(s)) {
			segs[i] = "{id}"
		}
	}
	return strings.Join(segs, "/")
}

// AggregateReady maakt het readyz-antwoord uit checks (onderdeel -> "ok"|"down"). Code 200 en
// status "ok" als ELK onderdeel "ok" is, anders 503 en status "down". Het resultaat bevat alle
// onderdelen uit checks plus de sleutel "status"; checks zelf wordt niet gewijzigd. Lege checks geeft 200.
func AggregateReady(checks map[string]string) (int, ReadyBody) {
	body := ReadyBody{}
	status, code := "ok", 200
	for k, v := range checks {
		body[k] = v
		if v != "ok" {
			status, code = "down", 503
		}
	}
	body["status"] = status
	return code, body
}

// BuildStatus maakt het publieke statusoverzicht. Components = alle onderdelen uit checks plus "api": "ok"
// (de API antwoordt immers). Status "ok" als alle componenten "ok" zijn, anders "degraded". Version = version.
// Geen andere gegevens (nooit foutmeldingen, adressen of sleutels).
func BuildStatus(checks map[string]string, version string) StatusView {
	comps := map[string]string{}
	status := "ok"
	for k, v := range checks {
		comps[k] = v
		if v != "ok" {
			status = "degraded"
		}
	}
	comps["api"] = "ok"
	return StatusView{Status: status, Version: version, Components: comps}
}

// MergeOpenAPI voegt extra toe aan het OpenAPI-document base. extra is JSON {"paths":{...},"schemas":{...}}.
// Elke sleutel uit extra.paths komt in base.paths (bestaande paden blijven, bij gelijke sleutel wint extra);
// extra.schemas gaat naar base.components.schemas. Ontbrekende "paths", "components" of "schemas" in base
// worden aangemaakt. Ongeldige JSON in base of extra geeft een fout. Het resultaat is geldige JSON.
func MergeOpenAPI(base, extra []byte) ([]byte, error) {
	var doc map[string]any
	if err := json.Unmarshal(base, &doc); err != nil {
		return nil, err
	}
	var ex struct {
		Paths   map[string]any `json:"paths"`
		Schemas map[string]any `json:"schemas"`
	}
	if err := json.Unmarshal(extra, &ex); err != nil {
		return nil, err
	}
	if doc == nil {
		doc = map[string]any{}
	}
	paths, _ := doc["paths"].(map[string]any)
	if paths == nil {
		paths = map[string]any{}
		doc["paths"] = paths
	}
	for k, v := range ex.Paths {
		paths[k] = v
	}
	comps, _ := doc["components"].(map[string]any)
	if comps == nil {
		comps = map[string]any{}
		doc["components"] = comps
	}
	schemas, _ := comps["schemas"].(map[string]any)
	if schemas == nil {
		schemas = map[string]any{}
		comps["schemas"] = schemas
	}
	for k, v := range ex.Schemas {
		schemas[k] = v
	}
	return json.Marshal(doc)
}
