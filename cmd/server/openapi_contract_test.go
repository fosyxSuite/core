package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"fosyx-platform/features/auth"
	"fosyx-platform/platform"
)

var openAPIMethods = []string{"get", "post", "put", "patch", "delete"}

func fetchOpenAPI(t *testing.T) map[string]any {
	t.Helper()
	deps := platform.Deps{Now: time.Now, Auth: &platform.Auth{Secret: []byte("x"), Now: time.Now}}
	mux := newMux(deps, auth.NewMemStore())
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/openapi.json", nil))
	if rec.Code != 200 {
		t.Fatalf("GET /openapi.json zonder token: %d", rec.Code)
	}
	var doc map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &doc); err != nil {
		t.Fatalf("geen geldige JSON: %v", err)
	}
	return doc
}

func docOperations(doc map[string]any) map[string]map[string]any {
	ops := map[string]map[string]any{}
	for path, item := range doc["paths"].(map[string]any) {
		for _, m := range openAPIMethods {
			if op, ok := item.(map[string]any)[m]; ok {
				ops[strings.ToUpper(m)+" "+path] = op.(map[string]any)
			}
		}
	}
	return ops
}

func TestOpenAPIIs31WithBearerAndSharedSchemas(t *testing.T) {
	doc := fetchOpenAPI(t)
	if !strings.HasPrefix(doc["openapi"].(string), "3.1") {
		t.Errorf("openapi: %v", doc["openapi"])
	}
	if !strings.Contains(doc["info"].(map[string]any)["description"].(string), "https://docs.fosyx.org/platform") {
		t.Errorf("info mist de verwijzing naar docs.fosyx.org/platform")
	}
	comps := doc["components"].(map[string]any)
	b := comps["securitySchemes"].(map[string]any)["bearerAuth"].(map[string]any)
	if b["type"] != "http" || b["scheme"] != "bearer" {
		t.Errorf("bearer-schema: %v", b)
	}
	schemas := comps["schemas"].(map[string]any)
	for _, n := range []string{"Fout", "Pagina"} {
		if schemas[n] == nil {
			t.Errorf("schema %s ontbreekt", n)
		}
	}
}

func TestEveryOperationHasRolesAndProtectedOnesHaveSecurity(t *testing.T) {
	for key, op := range docOperations(fetchOpenAPI(t)) {
		roles, ok := op["x-roles"].([]any)
		if !ok || len(roles) == 0 {
			t.Errorf("%s: x-roles ontbreekt", key)
			continue
		}
		public := len(roles) == 1 && roles[0] == "publiek"
		if !public && op["security"] == nil {
			t.Errorf("%s: beveiligd maar zonder security", key)
		}
	}
}

func TestOpenAPIRolesOfKnownRoutes(t *testing.T) {
	ops := docOperations(fetchOpenAPI(t))
	want := map[string]string{
		"POST /api/v1/auth/login":           "publiek",
		"GET /health":                       "publiek",
		"GET /openapi.json":                 "publiek",
		"GET /api/v1/users":                 "admin",
		"GET /api/v1/databases/clusters":    "admin,user",
		"GET /api/v1/auth/me":               "admin,user",
		"GET /api/v1/gateway/apisix-config": "admin",
	}
	for key, w := range want {
		op, ok := ops[key]
		if !ok {
			t.Errorf("%s ontbreekt", key)
			continue
		}
		var got []string
		for _, r := range op["x-roles"].([]any) {
			got = append(got, r.(string))
		}
		if strings.Join(got, ",") != w {
			t.Errorf("%s: x-roles %v, wil %s", key, got, w)
		}
	}
}

// Contracttest: elke geregistreerde route staat in het document en omgekeerd.
func TestRouterAndOpenAPIContainTheSameRoutes(t *testing.T) {
	ops := docOperations(fetchOpenAPI(t))
	routes := map[string]bool{}
	for _, p := range routerPatterns() {
		m, path := platform.NormalizeRoute(p)
		routes[m+" "+path] = true
		if strings.Contains(path, "{$}") || strings.Contains(path, "...") {
			t.Errorf("pad niet genormaliseerd: %q", path)
		}
		if _, ok := ops[m+" "+path]; !ok {
			t.Errorf("route %q staat niet in openapi.json", p)
		}
	}
	for key := range ops {
		if !routes[key] {
			t.Errorf("%q staat in openapi.json maar niet in de router", key)
		}
	}
}

func TestEveryRouteHasAnEntryInRoleTable(t *testing.T) {
	roles := routeRoles()
	for _, p := range routerPatterns() {
		m, path := platform.NormalizeRoute(p)
		if _, ok := roles[m+" "+path]; !ok {
			t.Errorf("routeRoles mist %q", m+" "+path)
		}
	}
	for key := range roles {
		found := false
		for _, p := range routerPatterns() {
			m, path := platform.NormalizeRoute(p)
			if m+" "+path == key {
				found = true
			}
		}
		if !found {
			t.Errorf("routeRoles bevat onbekende route %q", key)
		}
	}
}
