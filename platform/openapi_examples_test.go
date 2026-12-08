package platform

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
)

func TestErrorStatuses(t *testing.T) {
	admin := []string{"admin"}
	tests := []struct {
		name, method, path string
		roles              []string
		input              bool
		want               []string
	}{
		{"publiek zonder pad of invoer", "GET", "/openapi.json", nil, false, []string{"429"}},
		{"monitoring zonder limiet", "GET", "/health", nil, false, nil},
		{"login publiek met body", "POST", "/api/v1/auth/login", nil, true, []string{"400", "429"}},
		{"admin lijst met query", "GET", "/api/v1/users", admin, true, []string{"400", "401", "403", "429"}},
		{"admin get met id", "GET", "/api/v1/users/{id}", admin, false, []string{"401", "403", "404", "429"}},
		{"admin patch", "PATCH", "/api/v1/users/{id}", admin, true, []string{"400", "401", "403", "404", "409", "429"}},
		{"delete met id", "DELETE", "/api/v1/hosts/{id}", admin, false, []string{"401", "403", "404", "409", "429"}},
		{"licentie uitgeven", "POST", "/api/v1/licenses", admin, true, []string{"400", "401", "403", "409", "429", "503"}},
		{"readyz", "GET", "/readyz", nil, false, []string{"503"}},
	}
	for _, tc := range tests {
		got := ErrorStatuses(tc.method, tc.path, tc.roles, tc.input)
		if len(got) == 0 && len(tc.want) == 0 {
			continue
		}
		if !reflect.DeepEqual(got, tc.want) {
			t.Errorf("%s: %v, wil %v", tc.name, got, tc.want)
		}
	}
}

func TestIsListRoute(t *testing.T) {
	for _, p := range []string{"/api/v1/users", "/api/v1/tenants", "/api/v1/licenses", "/api/v1/audit/events",
		"/api/v1/databases/clusters", "/api/v1/modules", "/api/v1/operations/{id}/logs"} {
		if !IsListRoute("GET", p) {
			t.Errorf("GET %s hoort een lijst te zijn", p)
		}
	}
	if IsListRoute("POST", "/api/v1/users") || IsListRoute("GET", "/api/v1/hosts") || IsListRoute("GET", "/api/v1/users/{id}") {
		t.Error("geen lijst verwacht")
	}
}

func TestBodyExample(t *testing.T) {
	if ex, ok := BodyExample("POST", "/api/v1/auth/login"); !ok || ex["username"] == nil || ex["password"] == nil {
		t.Errorf("login: %v %v", ex, ok)
	}
	if _, ok := BodyExample("POST", "/api/v1/auth/logout"); ok {
		t.Error("logout heeft geen body")
	}
	if _, ok := BodyExample("GET", "/api/v1/users"); ok {
		t.Error("GET heeft geen body")
	}
}

func TestResponseAndErrorExamples(t *testing.T) {
	p, ok := ResponseExample("GET", "/api/v1/users").(map[string]any)
	if !ok || p["items"] == nil || p["total"] == nil || p["limit"] == nil || p["offset"] == nil {
		t.Errorf("pagina-voorbeeld: %v", p)
	}
	if ResponseExample("GET", "/nergens") == nil {
		t.Error("standaardvoorbeeld mag niet nil zijn")
	}
	for _, c := range []string{"400", "401", "403", "404", "409", "429", "503"} {
		if s, _ := ErrorExample(c)["error"].(string); s == "" {
			t.Errorf("fout %s zonder tekst", c)
		}
	}
	if ErrorExample("400")["fields"] == nil {
		t.Error("400 hoort fields te hebben")
	}
}

func TestAddOpenAPIExamples(t *testing.T) {
	base := `{"openapi":"3.1.0","paths":{
	 "/api/v1/users":{"get":{"parameters":[{"name":"limit","in":"query"}],"responses":{"200":{"description":"OK"},"401":{"description":"x"},"403":{"description":"x"}}}},
	 "/api/v1/hosts/{id}":{"delete":{"responses":{"204":{"description":"weg"}}}},
	 "/health":{"get":{"responses":{"200":{"description":"OK"},"401":{"description":"x"}}}}}}`
	routes := []OpenAPIRoute{
		{Method: "GET", Path: "/api/v1/users", Roles: []string{"admin"}},
		{Method: "DELETE", Path: "/api/v1/hosts/{id}", Roles: []string{"admin"}},
		{Method: "GET", Path: "/health"},
	}
	out, err := AddOpenAPIExamples([]byte(base), routes)
	if err != nil {
		t.Fatal(err)
	}
	var doc map[string]any
	if err := json.Unmarshal(out, &doc); err != nil {
		t.Fatal(err)
	}
	paths := doc["paths"].(map[string]any)
	resp := func(p, m, c string) map[string]any {
		r, _ := paths[p].(map[string]any)[m].(map[string]any)["responses"].(map[string]any)[c].(map[string]any)
		return r
	}
	s, _ := json.Marshal(resp("/api/v1/users", "get", "200"))
	if !strings.Contains(string(s), "#/components/schemas/Pagina") || !strings.Contains(string(s), `"example"`) {
		t.Errorf("lijst 200: %s", s)
	}
	s, _ = json.Marshal(resp("/api/v1/users", "get", "400"))
	if !strings.Contains(string(s), "#/components/schemas/Fout") || !strings.Contains(string(s), `"example"`) {
		t.Errorf("400: %s", s)
	}
	if resp("/health", "get", "401") != nil {
		t.Error("publiek endpoint mag geen 401 houden")
	}
	if resp("/api/v1/hosts/{id}", "delete", "404") == nil || resp("/api/v1/hosts/{id}", "delete", "204")["content"] != nil {
		t.Error("delete: 404 verwacht en 204 zonder content")
	}
	if _, err := AddOpenAPIExamples([]byte("{"), routes); err == nil {
		t.Error("ongeldige JSON moet een fout geven")
	}
}
