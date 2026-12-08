package main

import (
	"encoding/json"

	"fosyx-platform/features/audit"
	"fosyx-platform/features/auth"
	"fosyx-platform/features/dbclusters"
	"fosyx-platform/features/dbhealth"
	"fosyx-platform/features/dbinstall"
	"fosyx-platform/features/dbpct"
	"fosyx-platform/features/dbsizing"
	"fosyx-platform/features/edition"
	"fosyx-platform/features/gateway"
	"fosyx-platform/features/hostperms"
	"fosyx-platform/features/hosts"
	"fosyx-platform/features/hosttoken"
	"fosyx-platform/features/installs"
	"fosyx-platform/features/license"
	logsfeat "fosyx-platform/features/logs"
	"fosyx-platform/features/moddb"
	"fosyx-platform/features/modules"
	"fosyx-platform/features/monitoring"
	"fosyx-platform/features/operations"
	"fosyx-platform/features/outbox"
	"fosyx-platform/features/settings"
	"fosyx-platform/features/sqlconsole"
	"fosyx-platform/features/storage"
	"fosyx-platform/features/tenants"
	"fosyx-platform/platform"
)

func init() {
	edition.OpenAPIFinish = finishOpenAPI
}

// extraPatterns zijn routes die niet in een gegenereerde Routes-lijst staan (handmatig geregistreerd).
var extraPatterns = []string{
	"GET /{$}", "GET /health", "GET /openapi.json",
	"GET /healthz", "GET /readyz", "GET /metrics", "GET /api/v1/status",
	"GET /api/v1/gateway/apisix-config",
}

// routerPatterns geeft alle API-routepatronen die newMux koppelt: de Routes-lijst van elke feature plus extraPatterns.
func routerPatterns() []string {
	var all []string
	for _, r := range [][]string{
		audit.Routes, auth.Routes, dbclusters.Routes, dbhealth.Routes, dbinstall.Routes, dbpct.Routes,
		dbsizing.Routes, edition.Routes, gateway.Routes, hostperms.Routes, hosts.Routes, hosttoken.Routes, installs.Routes,
		license.Routes, logsfeat.Routes, moddb.Routes, modules.Routes, monitoring.Routes, operations.Routes, outbox.Routes,
		settings.Routes, sqlconsole.Routes, storage.Routes, tenants.Routes, extraPatterns,
	} {
		all = append(all, r...)
	}
	return all
}

// routeRoles geeft per route de toegestane rollen. Sleutel: "METHOD /pad" in OpenAPI-notatie (zoals
// platform.NormalizeRoute geeft, samengevoegd met één spatie, bv. "GET /api/v1/users/{id}"). Waarde: de rollen (bv.
// {"admin"} of {"admin","user"}); een lege of nil waarde betekent publiek. Er moet een sleutel zijn voor ELK patroon
// uit routerPatterns (ook de publieke, met nil). Rollen komen uit de Protect(...)-aanroepen in features/*/gen_routes.go
// (Protect zonder rollen = ingelogd, dus {"admin","user"}; geen Protect = publiek); de moddb-routes zijn alleen admin.
func routeRoles() map[string][]string {
	admin := []string{"admin"}
	both := []string{"admin", "user"}
	public := map[string]bool{
		"GET /": true, "GET /health": true, "GET /openapi.json": true,
		"GET /healthz": true, "GET /readyz": true, "GET /metrics": true, "GET /api/v1/status": true,
		"POST /api/v1/auth/login": true,
	}
	// Protect zonder rollen, of Protect(..., "admin", "user"): ingelogd als admin of user.
	loggedIn := map[string]bool{
		"GET /api/v1/auth/me":                              true,
		"POST /api/v1/auth/logout":                         true,
		"POST /api/v1/auth/password":                       true,
		"GET /api/v1/edition":                              true,
		"GET /api/v1/databases/clusters":                   true,
		"GET /api/v1/databases/clusters/{id}":              true,
		"GET /api/v1/databases/clusters/{id}/health":       true,
		"GET /api/v1/databases/clusters/{id}/health/trend": true,
		"GET /api/v1/modules":                              true,
		"GET /api/v1/modules/{naam}":                       true,
		"GET /api/v1/operations/{id}":                      true,
		"GET /api/v1/operations/{id}/logs":                 true,
	}
	out := make(map[string][]string, len(routerPatterns()))
	for _, p := range routerPatterns() {
		m, path := platform.NormalizeRoute(p)
		key := m + " " + path
		switch {
		case public[key]:
			out[key] = nil
		case loggedIn[key]:
			out[key] = both
		default:
			out[key] = admin
		}
	}
	return out
}

// openAPIRoutes zet routerPatterns en routeRoles om naar platform.OpenAPIRoute (genormaliseerd pad, dubbelen eruit).
func openAPIRoutes() []platform.OpenAPIRoute {
	roles := routeRoles()
	seen := map[string]bool{}
	var out []platform.OpenAPIRoute
	for _, p := range routerPatterns() {
		m, path := platform.NormalizeRoute(p)
		key := m + " " + path
		if seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, platform.OpenAPIRoute{Method: m, Path: path, Roles: roles[key]})
	}
	return out
}

// finishOpenAPI vult het samengevoegde OpenAPI-document aan met alle geregistreerde routes,
// met voorbeelden en foutantwoorden per endpoint, en repareert het daarna (repairOpenAPI).
func finishOpenAPI(doc []byte) ([]byte, error) {
	out, err := platform.AugmentOpenAPI(doc, openAPIRoutes())
	if err != nil {
		return nil, err
	}
	out, err = platform.AddOpenAPIExamples(out, openAPIRoutes())
	if err != nil {
		return nil, err
	}
	out, err = ensureFoutOnErrorResponses(out)
	if err != nil {
		return nil, err
	}
	return repairOpenAPI(out)
}

// ensureFoutOnErrorResponses zet op elke niet-2xx-respons schema Fout en een voorbeeld als die ontbreken.
func ensureFoutOnErrorResponses(doc []byte) ([]byte, error) {
	var m map[string]any
	if err := json.Unmarshal(doc, &m); err != nil {
		return nil, err
	}
	paths, _ := m["paths"].(map[string]any)
	for _, pv := range paths {
		item, _ := pv.(map[string]any)
		for _, method := range []string{"get", "post", "put", "patch", "delete"} {
			op, _ := item[method].(map[string]any)
			responses, _ := op["responses"].(map[string]any)
			for code, rv := range responses {
				if code == "" || code[0] == '2' {
					continue
				}
				r, _ := rv.(map[string]any)
				if r == nil {
					continue
				}
				content, _ := r["content"].(map[string]any)
				if content == nil {
					content = map[string]any{}
					r["content"] = content
				}
				aj, _ := content["application/json"].(map[string]any)
				if aj == nil {
					aj = map[string]any{}
					content["application/json"] = aj
				}
				schema, _ := aj["schema"].(map[string]any)
				if schema == nil || schema["$ref"] != "#/components/schemas/Fout" {
					aj["schema"] = map[string]any{"$ref": "#/components/schemas/Fout"}
				}
				if aj["example"] == nil && aj["examples"] == nil {
					aj["example"] = platform.ErrorExample(code)
				}
			}
		}
	}
	return json.Marshal(m)
}
