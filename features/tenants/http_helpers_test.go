package tenants

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"fosyx-platform/features/auth"
)

// tenantUserWithRole maakt via de admin-API een gebruiker en verhuist hem daarna naar tenant tenantID.
// De admin-API maakt gebruikers aan in de tenant van de admin (0); de verhuizing gaat via de opslag die de
// test deelt met de mux (storeOf).
func tenantUserWithRole(t *testing.T, e httpEnv, adminToken string, tenantID int64, name, role string) int64 {
	t.Helper()
	body := `{"username":"` + name + `","email":"` + name + `@example.com","password":"` + goodPW + `","role":"` + role + `"}`
	rec := e.do("POST", "/api/v1/users", adminToken, body)
	if rec.Code != 201 {
		t.Fatalf("user aanmaken: %d %s", rec.Code, rec.Body.String())
	}
	var v auth.UserView
	if err := json.Unmarshal(rec.Body.Bytes(), &v); err != nil {
		t.Fatal(err)
	}
	st := storeOf(e)
	ctx := context.Background()
	u, err := st.GetUser(ctx, v.ID)
	if err != nil {
		t.Fatal(err)
	}
	u.TenantID = tenantID
	if err := st.UpdateUser(ctx, &u); err != nil {
		t.Fatal(err)
	}
	return v.ID
}

func tenantUser(t *testing.T, e httpEnv, adminToken string, tenantID int64, name string) int64 {
	t.Helper()
	return tenantUserWithRole(t, e, adminToken, tenantID, name, "user")
}

var _ = strings.TrimSpace
