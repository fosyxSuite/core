package platform

import (
	"encoding/json"
	"strings"
	"testing"
)

// Elke operatie onder /api/ moet zijn vereiste rol(len) vermelden in "x-required-role"
// (lege lijst = publiek) en elke niet-publieke operatie moet "security" hebben.
func TestOpenAPIMarksRequiredRolePerEndpoint(t *testing.T) {
	var doc struct {
		Paths map[string]map[string]map[string]json.RawMessage `json:"paths"`
	}
	if err := json.Unmarshal(openAPIDoc, &doc); err != nil {
		t.Fatal(err)
	}
	want := map[string][]string{
		"POST /api/v1/auth/login":    {},
		"GET /api/v1/auth/me":        {"admin", "user"},
		"POST /api/v1/auth/logout":   {"admin", "user"},
		"POST /api/v1/auth/password": {"admin", "user"},
		"GET /api/v1/users":          {"admin"},
	}
	for key, roles := range want {
		parts := strings.SplitN(key, " ", 2)
		op, ok := doc.Paths[parts[1]][strings.ToLower(parts[0])]
		if !ok {
			t.Errorf("%s ontbreekt in OpenAPI", key)
			continue
		}
		var got []string
		if err := json.Unmarshal(op["x-required-role"], &got); err != nil || strings.Join(got, ",") != strings.Join(roles, ",") {
			t.Errorf("%s: x-required-role %s, wil %v", key, op["x-required-role"], roles)
		}
		if _, hasSec := op["security"]; hasSec != (len(roles) > 0) {
			t.Errorf("%s: security aanwezig=%v", key, hasSec)
		}
	}
}
