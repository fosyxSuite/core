package main

import (
	"encoding/json"
	"sort"
	"strconv"
	"strings"
)

// Hersteld: de stub panicte en brak elke test die de server opbouwt; het document wordt nu geldig OpenAPI 3.1.
// repairOpenAPI maakt het document geldig volgens het OpenAPI 3.1-schema.
// Decodeer doc naar map[string]any, repareer in aparte kleine hulpfuncties en geef json.Marshal terug:
// (1) $ref-doelen: elke lokale "$ref" moet oplosbaar zijn; ontbreekt het doel in components/schemas, voeg dan een
// minimaal schema {"type":"object"} toe of wijs de verwijzing naar een bestaand schema (bv. Fout). (2) operationId's
// uniek: bij een dubbele id voeg het volgnummer of methode+pad toe, sorteer paden eerst zodat het resultaat deterministisch
// is. (3) verplichte velden van 3.1: info.title en info.version niet leeg, elke response heeft een "description",
// elke operation heeft "responses", padparameters (in: path) hebben required: true. Draai daarna de tests
// TestOpenAPIValidatesAgainstOfficial31Schema, TestAllRefsInOpenAPIAreResolvable en TestOperationIDsAreUnique en los
// de overige meldingen van de schemavalidatie op in de bron (niet door de test af te zwakken).
// De route-contracttest (openapi_contract_test.go) blijft ongewijzigd en moet blijven slagen.
func repairOpenAPI(doc []byte) ([]byte, error) {
	var m map[string]any
	if err := json.Unmarshal(doc, &m); err != nil {
		return nil, err
	}
	if m == nil {
		m = map[string]any{}
	}
	repairInfo(m)
	repairTree(m)
	repairPaths(m)
	repairRefs(m)
	return json.Marshal(m)
}

// repairInfo vult openapi, info.title en info.version aan als die leeg zijn.
func repairInfo(doc map[string]any) {
	if v, _ := doc["openapi"].(string); !strings.HasPrefix(v, "3.1") {
		doc["openapi"] = "3.1.0"
	}
	info, _ := doc["info"].(map[string]any)
	if info == nil {
		info = map[string]any{}
		doc["info"] = info
	}
	if s, _ := info["title"].(string); strings.TrimSpace(s) == "" {
		info["title"] = "Fosyx Platform"
	}
	if s, _ := info["version"].(string); strings.TrimSpace(s) == "" {
		info["version"] = "0.1.0"
	}
}

// repairTree haalt ongeldige combinaties weg: example naast examples, en $ref met extra velden.
// Een Reference Object mag alleen $ref, summary en description hebben; anders blijft het concrete object.
func repairTree(v any) {
	switch t := v.(type) {
	case map[string]any:
		if exs, ok := t["examples"].(map[string]any); ok && len(exs) > 0 {
			delete(t, "example")
		}
		if _, ok := t["$ref"]; ok {
			for k := range t {
				if k != "$ref" && k != "summary" && k != "description" {
					delete(t, "$ref")
					break
				}
			}
		}
		for _, child := range t {
			repairTree(child)
		}
	case []any:
		for _, child := range t {
			repairTree(child)
		}
	}
}

// repairPaths loopt paden gesorteerd af en herstelt parameters, responses en operationId's.
func repairPaths(doc map[string]any) {
	paths, _ := doc["paths"].(map[string]any)
	if len(paths) == 0 {
		return
	}
	keys := make([]string, 0, len(paths))
	for k := range paths {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	seen := map[string]bool{}
	methods := []string{"delete", "get", "head", "options", "patch", "post", "put", "trace"}
	for _, path := range keys {
		item, _ := paths[path].(map[string]any)
		if item == nil {
			continue
		}
		repairPathParams(item)
		for _, method := range methods {
			op, _ := item[method].(map[string]any)
			if op == nil {
				continue
			}
			repairPathParams(op)
			repairResponses(op)
			op["operationId"] = uniqueOpID(op, method, path, seen)
		}
	}
}

// repairPathParams zet required: true op padparameters en geeft ze een schema als dat ontbreekt.
func repairPathParams(obj map[string]any) {
	params, _ := obj["parameters"].([]any)
	for _, p := range params {
		pm, _ := p.(map[string]any)
		if pm == nil || pm["in"] != "path" {
			continue
		}
		pm["required"] = true
		if pm["schema"] == nil && pm["content"] == nil {
			pm["schema"] = map[string]any{"type": "string"}
		}
	}
}

// repairResponses zorgt dat elke operatie minstens één respons heeft, elk met een description.
func repairResponses(op map[string]any) {
	responses, _ := op["responses"].(map[string]any)
	if responses == nil {
		responses = map[string]any{}
		op["responses"] = responses
	}
	if len(responses) == 0 {
		responses["200"] = map[string]any{"description": "OK"}
	}
	for code, rv := range responses {
		r, _ := rv.(map[string]any)
		if r == nil {
			continue
		}
		if s, _ := r["description"].(string); strings.TrimSpace(s) == "" {
			r["description"] = responseDescription(code)
		}
	}
}

// responseDescription geeft een korte tekst bij een statuscode.
func responseDescription(code string) string {
	switch code {
	case "200":
		return "OK"
	case "201":
		return "Aangemaakt"
	case "204":
		return "Geen inhoud"
	case "400":
		return "Ongeldige invoer"
	case "401":
		return "Niet ingelogd"
	case "403":
		return "Geen toegang"
	case "404":
		return "Niet gevonden"
	case "409":
		return "Conflict"
	case "429":
		return "Te veel verzoeken"
	case "503":
		return "Tijdelijk niet beschikbaar"
	default:
		return "Antwoord"
	}
}

// uniqueOpID houdt het bestaande operationId, of maakt methode+pad (+ volgnummer) als het leeg of dubbel is.
func uniqueOpID(op map[string]any, method, path string, seen map[string]bool) string {
	id, _ := op["operationId"].(string)
	if id == "" || seen[id] {
		base := methodPathID(method, path)
		id = base
		for n := 2; seen[id]; n++ {
			id = base + strconv.Itoa(n)
		}
	}
	seen[id] = true
	return id
}

// methodPathID maakt een operationId uit methode en pad, alleen letters en cijfers.
func methodPathID(method, path string) string {
	var b strings.Builder
	b.WriteString(method)
	for i := 0; i < len(path); i++ {
		c := path[i]
		if (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') {
			b.WriteByte(c)
		}
	}
	if b.Len() == 0 {
		return "operation"
	}
	return b.String()
}

// repairRefs maakt ontbrekende schema-doelen aan of wijst de verwijzing naar Fout.
func repairRefs(doc map[string]any) {
	schemas := schemaComponents(doc)
	if _, ok := schemas["Fout"]; !ok {
		schemas["Fout"] = map[string]any{"type": "object"}
	}
	var refs []string
	gatherRefs(doc, &refs)
	seen := map[string]bool{}
	for _, ref := range refs {
		if seen[ref] || pointerExists(doc, ref) {
			seen[ref] = true
			continue
		}
		seen[ref] = true
		if name, ok := schemaRefName(ref); ok && validSchemaName(name) {
			if _, exists := schemas[name]; !exists {
				schemas[name] = map[string]any{"type": "object"}
			}
			if pointerExists(doc, ref) {
				continue
			}
		}
		replaceRef(doc, ref, "#/components/schemas/Fout")
	}
}

// schemaComponents geeft components.schemas, en maakt die maps aan als ze ontbreken.
func schemaComponents(doc map[string]any) map[string]any {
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
	return schemas
}

// schemaRefName geeft de schemanaam van "#/components/schemas/Naam" (geen dieper pad).
func schemaRefName(ref string) (string, bool) {
	const prefix = "#/components/schemas/"
	if !strings.HasPrefix(ref, prefix) {
		return "", false
	}
	name := ref[len(prefix):]
	if strings.Contains(name, "/") {
		return "", false
	}
	return unescapeToken(name), true
}

// validSchemaName zegt of een componentnaam volgens OpenAPI 3.1 is toegestaan.
func validSchemaName(name string) bool {
	if name == "" {
		return false
	}
	for _, r := range name {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '.', r == '_', r == '-':
		default:
			return false
		}
	}
	return true
}

// pointerExists volgt een lokale JSON-pointer "#/a/b".
func pointerExists(doc map[string]any, ref string) bool {
	if !strings.HasPrefix(ref, "#/") {
		return false
	}
	var cur any = doc
	for _, part := range strings.Split(ref[2:], "/") {
		m, ok := cur.(map[string]any)
		if !ok {
			return false
		}
		if cur, ok = m[unescapeToken(part)]; !ok {
			return false
		}
	}
	return true
}

// unescapeToken zet ~1 en ~0 uit een JSON-pointer terug.
func unescapeToken(s string) string {
	s = strings.ReplaceAll(s, "~1", "/")
	return strings.ReplaceAll(s, "~0", "~")
}

// gatherRefs verzamelt alle "$ref"-waarden.
func gatherRefs(v any, out *[]string) {
	switch t := v.(type) {
	case map[string]any:
		for k, x := range t {
			if s, ok := x.(string); ok && k == "$ref" {
				*out = append(*out, s)
				continue
			}
			gatherRefs(x, out)
		}
	case []any:
		for _, x := range t {
			gatherRefs(x, out)
		}
	}
}

// replaceRef vervangt elke "$ref" die exact from is door to.
func replaceRef(v any, from, to string) {
	switch t := v.(type) {
	case map[string]any:
		if t["$ref"] == from {
			t["$ref"] = to
		}
		for _, c := range t {
			replaceRef(c, from, to)
		}
	case []any:
		for _, c := range t {
			replaceRef(c, from, to)
		}
	}
}
