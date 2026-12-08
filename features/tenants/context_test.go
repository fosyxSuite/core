package tenants

import (
	"context"
	"errors"
	"testing"

	"fosyx-platform/platform"
)

func resolveFixture(t *testing.T) (Store, Tenant, Tenant, Tenant) {
	t.Helper()
	ctx := context.Background()
	ts := NewMemStore()
	def, err := EnsureDefault(ctx, ts, testNow)
	if err != nil {
		t.Fatal(err)
	}
	acme := Tenant{Name: "Acme", Slug: "acme", Domain: "acme.example.com", Status: StatusActive, CreatedAt: testNow}
	gone := Tenant{Name: "Gone", Slug: "gone", Domain: "gone.example.com", Status: StatusBlocked, CreatedAt: testNow}
	for _, x := range []*Tenant{&acme, &gone} {
		if err := ts.CreateTenant(ctx, x); err != nil {
			t.Fatal(err)
		}
	}
	return ts, def, acme, gone
}

func TestResolveTenantOrderAndErrors(t *testing.T) {
	ts, def, acme, gone := resolveFixture(t)
	admin := "admin"
	cases := []struct {
		name    string
		in      ContextInput
		wantID  int64
		wantSrc string
		wantErr error
	}{
		{"niets: default", ContextInput{}, def.ID, platform.SourceDefault, nil},
		{"token", ContextInput{TokenTenantID: acme.ID, Role: "user"}, acme.ID, platform.SourceToken, nil},
		{"token wint van host", ContextInput{TokenTenantID: acme.ID, Host: "gone.example.com"}, acme.ID, platform.SourceToken, nil},
		{"token onbekende tenant", ContextInput{TokenTenantID: 999}, 0, "", ErrForbidden},
		{"token geblokkeerde tenant", ContextInput{TokenTenantID: gone.ID}, 0, "", ErrForbidden},
		{"host", ContextInput{Host: "acme.example.com"}, acme.ID, platform.SourceHost, nil},
		{"host geblokkeerd", ContextInput{Host: "gone.example.com"}, 0, "", ErrForbidden},
		{"onbekende host valt door", ContextInput{Host: "other.example.com"}, def.ID, platform.SourceDefault, nil},
		{"header platformadmin", ContextInput{TokenTenantID: def.ID, Role: admin, HeaderSlug: "acme"}, acme.ID, platform.SourceHeader, nil},
		{"header admin tenant 0", ContextInput{Role: admin, HeaderSlug: "acme"}, acme.ID, platform.SourceHeader, nil},
		{"header andere admin genegeerd", ContextInput{TokenTenantID: acme.ID, Role: admin, HeaderSlug: "default"}, acme.ID, platform.SourceToken, nil},
		{"header gewone gebruiker genegeerd", ContextInput{TokenTenantID: def.ID, Role: "user", HeaderSlug: "acme"}, def.ID, platform.SourceToken, nil},
		{"header zonder token genegeerd", ContextInput{HeaderSlug: "acme"}, def.ID, platform.SourceDefault, nil},
		{"header onbekend", ContextInput{TokenTenantID: def.ID, Role: admin, HeaderSlug: "nope"}, 0, "", ErrNotFound},
		{"header geblokkeerd", ContextInput{TokenTenantID: def.ID, Role: admin, HeaderSlug: "gone"}, 0, "", ErrForbidden},
	}
	for _, c := range cases {
		c.in.Now = testNow
		tc, err := ResolveTenant(context.Background(), ts, c.in)
		if c.wantErr != nil {
			if !errors.Is(err, c.wantErr) {
				t.Errorf("%s: fout %v, wil %v", c.name, err, c.wantErr)
			}
			continue
		}
		if err != nil || tc.ID != c.wantID || tc.Source != c.wantSrc {
			t.Errorf("%s: %+v %v", c.name, tc, err)
		}
	}
}

func TestResolveTenantCreatesDefaultWhenMissing(t *testing.T) {
	ts := NewMemStore()
	tc, err := ResolveTenant(context.Background(), ts, ContextInput{Now: testNow})
	if err != nil || tc.Slug != DefaultSlug || tc.ID == 0 {
		t.Errorf("default: %+v %v", tc, err)
	}
}
