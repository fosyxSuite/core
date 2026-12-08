package tenants

import "time"

// Statussen van een tenant.
const (
	StatusActive  = "active"
	StatusBlocked = "blocked"
)

// De standaardtenant van de CE.
const (
	DefaultSlug = "default"
	DefaultName = "Default"
)

// Grenzen.
const (
	MaxNameLength    = 100
	MaxSlugLength    = 63
	MaxDomainLength  = 253
	DefaultListLimit = 50
	MaxListLimit     = 200
)

// CreateTenantInput is de body van POST /api/v1/tenants. Domain is optioneel.
type CreateTenantInput struct {
	Name   string `json:"name"`
	Slug   string `json:"slug"`
	Domain string `json:"domain"`
}

// UpdateTenantInput is de body van PATCH /api/v1/tenants/{id}. Een nil-veld blijft ongewijzigd;
// een lege Domain ("") wist het domein.
type UpdateTenantInput struct {
	Name   *string `json:"name"`
	Domain *string `json:"domain"`
}

// TenantView is de uitvoer van een tenant.
type TenantView struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Slug      string    `json:"slug"`
	Domain    string    `json:"domain"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
}

// TenantPage is een pagina tenants met tellers.
type TenantPage struct {
	Items  []TenantView `json:"items"`
	Total  int          `json:"total"`
	Limit  int          `json:"limit"`
	Offset int          `json:"offset"`
}
