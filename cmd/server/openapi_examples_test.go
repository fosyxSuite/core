package main

import (
	"strings"
	"testing"

	"fosyx-platform/platform"
)

func hasExample(v any) bool {
	m, ok := v.(map[string]any)
	if !ok {
		return false
	}
	content, _ := m["content"].(map[string]any)
	for _, c := range content {
		cm, _ := c.(map[string]any)
		if cm["example"] != nil || cm["examples"] != nil {
			return true
		}
	}
	return false
}

func refOf(resp map[string]any) string {
	content, _ := resp["content"].(map[string]any)
	for _, c := range content {
		cm, _ := c.(map[string]any)
		if s, ok := cm["schema"].(map[string]any); ok {
			r, _ := s["$ref"].(string)
			return r
		}
	}
	return ""
}

func isPublicOp(op map[string]any) bool {
	roles, _ := op["x-roles"].([]any)
	return len(roles) == 1 && roles[0] == "publiek"
}

// Voorbeeldentest: elk endpoint heeft minstens één respons-voorbeeld.
func TestEveryOperationHasAResponseExample(t *testing.T) {
	for key, op := range docOperations(fetchOpenAPI(t)) {
		found := false
		for _, r := range op["responses"].(map[string]any) {
			if hasExample(r) {
				found = true
			}
		}
		if !found {
			t.Errorf("%s: geen voorbeeld in de responsen", key)
		}
	}
}

func TestErrorResponsesFollowTheRules(t *testing.T) {
	for key, op := range docOperations(fetchOpenAPI(t)) {
		resp := op["responses"].(map[string]any)
		path := key[strings.Index(key, " ")+1:]
		public := isPublicOp(op)
		if public && (resp["401"] != nil || resp["403"] != nil) {
			t.Errorf("%s: publiek endpoint met 401/403", key)
		}
		if !public && (resp["401"] == nil || resp["403"] == nil) {
			t.Errorf("%s: beveiligd zonder 401 en 403", key)
		}
		if !strings.Contains(path, "{") && resp["404"] != nil {
			t.Errorf("%s: 404 zonder padparameter", key)
		}
		for code, r := range resp {
			if code[0] == '2' {
				continue
			}
			rm := r.(map[string]any)
			if refOf(rm) != "#/components/schemas/Fout" || !hasExample(rm) {
				t.Errorf("%s: %s verwijst niet naar Fout met voorbeeld", key, code)
			}
		}
	}
}

func TestListEndpointsReferToPagina(t *testing.T) {
	n := 0
	for key, op := range docOperations(fetchOpenAPI(t)) {
		m := key[:strings.Index(key, " ")]
		path := key[strings.Index(key, " ")+1:]
		if !platform.IsListRoute(m, path) {
			continue
		}
		n++
		ok200, _ := op["responses"].(map[string]any)["200"].(map[string]any)
		if refOf(ok200) != "#/components/schemas/Pagina" {
			t.Errorf("%s: 200 verwijst niet naar Pagina", key)
		}
	}
	if n < 5 {
		t.Errorf("te weinig lijst-endpoints gevonden: %d", n)
	}
}

func TestRequestBodiesHaveExamples(t *testing.T) {
	ops := docOperations(fetchOpenAPI(t))
	for key, op := range ops {
		if rb, ok := op["requestBody"]; ok && !hasExample(rb) {
			t.Errorf("%s: requestBody zonder voorbeeld", key)
		}
	}
	for _, key := range []string{"POST /api/v1/auth/login", "POST /api/v1/users", "POST /api/v1/licenses", "POST /api/v1/hosts"} {
		if op, ok := ops[key]; !ok || op["requestBody"] == nil {
			t.Errorf("%s: requestBody ontbreekt", key)
		}
	}
}
