package platform

import (
	"encoding/json"
	"sort"
	"strings"
)

// Voorbeelden en foutantwoorden voor het OpenAPI-document (story #3840).
// Alle functies hieronder zijn stubs voor de bouwer; zie de doc per functie.

// ErrorStatuses geeft de HTTP-foutcodes (als tekst, oplopend gesorteerd, bv. ["400","401","403","404","429"]) die bij de
// route horen. roles is leeg bij een publiek endpoint; hasInput is waar als de operatie een requestBody of query-parameters
// heeft. Regels: (a) roles niet leeg: "401" en "403"; roles leeg: nooit 401 of 403. (b) "404" alleen als path een "{" bevat.
// (c) "400" als hasInput. (d) "409" als method POST, PUT, PATCH of DELETE is, én (hasInput of path bevat "{"), én path begint
// niet met "/api/v1/auth/". (e) "429" altijd, behalve voor de monitoringroutes /health, /healthz, /readyz en /metrics.
// (f) "503" voor GET /readyz, POST /api/v1/licenses, POST /api/v1/logs, GET /api/v1/logs, POST /api/v1/edition/activate en
// POST /api/v1/modules/{naam}/install. Geen andere codes.
func ErrorStatuses(method, path string, roles []string, hasInput bool) []string {
	codes := map[string]bool{}

	if len(roles) > 0 {
		codes["401"] = true
		codes["403"] = true
	}
	if strings.Contains(path, "{") {
		codes["404"] = true
	}
	if hasInput {
		codes["400"] = true
	}
	writeMethod := method == "POST" || method == "PUT" || method == "PATCH" || method == "DELETE"
	if writeMethod && (hasInput || strings.Contains(path, "{")) && !strings.HasPrefix(path, "/api/v1/auth/") {
		codes["409"] = true
	}
	switch path {
	case "/health", "/healthz", "/readyz", "/metrics":
	default:
		codes["429"] = true
	}
	is503 := (method == "GET" && (path == "/readyz" || path == "/api/v1/logs")) ||
		(method == "POST" && (path == "/api/v1/licenses" ||
			path == "/api/v1/logs" ||
			path == "/api/v1/edition/activate" ||
			(strings.HasPrefix(path, "/api/v1/modules/") && strings.HasSuffix(path, "/install"))))
	if is503 {
		codes["503"] = true
	}

	var out []string
	for _, c := range []string{"400", "401", "403", "404", "409", "429", "503"} {
		if codes[c] {
			out = append(out, c)
		}
	}
	return out
}

// IsListRoute geeft waar voor de lijst-endpoints met pagina-antwoord (schema Pagina): GET /api/v1/users, /api/v1/tenants,
// /api/v1/licenses, /api/v1/audit/events, /api/v1/databases/clusters, /api/v1/modules en /api/v1/operations/{id}/logs.
// Alle andere routes (ook lijsten die een kale array teruggeven) geven onwaar.
func IsListRoute(method, path string) bool {
	if method != "GET" {
		return false
	}
	switch path {
	case "/api/v1/users", "/api/v1/tenants", "/api/v1/licenses", "/api/v1/audit/events", "/api/v1/databases/clusters", "/api/v1/modules":
		return true
	}
	// Verwacht: "", "api", "v1", "operations", {id}, "logs"
	parts := strings.Split(path, "/")
	return len(parts) == 6 &&
		parts[1] == "api" &&
		parts[2] == "v1" &&
		parts[3] == "operations" &&
		parts[4] != "" &&
		parts[5] == "logs"
}

// BodyExample geeft een realistisch JSON-requestvoorbeeld (map) voor routes met een body, en true; anders nil en false.
// Routes (lees de invoertypen in features/<key>/types.go voor de veldnamen): POST /api/v1/auth/login, POST /api/v1/auth/password,
// POST en PATCH users, POST /api/v1/tenants, PATCH /api/v1/tenants/{id}, POST /api/v1/audit/events, POST /api/v1/licenses,
// POST /api/v1/hosts, POST /api/v1/hosts/{id}/templates/download, POST /api/v1/hosts/{id}/permissions/fix,
// POST /api/v1/hosts/{id}/containers/{vmid}/exec, POST /api/v1/logs, POST /api/v1/edition/activate, POST /api/v1/gateway/apps,
// POST /api/v1/modules/{naam}/install, POST /api/v1/databases/clusters, POST /api/v1/databases/clusters/{id}/databases,
// POST /api/v1/databases/sizing/proposal, POST /api/v1/databases/sqlconsole/sessions en
// POST /api/v1/databases/sqlconsole/sessions/{id}/query. Gebruik geen echte geheimen: "voorbeeld"-waarden.
func BodyExample(method, path string) (map[string]any, bool) {
	routes := []struct {
		method, pattern string
		body            map[string]any
	}{
		{"POST", "/api/v1/auth/login", map[string]any{"username": "voorbeeld", "password": "voorbeeld"}},
		{"POST", "/api/v1/auth/password", map[string]any{"current_password": "voorbeeld", "new_password": "voorbeeld"}},
		{"POST", "/api/v1/users", map[string]any{"username": "voorbeeld", "email": "voorbeeld@example.com", "password": "voorbeeld", "role": "user"}},
		{"PATCH", "/api/v1/users/{id}", map[string]any{"email": "voorbeeld@example.com", "role": "user", "active": true}},
		{"POST", "/api/v1/tenants", map[string]any{"name": "Voorbeeld", "slug": "voorbeeld", "domain": "voorbeeld.example.com"}},
		{"PATCH", "/api/v1/tenants/{id}", map[string]any{"name": "Voorbeeld", "domain": "voorbeeld.example.com"}},
		{"POST", "/api/v1/audit/events", map[string]any{"action": "voorbeeld", "entity": "voorbeeld", "entity_id": "1", "detail": "voorbeeld"}},
		{"POST", "/api/v1/licenses", map[string]any{"customer": "Voorbeeld", "expires_at": "2027-12-31T00:00:00Z", "max_nodes": 3}},
		{"POST", "/api/v1/hosts", map[string]any{"naam": "pve1", "adres": "10.0.0.2:8006", "token_id": "voorbeeld", "token_secret": "voorbeeld"}},
		{"POST", "/api/v1/hosts/{id}/templates/download", map[string]any{"template": "voorbeeld", "storage": "local"}},
		{"POST", "/api/v1/hosts/{id}/permissions/fix", map[string]any{"wachtwoord": "voorbeeld"}},
		{"POST", "/api/v1/hosts/{id}/containers/{vmid}/exec", map[string]any{"program": "ls", "args": []string{"-l", "/opt"}}},
		{"POST", "/api/v1/logs", map[string]any{"tenant_id": "1", "time": "2026-12-08T10:00:00Z", "source": "voorbeeld", "text": "voorbeeld"}},
		{"POST", "/api/v1/edition/activate", map[string]any{"key": "voorbeeld"}},
		{"POST", "/api/v1/gateway/apps", map[string]any{"name": "voorbeeld", "upstream": "http://10.0.0.5:8080", "version": "1.0.0"}},
		{"POST", "/api/v1/modules/{naam}/install", map[string]any{"host": 1, "versie": "1.2.0"}},
		{"POST", "/api/v1/databases/clusters", map[string]any{
			"host": 1, "naam": "voorbeeld", "nodes": 3, "version": "2025.1", "idempotency_key": "voorbeeld",
			"storage": "local-lvm", "bridge": "vmbr0", "gateway": "10.0.0.1", "ips": []string{"10.0.0.5/24"},
			"vcpu": 2, "memory_mb": 4096, "disk_gb": 20, "database": "voorbeeld", "user": "voorbeeld", "base_vmid": 0,
		}},
		{"POST", "/api/v1/databases/clusters/{id}/databases", map[string]any{"database": "voorbeeld", "user": "voorbeeld"}},
		{"POST", "/api/v1/databases/sizing/proposal", map[string]any{
			"nodes": 3, "mode": "static",
			"resources": map[string]any{"vcpu": 2, "memoryMb": 4096, "diskGb": 20},
			"storage":   "local-lvm",
			"network":   map[string]any{"bridge": "vmbr0", "mode": "static", "ips": []string{"10.0.0.5/24"}, "gateway": "10.0.0.1"},
			"policy":    map[string]any{"reserveCores": 1, "reserveMemoryGb": 2},
			"host":      1,
		}},
		{"POST", "/api/v1/databases/sqlconsole/sessions", map[string]any{"cluster_id": 1, "database": "voorbeeld", "user": "voorbeeld"}},
		{"POST", "/api/v1/databases/sqlconsole/sessions/{id}/query", map[string]any{"sql": "SELECT 1", "limit": 100, "timeout_seconds": 10}},
	}
	for _, r := range routes {
		if r.method == method && bodyPathMatch(r.pattern, path) {
			return r.body, true
		}
	}
	return nil, false
}

// bodyPathMatch zegt of path bij pattern past; een {...}-segment past op elk niet-leeg segment.
func bodyPathMatch(pattern, path string) bool {
	ps := strings.Split(pattern, "/")
	xs := strings.Split(path, "/")
	if len(ps) != len(xs) {
		return false
	}
	for i := range ps {
		if strings.HasPrefix(ps[i], "{") && strings.HasSuffix(ps[i], "}") {
			if xs[i] == "" {
				return false
			}
			continue
		}
		if ps[i] != xs[i] {
			return false
		}
	}
	return true
}

// ResponseExample geeft een voorbeeld van het succesantwoord (altijd een niet-nil waarde). Voor IsListRoute: een Pagina
// {"items":[{...één realistisch item...}],"total":1,"limit":50,"offset":0}. Voor GET /health en /healthz {"status":"ok"}.
// Voor routes met een bekend resultaattype (login: {"token","expires_in","role"}, me, users, licenses, hosts, ...) een
// passend object; anders {"ok": true}. Nooit een geheim.
func ResponseExample(method, path string) any {
	if IsListRoute(method, path) {
		var item map[string]any
		switch path {
		case "/api/v1/users":
			item = map[string]any{"id": 1, "username": "voorbeeld", "email": "voorbeeld@example.com", "role": "user", "active": true}
		case "/api/v1/tenants":
			item = map[string]any{"id": 1, "name": "Voorbeeld", "slug": "voorbeeld", "domain": "voorbeeld.example.com"}
		case "/api/v1/licenses":
			item = map[string]any{"id": 1, "customer": "Voorbeeld", "expires_at": "2027-12-31T00:00:00Z", "max_nodes": 3}
		case "/api/v1/audit/events":
			item = map[string]any{"id": 1, "action": "voorbeeld", "entity": "voorbeeld", "entity_id": "1", "created_at": "2026-12-08T10:00:00Z"}
		case "/api/v1/databases/clusters":
			item = map[string]any{"id": 1, "naam": "voorbeeld", "nodes": 3, "version": "2025.1"}
		case "/api/v1/modules":
			item = map[string]any{"naam": "voorbeeld", "versie": "1.2.0"}
		default:
			item = map[string]any{"time": "2026-12-08T10:00:00Z", "source": "voorbeeld", "text": "voorbeeld"}
		}
		return map[string]any{"items": []any{item}, "total": 1, "limit": 50, "offset": 0}
	}

	switch {
	case path == "/health" || path == "/healthz":
		return map[string]any{"status": "ok"}
	case path == "/readyz":
		return map[string]any{"status": "ok", "api": "ok", "redis": "ok", "bus": "ok"}
	case path == "/api/v1/status":
		return map[string]any{"status": "ok", "version": "1.0.0", "components": map[string]string{"api": "ok", "redis": "ok", "bus": "ok"}}
	case method == "POST" && path == "/api/v1/auth/login":
		return map[string]any{"token": "voorbeeld-token", "expires_in": 3600, "role": "user"}
	case strings.HasSuffix(path, "/me"):
		return map[string]any{"id": 1, "username": "voorbeeld", "email": "voorbeeld@example.com", "role": "user"}
	case strings.HasPrefix(path, "/api/v1/users"):
		return map[string]any{"id": 1, "username": "voorbeeld", "email": "voorbeeld@example.com", "role": "user", "active": true}
	case strings.HasPrefix(path, "/api/v1/tenants"):
		return map[string]any{"id": 1, "name": "Voorbeeld", "slug": "voorbeeld", "domain": "voorbeeld.example.com"}
	case strings.HasPrefix(path, "/api/v1/licenses"):
		return map[string]any{"id": 1, "customer": "Voorbeeld", "expires_at": "2027-12-31T00:00:00Z", "max_nodes": 3}
	case strings.HasPrefix(path, "/api/v1/hosts"):
		return map[string]any{"id": 1, "naam": "pve1", "adres": "10.0.0.2:8006"}
	default:
		return map[string]any{"ok": true}
	}
}

// ErrorExample geeft een Fout-voorbeeld {"error": tekst} voor een statuscode ("400" "validation failed" (met "fields":
// {"name":"is required"}), "401" "unauthorized", "403" "forbidden", "404" "not found", "409" "conflict",
// "429" "too many requests", "503" "service unavailable"). Andere codes: {"error": "error"}.
func ErrorExample(status string) map[string]any {
	switch status {
	case "400":
		return map[string]any{
			"error":  "validation failed",
			"fields": map[string]any{"name": "is required"},
		}
	case "401":
		return map[string]any{"error": "unauthorized"}
	case "403":
		return map[string]any{"error": "forbidden"}
	case "404":
		return map[string]any{"error": "not found"}
	case "409":
		return map[string]any{"error": "conflict"}
	case "429":
		return map[string]any{"error": "too many requests"}
	case "503":
		return map[string]any{"error": "service unavailable"}
	default:
		return map[string]any{"error": "error"}
	}
}

// AddOpenAPIExamples vult doc (JSON) aan en geeft geldige JSON terug; ongeldige JSON geeft een fout. Voor elke route in
// routes met een operatie in paths: (1) hasInput = requestBody aanwezig of een parameter met in=query. Staat BodyExample
// voor de route en is er nog geen requestBody: zet requestBody {"required":true,"content":{"application/json":{"schema":
// {"type":"object"},"example":<voorbeeld>}}}. Bestaat requestBody al zonder example: voeg example toe aan de eerste
// content (bij BodyExample; anders niets). (2) Doe ErrorStatuses(route.Method, route.Path, route.Roles, hasInput): verwijder
// uit responses de codes 401, 403, 404 die daar niet in staan; zet voor elke code in de lijst een response (behoud een
// bestaande description, anders een korte Nederlandse) met content application/json: schema {"$ref":
// "#/components/schemas/Fout"} en example ErrorExample(code). (3) Succesantwoord: de eerste 2xx-code in responses (anders
// "200"; maak hem aan met description "OK"). Is die niet "204": zet content application/json example =
// ResponseExample(...) als er nog geen example is; is IsListRoute: schema {"$ref": "#/components/schemas/Pagina"}, anders
// een bestaand schema laten staan en anders {} . Bij 204 geen content. Bestaande velden blijven ongemoeid.
func AddOpenAPIExamples(doc []byte, routes []OpenAPIRoute) ([]byte, error) {
	var m map[string]any
	if err := json.Unmarshal(doc, &m); err != nil {
		return nil, err
	}
	if m == nil {
		m = map[string]any{}
	}

	sortedKeys := func(mp map[string]any) []string {
		keys := make([]string, 0, len(mp))
		for k := range mp {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		return keys
	}

	descriptions := map[string]string{
		"400": "Ongeldige invoer",
		"401": "Niet ingelogd",
		"403": "Geen toegang",
		"404": "Niet gevonden",
		"409": "Conflict",
		"429": "Te veel verzoeken",
		"503": "Tijdelijk niet beschikbaar",
	}

	paths, _ := m["paths"].(map[string]any)
	for _, route := range routes {
		item, _ := paths[route.Path].(map[string]any)
		op, ok := item[strings.ToLower(route.Method)].(map[string]any)
		if !ok {
			continue
		}

		// (1) Invoervoorbeeld.
		if ex, ok := BodyExample(route.Method, route.Path); ok {
			rb, has := op["requestBody"].(map[string]any)
			if !has {
				op["requestBody"] = map[string]any{
					"required": true,
					"content": map[string]any{
						"application/json": map[string]any{
							"schema":  map[string]any{"type": "object"},
							"example": ex,
						},
					},
				}
			} else if content, ok := rb["content"].(map[string]any); ok {
				keys := sortedKeys(content)
				if len(keys) > 0 {
					if c, ok := content[keys[0]].(map[string]any); ok {
						if _, has := c["example"]; !has {
							c["example"] = ex
						}
					}
				}
			}
		}

		hasInput := false
		if _, ok := op["requestBody"]; ok {
			hasInput = true
		}
		params, _ := op["parameters"].([]any)
		for _, p := range params {
			if pm, ok := p.(map[string]any); ok && pm["in"] == "query" {
				hasInput = true
			}
		}

		// (2) Foutantwoorden.
		codes := ErrorStatuses(route.Method, route.Path, route.Roles, hasInput)
		want := map[string]bool{}
		for _, c := range codes {
			want[c] = true
		}
		responses, _ := op["responses"].(map[string]any)
		if responses == nil {
			responses = map[string]any{}
			op["responses"] = responses
		}
		for _, c := range []string{"401", "403", "404"} {
			if !want[c] {
				delete(responses, c)
			}
		}
		for _, c := range codes {
			r, _ := responses[c].(map[string]any)
			if r == nil {
				r = map[string]any{}
			}
			if d, _ := r["description"].(string); d == "" {
				r["description"] = descriptions[c]
			}
			r["content"] = map[string]any{
				"application/json": map[string]any{
					"schema":  map[string]any{"$ref": "#/components/schemas/Fout"},
					"example": ErrorExample(c),
				},
			}
			responses[c] = r
		}

		// (3) Succesantwoord.
		succ := ""
		for _, k := range sortedKeys(responses) {
			if strings.HasPrefix(k, "2") {
				succ = k
				break
			}
		}
		if succ == "" {
			succ = "200"
			responses[succ] = map[string]any{"description": "OK"}
		}
		if succ != "204" {
			sr, _ := responses[succ].(map[string]any)
			if sr == nil {
				sr = map[string]any{}
				responses[succ] = sr
			}
			content, _ := sr["content"].(map[string]any)
			if content == nil {
				content = map[string]any{}
				sr["content"] = content
			}
			aj, _ := content["application/json"].(map[string]any)
			if aj == nil {
				aj = map[string]any{}
				content["application/json"] = aj
			}
			if _, has := aj["example"]; !has {
				aj["example"] = ResponseExample(route.Method, route.Path)
			}
			if IsListRoute(route.Method, route.Path) {
				aj["schema"] = map[string]any{"$ref": "#/components/schemas/Pagina"}
			} else if _, has := aj["schema"]; !has {
				aj["schema"] = map[string]any{}
			}
		}
	}

	return json.Marshal(m)
}
