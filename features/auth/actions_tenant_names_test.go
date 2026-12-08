package auth

import (
	"context"
	"errors"
	"testing"

	"fosyx-platform/platform"
)

// Dezelfde gebruikersnaam mag in verschillende tenants bestaan (bv. 'admin' in default én acme).
func TestSameUsernameAllowedInOtherTenantButNotInSame(t *testing.T) {
	env := newEnv(t)
	ctx := context.Background()
	if _, err := CreateUser(ctx, env, adminOf(tenantA), createReq("admin", "a@example.com")); err != nil {
		t.Fatal(err)
	}
	if _, err := CreateUser(ctx, env, adminOf(tenantB), createReq("admin", "b@example.com")); err != nil {
		t.Errorf("andere tenant: %v", err)
	}
	if _, err := CreateUser(ctx, env, adminOf(tenantA), createReq("admin", "c@example.com")); !errors.Is(err, ErrConflict) {
		t.Errorf("zelfde tenant: %v", err)
	}
}

// Een platformadmin (tenant 0) maakt met X-Tenant een gebruiker in acme met dezelfde naam als zijn eigen account.
func TestPlatformAdminCreatesSameNameInHeaderTenant(t *testing.T) {
	env := newEnv(t)
	addUserIn(t, env, "admin", "root@example.com", 0, RoleAdmin)
	ctx := platform.WithTenant(context.Background(), platform.TenantContext{ID: tenantA, Slug: "acme", Source: platform.SourceHeader})
	v, err := CreateUser(ctx, env, adminOf(0), createReq("admin", "acme@example.com"))
	if err != nil {
		t.Fatal(err)
	}
	u, err := env.Store.GetUser(context.Background(), v.ID)
	if err != nil || u.TenantID != tenantA {
		t.Fatalf("tenant van nieuwe gebruiker: %+v %v", u, err)
	}
}

// Login zonder expliciete tenant kiest de platformgebruiker, niet de gelijknamige gebruiker van een andere tenant;
// login met de tenant van acme kiest de acme-gebruiker.
func TestLoginSameNameInTwoTenantsPicksRightOne(t *testing.T) {
	env := newEnv(t)
	addUserIn(t, env, "admin", "root@example.com", 0, RoleAdmin)
	acme := addUserIn(t, env, "admin", "acme@example.com", tenantA, RoleAdmin)
	in := LoginRequest{Body: LoginInput{Username: "admin", Password: "juist"}}

	def := platform.WithTenant(context.Background(), platform.TenantContext{ID: 1, Slug: "default", Source: platform.SourceDefault})
	res, err := Login(def, env, platform.Principal{}, in)
	if err != nil || res.TenantID != 0 {
		t.Errorf("default: %+v %v", res, err)
	}
	host := platform.WithTenant(context.Background(), platform.TenantContext{ID: tenantA, Slug: "acme", Source: platform.SourceHost})
	res, err = Login(host, env, platform.Principal{}, in)
	if err != nil || res.TenantID != acme.TenantID {
		t.Errorf("acme: %+v %v", res, err)
	}
}
