package platform

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestNormalizeRoute(t *testing.T) {
	cases := []struct{ in, method, path string }{
		{"GET /api/v1/users/{id}", "GET", "/api/v1/users/{id}"},
		{"GET /{$}", "GET", "/"},
		{"GET /files/{rest...}", "GET", "/files/{rest}"},
		{"POST /api/v1/a/{id}/b/{n}", "POST", "/api/v1/a/{id}/b/{n}"},
		{"/plain", "", "/plain"},
	}
	for _, c := range cases {
		m, p := NormalizeRoute(c.in)
		if m != c.method || p != c.path {
			t.Errorf("%q: %q %q, wil %q %q", c.in, m, p, c.method, c.path)
		}
	}
}

func augmented(t *testing.T, base string, routes []OpenAPIRoute) map[string]any {
	t.Helper()
	out, err := AugmentOpenAPI([]byte(base), routes)
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	if err := json.Unmarshal(out, &m); err != nil {
		t.Fatalf("geen JSON: %v", err)
	}
	return m
}

func TestAugmentAddsComponentsAndInfo(t *testing.T) {
	m := augmented(t, `{"openapi":"3.0.0","info":{"title":"x","description":"Basis."}}`, nil)
	if !strings.HasPrefix(m["openapi"].(string), "3.1") {
		t.Errorf("openapi: %v", m["openapi"])
	}
	if !strings.Contains(m["info"].(map[string]any)["description"].(string), "https://docs.fosyx.org/platform") ||
		!strings.Contains(m["info"].(map[string]any)["description"].(string), "Basis.") {
		t.Errorf("info: %v", m["info"])
	}
	comps := m["components"].(map[string]any)
	bearer := comps["securitySchemes"].(map[string]any)["bearerAuth"].(map[string]any)
	if bearer["type"] != "http" || bearer["scheme"] != "bearer" {
		t.Errorf("bearer: %v", bearer)
	}
	schemas := comps["schemas"].(map[string]any)
	for _, n := range []string{"Fout", "Pagina"} {
		if schemas[n] == nil {
			t.Errorf("schema %s ontbreekt", n)
		}
	}
}

func TestAugmentAddsRoutesWithRolesAndSecurity(t *testing.T) {
	routes := []OpenAPIRoute{
		{Method: "GET", Path: "/api/v1/x/{id}", Roles: []string{"admin", "user"}},
		{Method: "POST", Path: "/api/v1/open"},
	}
	m := augmented(t, `{"openapi":"3.1.0","paths":{"/api/v1/open":{"post":{"summary":"Bestaand","x-required-role":[]}}}}`, routes)
	paths := m["paths"].(map[string]any)
	prot := paths["/api/v1/x/{id}"].(map[string]any)["get"].(map[string]any)
	if got := prot["x-roles"].([]any); len(got) != 2 || got[0] != "admin" || got[1] != "user" {
		t.Errorf("x-roles: %v", got)
	}
	if prot["security"] == nil || prot["parameters"] == nil {
		t.Errorf("security/parameters ontbreken: %v", prot)
	}
	open := paths["/api/v1/open"].(map[string]any)["post"].(map[string]any)
	if open["summary"] != "Bestaand" {
		t.Errorf("bestaande summary overschreven: %v", open["summary"])
	}
	if r := open["x-roles"].([]any); len(r) != 1 || r[0] != "publiek" {
		t.Errorf("publiek: %v", r)
	}
	if open["security"] != nil {
		t.Errorf("publieke route kreeg security")
	}
}

func TestAugmentInvalidJSONFails(t *testing.T) {
	if _, err := AugmentOpenAPI([]byte(`{`), nil); err == nil {
		t.Error("verwachtte een fout")
	}
}
