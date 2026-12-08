package tenants

import (
	"errors"
	"strings"
	"testing"
	"time"
)

func sp(s string) *string { return &s }

func TestNormalizeSlugAndDomain(t *testing.T) {
	if got := NormalizeSlug("  Acme "); got != "acme" {
		t.Errorf("slug: %q", got)
	}
	if got := NormalizeDomain("  Acme.Example.COM "); got != "acme.example.com" {
		t.Errorf("domain: %q", got)
	}
}

func TestValidateSlug(t *testing.T) {
	cases := []struct {
		slug string
		bad  bool
	}{
		{"acme", false}, {"acme-2", false}, {"0", false},
		{"", true}, {"Acme!", true}, {"Acme", true}, {"a b", true}, {"a_b", true},
		{strings.Repeat("a", 63), false}, {strings.Repeat("a", 64), true},
	}
	for _, c := range cases {
		if msg := ValidateSlug(c.slug); (msg != "") != c.bad {
			t.Errorf("slug %q: melding %q", c.slug, msg)
		}
	}
	if ValidateSlug("") != "is required" || ValidateSlug(strings.Repeat("a", 64)) != "is too long" {
		t.Error("meldingen voor leeg en te lang")
	}
	if ValidateSlug("Acme!") != "may only contain a-z, 0-9 and '-'" {
		t.Error("melding ongeldig teken")
	}
}

func TestValidateDomain(t *testing.T) {
	cases := []struct {
		d   string
		bad bool
	}{
		{"", false}, {"acme.example.com", false}, {"localhost", false}, {"a-b.example.org", false},
		{"http://acme.com", true}, {"acme.com/pad", true}, {"a b.com", true}, {"-a.com", true},
		{"a-.com", true}, {"a..com", true}, {".a.com", true}, {"a.com.", true}, {"acme.com:8080", true},
		{strings.Repeat("a", 250) + ".com", true},
	}
	for _, c := range cases {
		if msg := ValidateDomain(c.d); (msg != "") != c.bad {
			t.Errorf("domein %q: melding %q", c.d, msg)
		}
	}
	if ValidateDomain("a b.com") != "must be a valid hostname" {
		t.Error("melding hostname")
	}
}

func TestValidateName(t *testing.T) {
	if ValidateName("Acme") != "" {
		t.Error("geldige naam")
	}
	if ValidateName("   ") != "is required" {
		t.Error("lege naam")
	}
	if ValidateName(strings.Repeat("x", 101)) != "is too long" {
		t.Error("te lange naam")
	}
}

func TestValidateNewTenant(t *testing.T) {
	ok := ValidateNewTenant(CreateTenantInput{Name: "Acme", Slug: "Acme", Domain: "Acme.Example.com"})
	if ok == nil || len(ok) != 0 {
		t.Errorf("geldig moet lege niet-nil map geven: %v", ok)
	}
	if got := ValidateNewTenant(CreateTenantInput{Name: "Acme", Slug: "acme"}); len(got) != 0 {
		t.Errorf("domein is optioneel: %v", got)
	}
	bad := ValidateNewTenant(CreateTenantInput{Name: "", Slug: "Acme!", Domain: "x y"})
	for _, f := range []string{"name", "slug", "domain"} {
		if bad[f] == "" {
			t.Errorf("veld %s mist: %v", f, bad)
		}
	}
	only := ValidateNewTenant(CreateTenantInput{Name: "A", Slug: "Acme!"})
	if len(only) != 1 || only["slug"] == "" {
		t.Errorf("alleen slug: %v", only)
	}
}

func TestValidateTenantUpdate(t *testing.T) {
	if f := ValidateTenantUpdate(UpdateTenantInput{}); f["body"] == "" {
		t.Errorf("leeg: %v", f)
	}
	if f := ValidateTenantUpdate(UpdateTenantInput{Name: sp("Nieuw")}); len(f) != 0 {
		t.Errorf("naam: %v", f)
	}
	if f := ValidateTenantUpdate(UpdateTenantInput{Domain: sp("")}); len(f) != 0 {
		t.Errorf("leeg domein wissen mag: %v", f)
	}
	f := ValidateTenantUpdate(UpdateTenantInput{Name: sp(" "), Domain: sp("a b")})
	if f["name"] == "" || f["domain"] == "" {
		t.Errorf("beide fout: %v", f)
	}
}

func TestApplyTenantUpdate(t *testing.T) {
	base := Tenant{ID: 3, Name: "Oud", Slug: "oud", Domain: "oud.com", Status: StatusBlocked}
	got := ApplyTenantUpdate(base, UpdateTenantInput{Name: sp(" Nieuw "), Domain: sp("Nieuw.COM")})
	if got.Name != "Nieuw" || got.Domain != "nieuw.com" || got.Slug != "oud" || got.Status != StatusBlocked || got.ID != 3 {
		t.Errorf("update: %+v", got)
	}
	same := ApplyTenantUpdate(base, UpdateTenantInput{})
	if same != base {
		t.Errorf("niets gezet: %+v", same)
	}
	cleared := ApplyTenantUpdate(base, UpdateTenantInput{Domain: sp("")})
	if cleared.Domain != "" || cleared.Name != "Oud" {
		t.Errorf("domein wissen: %+v", cleared)
	}
}

func TestValidatePaging(t *testing.T) {
	cases := []struct {
		limit, offset, wantLimit int
		badFields                []string
	}{
		{0, 0, DefaultListLimit, nil},
		{10, 5, 10, nil},
		{200, 0, 200, nil},
		{201, 0, 201, []string{"limit"}},
		{-1, 0, -1, []string{"limit"}},
		{10, -1, 10, []string{"offset"}},
	}
	for _, c := range cases {
		l, o, f := ValidatePaging(c.limit, c.offset)
		if f == nil || len(f) != len(c.badFields) {
			t.Errorf("%+v: fields %v", c, f)
			continue
		}
		for _, k := range c.badFields {
			if f[k] == "" {
				t.Errorf("%+v: veld %s mist", c, k)
			}
		}
		if len(c.badFields) == 0 && (l != c.wantLimit || o != c.offset) {
			t.Errorf("%+v: kreeg %d,%d", c, l, o)
		}
	}
}

func TestPageTenantsKeepsCountersAndIsNonNil(t *testing.T) {
	empty := PageTenants(nil, 0, 50, 0)
	if empty.Items == nil || len(empty.Items) != 0 {
		t.Error("lege lijst moet niet-nil zijn")
	}
	now := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	p := PageTenants([]Tenant{{ID: 1, Name: "A", Slug: "a", Status: StatusActive, CreatedAt: now}}, 7, 10, 3)
	if len(p.Items) != 1 || p.Items[0].Slug != "a" || p.Total != 7 || p.Limit != 10 || p.Offset != 3 {
		t.Errorf("pagina: %+v", p)
	}
}

func TestNewTenantIsActiveAndNormalized(t *testing.T) {
	now := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	got := NewTenant(CreateTenantInput{Name: " Acme ", Slug: "Acme", Domain: "ACME.example.com"}, now)
	want := Tenant{Name: "Acme", Slug: "acme", Domain: "acme.example.com", Status: StatusActive, CreatedAt: now}
	if got != want {
		t.Errorf("kreeg %+v", got)
	}
}

func TestCheckBlockableAndCanManage(t *testing.T) {
	if !errors.Is(CheckBlockable(Tenant{Slug: DefaultSlug}), ErrDefaultTenant) {
		t.Error("default is niet blokkeerbaar")
	}
	if CheckBlockable(Tenant{Slug: "acme"}) != nil {
		t.Error("acme wel")
	}
	if !CanManageTenants(0, 5) || !CanManageTenants(5, 5) || CanManageTenants(6, 5) || CanManageTenants(6, 0) {
		t.Error("CanManageTenants")
	}
}

func TestFieldErrorIsValidationAndNamesFields(t *testing.T) {
	e := FieldError{Fields: map[string]string{"slug": "is required", "name": "is too long"}}
	if !errors.Is(e, ErrValidation) {
		t.Error("moet ErrValidation zijn")
	}
	if e.Error() != "name: is too long; slug: is required" {
		t.Errorf("tekst: %q", e.Error())
	}
	if strings.Contains(e.Error(), "validation failed") {
		t.Error("mag spec-tekst niet bevatten")
	}
}
