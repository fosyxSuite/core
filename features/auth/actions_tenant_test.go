package auth

import (
	"context"
	"errors"
	"testing"

	"fosyx-platform/platform"
)

const tenantA, tenantB int64 = 5, 6

func addUserIn(t *testing.T, env Env, name, email string, tenant int64, role string) User {
	t.Helper()
	u := User{Username: name, Email: email, PasswordHash: HashPassword("juist", []byte("salt1234")),
		Role: role, TenantID: tenant, CreatedAt: testNow}
	if err := env.Store.CreateUser(context.Background(), &u); err != nil {
		t.Fatal(err)
	}
	return u
}

func adminOf(tenant int64) platform.Principal {
	return platform.Principal{ID: 1, Username: "boss", Role: RoleAdmin, TenantID: tenant}
}

// De isolatietest: gebruikers van tenant A zijn niet zichtbaar voor tenant B (en andersom).
func TestTenantIsolationUsersOfAAreInvisibleForB(t *testing.T) {
	env := newEnv(t)
	ctx := context.Background()
	a1 := addUserIn(t, env, "a-admin", "a1@example.com", tenantA, RoleAdmin)
	a2 := addUserIn(t, env, "a-user", "a2@example.com", tenantA, RoleUser)
	b1 := addUserIn(t, env, "b-admin", "b1@example.com", tenantB, RoleAdmin)

	pageB, err := ListUsers(ctx, env, adminOf(tenantB), ListUsersRequest{})
	if err != nil || pageB.Total != 1 || len(pageB.Items) != 1 || pageB.Items[0].ID != b1.ID {
		t.Fatalf("B ziet: %+v %v", pageB, err)
	}
	pageA, err := ListUsers(ctx, env, adminOf(tenantA), ListUsersRequest{})
	if err != nil || pageA.Total != 2 {
		t.Fatalf("A ziet: %+v %v", pageA, err)
	}
	for _, id := range []int64{a1.ID, a2.ID} {
		if _, err := GetUser(ctx, env, adminOf(tenantB), GetUserRequest{ID: id}); !errors.Is(err, ErrNotFound) {
			t.Errorf("B krijgt gebruiker %d van A: %v", id, err)
		}
	}
	if _, err := GetUser(ctx, env, adminOf(tenantA), GetUserRequest{ID: b1.ID}); !errors.Is(err, ErrNotFound) {
		t.Errorf("A krijgt gebruiker van B: %v", err)
	}
}

func TestListUsersRoleFilterStaysInsideTenant(t *testing.T) {
	env := newEnv(t)
	addUserIn(t, env, "a-admin", "a1@example.com", tenantA, RoleAdmin)
	addUserIn(t, env, "b-admin", "b1@example.com", tenantB, RoleAdmin)
	page, err := ListUsers(context.Background(), env, adminOf(tenantA), ListUsersRequest{Role: RoleAdmin})
	if err != nil || page.Total != 1 || page.Items[0].Username != "a-admin" {
		t.Errorf("rolfilter: %+v %v", page, err)
	}
}

func TestUpdateAndDeleteOtherTenantUserIsNotFound(t *testing.T) {
	env := newEnv(t)
	ctx := context.Background()
	addUserIn(t, env, "b-admin", "b1@example.com", tenantB, RoleAdmin)
	a := addUserIn(t, env, "a-user", "a2@example.com", tenantA, RoleUser)
	active := false
	if _, err := UpdateUser(ctx, env, adminOf(tenantB), UpdateUserRequest{ID: a.ID, Body: UpdateUserInput{Active: &active}}); !errors.Is(err, ErrNotFound) {
		t.Errorf("update: %v", err)
	}
	if err := DeleteUser(ctx, env, adminOf(tenantB), DeleteUserRequest{ID: a.ID}); !errors.Is(err, ErrNotFound) {
		t.Errorf("delete: %v", err)
	}
}

func TestSameEmailAllowedInOtherTenantButNotInSame(t *testing.T) {
	env := newEnv(t)
	ctx := context.Background()
	if _, err := CreateUser(ctx, env, adminOf(tenantA), createReq("jan-a", "jan@example.com")); err != nil {
		t.Fatal(err)
	}
	if _, err := CreateUser(ctx, env, adminOf(tenantB), createReq("jan-b", "jan@example.com")); err != nil {
		t.Errorf("andere tenant: %v", err)
	}
	if _, err := CreateUser(ctx, env, adminOf(tenantA), createReq("piet-a", "jan@example.com")); !errors.Is(err, ErrConflict) {
		t.Errorf("zelfde tenant: %v", err)
	}
}

func TestHeaderOverrideScopesToChosenTenant(t *testing.T) {
	env := newEnv(t)
	addUserIn(t, env, "a-admin", "a1@example.com", tenantA, RoleAdmin)
	addUserIn(t, env, "b-admin", "b1@example.com", tenantB, RoleAdmin)
	ctx := platform.WithTenant(context.Background(), platform.TenantContext{ID: tenantB, Slug: "b", Source: platform.SourceHeader})
	page, err := ListUsers(ctx, env, adminOf(tenantA), ListUsersRequest{})
	if err != nil || page.Total != 1 || page.Items[0].Username != "b-admin" {
		t.Errorf("override: %+v %v", page, err)
	}
}

func TestLoginWithExplicitTenantOnlyFindsUsersOfThatTenant(t *testing.T) {
	env := newEnv(t)
	addUserIn(t, env, "a-user", "a@example.com", tenantA, RoleUser)
	b := addUserIn(t, env, "b-user", "b@example.com", tenantB, RoleUser)
	ctxB := platform.WithTenant(context.Background(), platform.TenantContext{ID: tenantB, Slug: "b", Source: platform.SourceHost})
	req := func(name string) LoginRequest {
		return LoginRequest{Body: LoginInput{Username: name, Password: "juist"}}
	}

	res, err := Login(ctxB, env, platform.Principal{}, req("b-user"))
	if err != nil || res.TenantID != b.TenantID || res.Token == "" {
		t.Fatalf("login B: %+v %v", res, err)
	}
	if p := principalFor(t, env, res.Token); p.TenantID != tenantB {
		t.Errorf("sessie tenant: %d", p.TenantID)
	}
	if _, err := Login(ctxB, env, platform.Principal{}, req("a-user")); !errors.Is(err, ErrInvalidCredentials) {
		t.Errorf("gebruiker van A via host van B: %v", err)
	}
}

func TestLoginWithoutExplicitTenantKeepsGlobalLookup(t *testing.T) {
	env := newEnv(t)
	addUserIn(t, env, "a-user", "a@example.com", tenantA, RoleUser)
	ctx := platform.WithTenant(context.Background(), platform.TenantContext{ID: 1, Slug: "default", Source: platform.SourceDefault})
	res, err := Login(ctx, env, platform.Principal{}, LoginRequest{Body: LoginInput{Username: "a-user", Password: "juist"}})
	if err != nil || res.TenantID != tenantA {
		t.Errorf("globaal: %+v %v", res, err)
	}
}
