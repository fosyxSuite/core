package platform

import (
	"encoding/json"
	"strconv"
	"strings"
)

// OpenAPIRoute beschrijft één geregistreerde route voor het OpenAPI-document.
// Roles is de lijst toegestane rollen; leeg betekent publiek (geen login nodig).
type OpenAPIRoute struct {
	Method string   // HTTP-methode in hoofdletters, bv. "GET"
	Path   string   // OpenAPI-notatie, bv. "/api/v1/users/{id}"
	Roles  []string // bv. ["admin"], ["admin","user"], of leeg voor publiek
}

// NormalizeRoute zet een ServeMux-patroon ("GET /api/v1/users/{id}", "GET /{$}", "/x/{rest...}")
// om naar methode en OpenAPI-pad: "{$}" aan het eind wordt niets ("/{$}" wordt "/"), "{naam...}" wordt "{naam}".
func NormalizeRoute(pattern string) (method, path string) {
	pattern = strings.TrimSpace(pattern)
	path = pattern
	if i := strings.IndexByte(pattern, ' '); i >= 0 {
		method, path = pattern[:i], strings.TrimSpace(pattern[i+1:])
	}
	path = strings.TrimSuffix(path, "{$}")
	if path == "" {
		path = "/"
	}
	for {
		i := strings.Index(path, "...}")
		if i < 0 {
			break
		}
		path = path[:i] + path[i+3:]
	}
	return method, path
}

// AugmentOpenAPI vult het OpenAPI-document doc aan en geeft geldige JSON terug. Ongeldige JSON geeft een fout.
// Stappen: (1) ensureOpenAPIComponents(doc) op de ingelezen map. (2) Voor elke route in routes: ensureOperation(doc, route).
// (3) Doorloop daarna ALLE operaties (get, post, put, patch, delete) in paths die een route in routes hebben en zet
// "x-roles" (zie ensureOperation). Bestaande velden (summary, responses, x-required-role, voorbeelden) blijven ongemoeid.
// Het resultaat is json.Marshal van de map.
func AugmentOpenAPI(doc []byte, routes []OpenAPIRoute) ([]byte, error) {
	var m map[string]any
	if err := json.Unmarshal(doc, &m); err != nil {
		return nil, err
	}
	if m == nil {
		m = map[string]any{}
	}

	ensureOpenAPIComponents(m)
	for _, r := range routes {
		ensureOperation(m, r)
	}

	paths := oapiMap(m, "paths")
	byKey := make(map[string]OpenAPIRoute, len(routes))
	for _, r := range routes {
		byKey[strings.ToLower(r.Method)+" "+r.Path] = r
	}
	for path, pv := range paths {
		item, ok := pv.(map[string]any)
		if !ok {
			continue
		}
		for _, method := range []string{"get", "post", "put", "patch", "delete"} {
			op, ok := item[method].(map[string]any)
			if !ok {
				continue
			}
			r, ok := byKey[method+" "+path]
			if !ok {
				continue
			}
			if len(r.Roles) == 0 {
				op["x-roles"] = []any{"publiek"}
				continue
			}
			roles := make([]any, 0, len(r.Roles))
			for _, role := range r.Roles {
				roles = append(roles, role)
			}
			op["x-roles"] = roles
		}
	}

	return json.Marshal(m)
}

// ensureOpenAPIComponents zorgt dat doc bevat: (a) "openapi" begint met "3.1" (zet "3.1.0" als dat niet zo is);
// (b) info.description bevat de tekst "https://docs.fosyx.org/platform" (voeg toe aan een bestaande description, anders
// zet hem) en top-level externalDocs {"url": "https://docs.fosyx.org/platform"}; (c) components.securitySchemes.bearerAuth =
// {"type":"http","scheme":"bearer"} (laat een bestaande staan); (d) components.schemas.Fout = object met properties
// error (string, verplicht), code (string), fields (object met string-waarden); (e) components.schemas.Pagina = object
// met verplichte properties items (array), total, limit, offset (integers). Bestaande schema's (ook "Error") blijven.
// Ontbrekende "components", "schemas", "info" en "paths" maak je aan.
func ensureOpenAPIComponents(doc map[string]any) {
	const docsURL = "https://docs.fosyx.org/platform"

	if v, ok := doc["openapi"].(string); !ok || !strings.HasPrefix(v, "3.1") {
		doc["openapi"] = "3.1.0"
	}

	info := oapiMap(doc, "info")
	d, _ := info["description"].(string)
	if !strings.Contains(d, docsURL) {
		if d == "" {
			d = "Documentatie: " + docsURL
		} else {
			d += "\n\nDocumentatie: " + docsURL
		}
		info["description"] = d
	}

	doc["externalDocs"] = map[string]any{"url": docsURL}

	components := oapiMap(doc, "components")

	securitySchemes := oapiMap(components, "securitySchemes")
	if _, ok := securitySchemes["bearerAuth"]; !ok {
		securitySchemes["bearerAuth"] = map[string]any{"type": "http", "scheme": "bearer"}
	}

	schemas := oapiMap(components, "schemas")
	if _, ok := schemas["Fout"]; !ok {
		schemas["Fout"] = map[string]any{
			"type":     "object",
			"required": []string{"error"},
			"properties": map[string]any{
				"error": map[string]any{"type": "string"},
				"code":  map[string]any{"type": "string"},
				"fields": map[string]any{
					"type":                 "object",
					"additionalProperties": map[string]any{"type": "string"},
				},
			},
		}
	}
	if _, ok := schemas["Pagina"]; !ok {
		schemas["Pagina"] = map[string]any{
			"type":     "object",
			"required": []string{"items", "total", "limit", "offset"},
			"properties": map[string]any{
				"items":  map[string]any{"type": "array"},
				"total":  map[string]any{"type": "integer"},
				"limit":  map[string]any{"type": "integer"},
				"offset": map[string]any{"type": "integer"},
			},
		}
	}

	oapiMap(doc, "paths")
}

// oapiMap geeft m[key] als map terug; ontbreekt die of is hij geen map, dan maakt hij een nieuwe aan.
func oapiMap(m map[string]any, key string) map[string]any {
	if v, ok := m[key].(map[string]any); ok {
		return v
	}
	v := map[string]any{}
	m[key] = v
	return v
}

// ensureOperation zorgt voor doc.paths[route.Path][lower(route.Method)]. Bestaat de operatie al, houd hem en vul alleen aan;
// anders maak je hem met summary = route.Method+" "+route.Path, operationId (uniek, bv. methode+pad zonder tekens
// die geen letter of cijfer zijn, camelCase mag ook) en responses {"200": {"description": "OK"}}.
// Altijd: "x-roles" = route.Roles als lijst van strings, of ["publiek"] als Roles leeg is. Is Roles niet leeg:
// zet "security": [{"bearerAuth": []}] als er nog geen security is en voeg bij een nieuwe operatie responses 401
// en 403 {"description": ...} toe. Is Roles leeg: verwijder een eventueel "security" niet. Voor elke "{naam}" in het pad
// staat in "parameters" een {"name": naam, "in": "path", "required": true, "schema": {"type": "string"}} als die er nog niet is.
func ensureOperation(doc map[string]any, route OpenAPIRoute) {
	paths := oapiMap(doc, "paths")
	item := oapiMap(paths, route.Path)
	method := strings.ToLower(route.Method)

	op, ok := item[method].(map[string]any)
	if !ok {
		// Verzamel bestaande operationIds zodat de nieuwe uniek blijft.
		used := map[string]bool{}
		for _, pv := range paths {
			pm, _ := pv.(map[string]any)
			for _, ov := range pm {
				om, _ := ov.(map[string]any)
				if id, ok := om["operationId"].(string); ok {
					used[id] = true
				}
			}
		}
		// Basis-id: methode + pad, alleen letters en cijfers.
		var b strings.Builder
		b.WriteString(method)
		for i := 0; i < len(route.Path); i++ {
			c := route.Path[i]
			if (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') {
				b.WriteByte(c)
			}
		}
		base := b.String()
		id := base
		for n := 2; used[id]; n++ {
			id = base + strconv.Itoa(n)
		}

		responses := map[string]any{"200": map[string]any{"description": "OK"}}
		if len(route.Roles) > 0 {
			responses["401"] = map[string]any{"description": "Niet ingelogd"}
			responses["403"] = map[string]any{"description": "Geen toegang"}
		}
		op = map[string]any{
			"summary":     route.Method + " " + route.Path,
			"operationId": id,
			"responses":   responses,
		}
		item[method] = op
	}

	// x-roles
	if len(route.Roles) > 0 {
		roles := make([]any, 0, len(route.Roles))
		for _, r := range route.Roles {
			roles = append(roles, r)
		}
		op["x-roles"] = roles
		if _, has := op["security"]; !has {
			op["security"] = []any{map[string]any{"bearerAuth": []any{}}}
		}
	} else {
		op["x-roles"] = []any{"publiek"}
	}

	// Pad-parameters: alleen toevoegen als ze er nog niet zijn.
	params, _ := op["parameters"].([]any)
	for rest := route.Path; ; {
		i := strings.IndexByte(rest, '{')
		if i < 0 {
			break
		}
		j := strings.IndexByte(rest[i:], '}')
		if j < 0 {
			break
		}
		name := rest[i+1 : i+j]
		rest = rest[i+j+1:]

		found := false
		for _, p := range params {
			if pm, ok := p.(map[string]any); ok && pm["name"] == name && pm["in"] == "path" {
				found = true
				break
			}
		}
		if !found {
			params = append(params, map[string]any{
				"name":     name,
				"in":       "path",
				"required": true,
				"schema":   map[string]any{"type": "string"},
			})
		}
	}
	if len(params) > 0 {
		op["parameters"] = params
	}
}
