package tenants

import (
	"strings"
	"time"
)

// FieldError is een validatiefout met een uitleg per veld ("slug: may only contain ..."). errors.Is(err, ErrValidation)
// is true (status 400). Error() bevat bewust niet de tekst "validation failed", zodat de veldnaam in het antwoord blijft.
type FieldError struct {
	Fields map[string]string
}

func (e FieldError) Error() string {
	keys := make([]string, 0, len(e.Fields))
	for k := range e.Fields {
		keys = append(keys, k)
	}
	// eenvoudige sortering zodat de tekst stabiel is
	for i := 1; i < len(keys); i++ {
		for j := i; j > 0 && keys[j] < keys[j-1]; j-- {
			keys[j], keys[j-1] = keys[j-1], keys[j]
		}
	}
	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		parts = append(parts, k+": "+e.Fields[k])
	}
	return strings.Join(parts, "; ")
}

// Is laat errors.Is(e, ErrValidation) slagen.
func (e FieldError) Is(target error) bool { return target == ErrValidation }

// NewTenant maakt een nieuwe actieve tenant uit de (al gevalideerde) invoer: Name getrimd, Slug via NormalizeSlug,
// Domain via NormalizeDomain, Status StatusActive, CreatedAt = now. ID blijft 0.
func NewTenant(in CreateTenantInput, now time.Time) Tenant {
	return Tenant{
		Name:      strings.TrimSpace(in.Name),
		Slug:      NormalizeSlug(in.Slug),
		Domain:    NormalizeDomain(in.Domain),
		Status:    StatusActive,
		CreatedAt: now,
	}
}

// ToTenantView zet een Tenant om naar TenantView.
func ToTenantView(t Tenant) TenantView {
	return TenantView{ID: t.ID, Name: t.Name, Slug: t.Slug, Domain: t.Domain, Status: t.Status, CreatedAt: t.CreatedAt}
}

// CheckBlockable geeft ErrDefaultTenant als t de standaardtenant is (Slug == DefaultSlug); anders nil.
func CheckBlockable(t Tenant) error {
	if t.Slug == DefaultSlug {
		return ErrDefaultTenant
	}
	return nil
}

// CanManageTenants is true voor tenant 0 (seed-accounts) en voor de tenant met ID defaultID (de tenant 'default').
func CanManageTenants(tenantID, defaultID int64) bool {
	return tenantID == 0 || (defaultID != 0 && tenantID == defaultID)
}

// NormalizeSlug trimt spaties en zet de tekst om naar kleine letters. "  Acme " -> "acme".
func NormalizeSlug(s string) string {
	return strings.ToLower(strings.TrimSpace(s))
}

// ValidateSlug controleert een (genormaliseerde) slug en geeft een uitleg (Engels) of "" als hij geldig is.
// Leeg -> "is required"; langer dan MaxSlugLength -> "is too long"; een ander teken dan a-z, 0-9 of '-' (hoofdletters
// en '!' dus ook) -> "may only contain a-z, 0-9 and '-'". Eerste fout die geldt, in deze volgorde.
func ValidateSlug(slug string) string {
	if slug == "" {
		return "is required"
	}
	if len(slug) > MaxSlugLength {
		return "is too long"
	}
	// only a-z, 0-9, and '-'
	for _, r := range slug {
		if !(r >= 'a' && r <= 'z') && !(r >= '0' && r <= '9') && r != '-' {
			return "may only contain a-z, 0-9 and '-'"
		}
	}
	return ""
}

// NormalizeDomain trimt spaties en zet om naar kleine letters. "  Acme.Example.COM " -> "acme.example.com".
func NormalizeDomain(s string) string {
	return strings.ToLower(strings.TrimSpace(s))
}

// ValidateDomain controleert een (genormaliseerd) domein en geeft een uitleg of "" als het geldig is.
// Leeg is geldig (domein is optioneel). Langer dan MaxDomainLength -> "is too long". Anders moet het uit labels
// bestaan, gescheiden door '.', elk label niet leeg, alleen a-z, 0-9 en '-', niet beginnend of eindigend op '-'
// (dus geen spaties, schema's als "http://", poorten of '/'); anders -> "must be a valid hostname".
func ValidateDomain(domain string) string {
	// Empty domain is allowed
	if domain == "" {
		return ""
	}
	// Length check
	if len(domain) > MaxDomainLength {
		return "is too long"
	}
	// Split into labels
	labels := strings.Split(domain, ".")
	for _, lbl := range labels {
		if lbl == "" {
			return "must be a valid hostname"
		}
		// Allowed characters: a-z, 0-9, -
		for i, r := range lbl {
			if !(r >= 'a' && r <= 'z') && !(r >= '0' && r <= '9') && r != '-' {
				return "must be a valid hostname"
			}
			// Hyphen cannot be first or last
			if r == '-' && (i == 0 || i == len(lbl)-1) {
				return "must be a valid hostname"
			}
		}
	}
	return ""
}

// ValidateName controleert een tenantnaam: na TrimSpace leeg -> "is required"; langer dan MaxNameLength tekens
// (len in bytes volstaat) -> "is too long"; anders "".
func ValidateName(name string) string {
	name = strings.TrimSpace(name)
	if name == "" {
		return "is required"
	}
	if len(name) > MaxNameLength {
		return "is too long"
	}
	return ""
}

// ValidateNewTenant controleert de body van POST /api/v1/tenants en geeft per veld een uitleg: "name" (ValidateName),
// "slug" (ValidateSlug(NormalizeSlug(in.Slug))) en "domain" (ValidateDomain(NormalizeDomain(in.Domain))). Alleen
// velden met een fout komen in de map; geen fouten -> lege (niet-nil) map.
func ValidateNewTenant(in CreateTenantInput) map[string]string {
	// always return a non-nil map
	errs := make(map[string]string)

	if msg := ValidateName(in.Name); msg != "" {
		errs["name"] = msg
	}

	slug := NormalizeSlug(in.Slug)
	if msg := ValidateSlug(slug); msg != "" {
		errs["slug"] = msg
	}

	// Domain is optional; only validate if non-empty after trimming
	domain := NormalizeDomain(in.Domain)
	if domain != "" {
		if msg := ValidateDomain(domain); msg != "" {
			errs["domain"] = msg
		}
	}

	return errs
}

// ValidateTenantUpdate controleert de body van PATCH. Zijn Name en Domain allebei nil -> fields["body"] = "at least one of
// name or domain is required". Is Name gezet: ValidateName -> fields["name"]. Is Domain gezet:
// ValidateDomain(NormalizeDomain(*Domain)) -> fields["domain"]. Geen fouten -> lege (niet-nil) map.
func ValidateTenantUpdate(in UpdateTenantInput) map[string]string {
	fields := make(map[string]string)

	if in.Name == nil && in.Domain == nil {
		fields["body"] = "at least one of name or domain is required"
		return fields
	}

	if in.Name != nil {
		if err := ValidateName(*in.Name); err != "" {
			fields["name"] = err
		}
	}

	if in.Domain != nil {
		normalized := NormalizeDomain(*in.Domain)
		if err := ValidateDomain(normalized); err != "" {
			fields["domain"] = err
		}
	}

	return fields
}

// ApplyTenantUpdate geeft een kopie van t met Name = TrimSpace(*in.Name) als Name gezet is en Domain =
// NormalizeDomain(*in.Domain) als Domain gezet is. Andere velden (ID, Slug, Status, CreatedAt) blijven gelijk.
func ApplyTenantUpdate(t Tenant, in UpdateTenantInput) Tenant {
	// maak een kopie om de originele struct niet te muteren
	updated := t

	if in.Name != nil {
		updated.Name = strings.TrimSpace(*in.Name)
	}
	if in.Domain != nil {
		updated.Domain = NormalizeDomain(*in.Domain)
	}

	return updated
}

// ValidatePaging controleert limit en offset en geeft de te gebruiken waarden. limit 0 -> DefaultListLimit;
// limit < 0 of > MaxListLimit -> fields["limit"] = "must be between 1 and 200"; offset < 0 -> fields["offset"] =
// "must be 0 or more". Geeft altijd een niet-nil map (leeg zonder fouten).
func ValidatePaging(limit, offset int) (int, int, map[string]string) {
	fields := map[string]string{}
	// Validate limit
	if limit == 0 {
		limit = DefaultListLimit
	} else if limit < 0 || limit > MaxListLimit {
		fields["limit"] = "must be between 1 and 200"
	}
	// Validate offset
	if offset < 0 {
		fields["offset"] = "must be 0 or more"
	}
	return limit, offset, fields
}

// PageTenants maakt de TenantPage: Items = ToTenantView per tenant (nooit nil; geen tenants -> lege slice),
// Total, Limit en Offset zoals meegegeven.
func PageTenants(ts []Tenant, total, limit, offset int) TenantPage {
	// Ensure the returned slice is never nil
	items := make([]TenantView, 0, len(ts))
	for _, t := range ts {
		items = append(items, TenantView{
			ID:        t.ID,
			Name:      t.Name,
			Slug:      t.Slug,
			Domain:    t.Domain,
			Status:    t.Status,
			CreatedAt: t.CreatedAt,
		})
	}
	return TenantPage{
		Items:  items,
		Total:  total,
		Limit:  limit,
		Offset: offset,
	}
}
