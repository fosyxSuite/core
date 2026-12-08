package tenants

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"fosyx-platform/features/auth"
	"fosyx-platform/platform"
)

var testNow = time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)

var platformAdmin = platform.Principal{ID: 1, Username: "boss", Role: "admin", TenantID: 0}

func create(t *testing.T, env Env, slug, domain string) TenantView {
	t.Helper()
	v, err := CreateTenant(context.Background(), env, platformAdmin, CreateTenantRequest{
		Body: CreateTenantInput{Name: "Acme", Slug: slug, Domain: domain}})
	if err != nil {
		t.Fatalf("create %s: %v", slug, err)
	}
	return v
}

func TestCreateTenantReturnsActiveView(t *testing.T) {
	env := NewTestEnv(testNow)
	v := create(t, env, "acme", "acme.example.com")
	if v.ID == 0 || v.Slug != "acme" || v.Status != "active" || v.Domain != "acme.example.com" || !v.CreatedAt.Equal(testNow) {
		t.Errorf("view: %+v", v)
	}
}

func TestCreateTenantInvalidSlugNamesSlug(t *testing.T) {
	env := NewTestEnv(testNow)
	_, err := CreateTenant(context.Background(), env, platformAdmin, CreateTenantRequest{
		Body: CreateTenantInput{Name: "Acme", Slug: "Acme!"}})
	if !errors.Is(err, ErrValidation) || !strings.Contains(err.Error(), "slug") {
		t.Fatalf("verwacht validatiefout over slug, kreeg %v", err)
	}
}

func TestCreateTenantDuplicateSlugOrDomainIsConflict(t *testing.T) {
	env := NewTestEnv(testNow)
	create(t, env, "acme", "acme.example.com")
	ctx := context.Background()
	_, err := CreateTenant(ctx, env, platformAdmin, CreateTenantRequest{Body: CreateTenantInput{Name: "X", Slug: "acme"}})
	if !errors.Is(err, ErrConflict) {
		t.Errorf("dubbele slug: %v", err)
	}
	_, err = CreateTenant(ctx, env, platformAdmin, CreateTenantRequest{Body: CreateTenantInput{Name: "X", Slug: "other", Domain: "Acme.Example.com"}})
	if !errors.Is(err, ErrConflict) {
		t.Errorf("dubbel domein: %v", err)
	}
}

func TestSeveralTenantsWithoutDomainAreAllowed(t *testing.T) {
	env := NewTestEnv(testNow)
	create(t, env, "one", "")
	create(t, env, "two", "")
}

func TestBlockAndUnblockTenant(t *testing.T) {
	env := NewTestEnv(testNow)
	v := create(t, env, "acme", "")
	ctx := context.Background()
	b, err := BlockTenant(ctx, env, platformAdmin, BlockTenantRequest{ID: v.ID})
	if err != nil || b.Status != "blocked" {
		t.Fatalf("block: %+v %v", b, err)
	}
	g, _ := GetTenant(ctx, env, platformAdmin, GetTenantRequest{ID: v.ID})
	if g.Status != "blocked" {
		t.Errorf("opgeslagen status: %s", g.Status)
	}
	u, err := UnblockTenant(ctx, env, platformAdmin, UnblockTenantRequest{ID: v.ID})
	if err != nil || u.Status != "active" {
		t.Fatalf("unblock: %+v %v", u, err)
	}
	if _, err := BlockTenant(ctx, env, platformAdmin, BlockTenantRequest{ID: 999}); !errors.Is(err, ErrNotFound) {
		t.Errorf("onbekend: %v", err)
	}
}

func TestBlockDefaultTenantIsRefusedAndStaysActive(t *testing.T) {
	env := NewTestEnv(testNow)
	ctx := context.Background()
	def, err := EnsureDefault(ctx, env.Store, testNow)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := BlockTenant(ctx, env, platformAdmin, BlockTenantRequest{ID: def.ID}); !errors.Is(err, ErrDefaultTenant) {
		t.Fatalf("verwacht ErrDefaultTenant, kreeg %v", err)
	}
	g, _ := GetTenant(ctx, env, platformAdmin, GetTenantRequest{ID: def.ID})
	if g.Status != "active" {
		t.Errorf("default moet actief blijven: %s", g.Status)
	}
}

func TestBlockRevokesTrackedSessionsOfThatTenant(t *testing.T) {
	env := NewTestEnv(testNow)
	kv := platform.NewMemoryKV(env.Now)
	env.Deps.KV = kv
	ctx := context.Background()
	a, b := create(t, env, "acme", ""), create(t, env, "beta", "")
	for tok, p := range map[string]platform.Principal{
		"tok-a": {ID: 5, TenantID: a.ID}, "tok-b": {ID: 6, TenantID: b.ID},
	} {
		if err := platform.SaveSession(ctx, kv, tok, p, time.Hour); err != nil {
			t.Fatal(err)
		}
		if err := auth.TrackSession(ctx, kv, p, tok, time.Hour); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := BlockTenant(ctx, env, platformAdmin, BlockTenantRequest{ID: a.ID}); err != nil {
		t.Fatal(err)
	}
	if _, ok := platform.LoadSession(ctx, kv, "tok-a"); ok {
		t.Error("sessie van geblokkeerde tenant moet weg zijn")
	}
	if _, ok := platform.LoadSession(ctx, kv, "tok-b"); !ok {
		t.Error("andere tenant blijft ingelogd")
	}
}

func TestOnlyTenantZeroOrDefaultAdminsManageTenants(t *testing.T) {
	env := NewTestEnv(testNow)
	ctx := context.Background()
	acme := create(t, env, "acme", "")
	def, _ := EnsureDefault(ctx, env.Store, testNow)
	other := platform.Principal{ID: 9, Role: "admin", TenantID: acme.ID}
	if _, err := ListTenants(ctx, env, other, ListTenantsRequest{}); !errors.Is(err, ErrForbidden) {
		t.Errorf("list: %v", err)
	}
	if _, err := GetTenant(ctx, env, other, GetTenantRequest{ID: acme.ID}); !errors.Is(err, ErrForbidden) {
		t.Errorf("get: %v", err)
	}
	if _, err := CreateTenant(ctx, env, other, CreateTenantRequest{Body: CreateTenantInput{Name: "X", Slug: "x"}}); !errors.Is(err, ErrForbidden) {
		t.Errorf("create: %v", err)
	}
	if _, err := BlockTenant(ctx, env, other, BlockTenantRequest{ID: acme.ID}); !errors.Is(err, ErrForbidden) {
		t.Errorf("block: %v", err)
	}
	if _, err := UnblockTenant(ctx, env, other, UnblockTenantRequest{ID: acme.ID}); !errors.Is(err, ErrForbidden) {
		t.Errorf("unblock: %v", err)
	}
	n := "N"
	if _, err := UpdateTenant(ctx, env, other, UpdateTenantRequest{ID: acme.ID, Body: UpdateTenantInput{Name: &n}}); !errors.Is(err, ErrForbidden) {
		t.Errorf("update: %v", err)
	}
	inDefault := platform.Principal{ID: 10, Role: "admin", TenantID: def.ID}
	if _, err := ListTenants(ctx, env, inDefault, ListTenantsRequest{}); err != nil {
		t.Errorf("admin van default mag wel: %v", err)
	}
}

func TestListTenantsPagingKeepsTotalAndIncludesDefault(t *testing.T) {
	env := NewTestEnv(testNow)
	ctx := context.Background()
	create(t, env, "acme", "")
	create(t, env, "beta", "")
	all, err := ListTenants(ctx, env, platformAdmin, ListTenantsRequest{})
	if err != nil || all.Total != 3 || len(all.Items) != 3 || all.Limit != DefaultListLimit || all.Offset != 0 {
		t.Fatalf("alles: %+v %v", all, err)
	}
	if all.Items[0].Slug != "default" {
		t.Errorf("default staat als eerste (aangemaakt bij eerste verzoek): %+v", all.Items)
	}
	page, err := ListTenants(ctx, env, platformAdmin, ListTenantsRequest{Limit: 1, Offset: 1})
	if err != nil || len(page.Items) != 1 || page.Total != 3 || page.Limit != 1 || page.Offset != 1 {
		t.Fatalf("pagina: %+v %v", page, err)
	}
	if _, err := ListTenants(ctx, env, platformAdmin, ListTenantsRequest{Limit: 500}); !errors.Is(err, ErrValidation) || !strings.Contains(err.Error(), "limit") {
		t.Errorf("limit te groot: %v", err)
	}
}

func TestGetAndUpdateTenant(t *testing.T) {
	env := NewTestEnv(testNow)
	ctx := context.Background()
	a := create(t, env, "acme", "acme.example.com")
	b := create(t, env, "beta", "")
	if _, err := GetTenant(ctx, env, platformAdmin, GetTenantRequest{ID: 999}); !errors.Is(err, ErrNotFound) {
		t.Errorf("onbekend: %v", err)
	}
	name, dom := "Acme BV", "NEW.example.com"
	u, err := UpdateTenant(ctx, env, platformAdmin, UpdateTenantRequest{ID: a.ID, Body: UpdateTenantInput{Name: &name, Domain: &dom}})
	if err != nil || u.Name != "Acme BV" || u.Domain != "new.example.com" || u.Slug != "acme" {
		t.Fatalf("update: %+v %v", u, err)
	}
	same := "new.example.com"
	if _, err := UpdateTenant(ctx, env, platformAdmin, UpdateTenantRequest{ID: a.ID, Body: UpdateTenantInput{Domain: &same}}); err != nil {
		t.Errorf("eigen domein opnieuw is geen conflict: %v", err)
	}
	if _, err := UpdateTenant(ctx, env, platformAdmin, UpdateTenantRequest{ID: b.ID, Body: UpdateTenantInput{Domain: &same}}); !errors.Is(err, ErrConflict) {
		t.Errorf("domein van ander: %v", err)
	}
	bad := "not valid"
	if _, err := UpdateTenant(ctx, env, platformAdmin, UpdateTenantRequest{ID: b.ID, Body: UpdateTenantInput{Domain: &bad}}); !errors.Is(err, ErrValidation) {
		t.Errorf("ongeldig domein: %v", err)
	}
	if _, err := UpdateTenant(ctx, env, platformAdmin, UpdateTenantRequest{ID: b.ID, Body: UpdateTenantInput{}}); !errors.Is(err, ErrValidation) {
		t.Errorf("lege update: %v", err)
	}
	if _, err := UpdateTenant(ctx, env, platformAdmin, UpdateTenantRequest{ID: 999, Body: UpdateTenantInput{Name: &name}}); !errors.Is(err, ErrNotFound) {
		t.Errorf("onbekend: %v", err)
	}
}

func TestEnsureDefaultIsIdempotent(t *testing.T) {
	st := NewMemStore()
	ctx := context.Background()
	a, err := EnsureDefault(ctx, st, testNow)
	if err != nil {
		t.Fatal(err)
	}
	b, err := EnsureDefault(ctx, st, testNow)
	if err != nil || a.ID != b.ID || a.Slug != "default" || a.Status != StatusActive {
		t.Fatalf("%+v %+v %v", a, b, err)
	}
	if n, _ := st.CountTenant(ctx); n != 1 {
		t.Errorf("verwacht 1 tenant, kreeg %d", n)
	}
}
