package tenants

import (
	"encoding/json"
	"net/http"
	"testing"
)

func TestCreateTenant(t *testing.T) {
	env := newHTTPEnv(t)
	token := env.token("boss")
	response := env.do(http.MethodPost, "/api/v1/tenants", token,
		`{"name":"Test Tenant","slug":"test-tenant","domain":"test.example.com"}`)

	if response.Code != http.StatusCreated {
		t.Fatalf("verwacht HTTP 201, kreeg %d: %s", response.Code, response.Body.String())
	}

	var tenant TenantView
	if err := json.NewDecoder(response.Body).Decode(&tenant); err != nil {
		t.Fatalf("lees aangemaakte tenant: %v", err)
	}
	if tenant.Name != "Test Tenant" || tenant.Slug != "test-tenant" || tenant.Domain != "test.example.com" {
		t.Errorf("onverwachte tenant: %+v", tenant)
	}
}
