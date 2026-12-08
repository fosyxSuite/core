// Code gegenereerd door DevTeam2 uit spec.yaml. NIET MET DE HAND WIJZIGEN: pas de spec aan.

package tenants

import (
	"errors"
	"time"
)

// Tenant is een rij uit de tabel tenants.
type Tenant struct {
	ID        int64     `json:"id" db:"id"`
	Name      string    `json:"name" db:"name"`
	Slug      string    `json:"slug" db:"slug"`
	Domain    string    `json:"domain" db:"domain"`
	Status    string    `json:"status" db:"status"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

// CreateTenantRequest is de invoer van POST /api/v1/tenants.
type CreateTenantRequest struct {
	Body CreateTenantInput // JSON-body
}

// ListTenantsRequest is de invoer van GET /api/v1/tenants.
type ListTenantsRequest struct {
	Limit  int // query ?limit=
	Offset int // query ?offset=
}

// GetTenantRequest is de invoer van GET /api/v1/tenants/{id}.
type GetTenantRequest struct {
	ID int64 // pad
}

// UpdateTenantRequest is de invoer van PATCH /api/v1/tenants/{id}.
type UpdateTenantRequest struct {
	ID   int64             // pad
	Body UpdateTenantInput // JSON-body
}

// BlockTenantRequest is de invoer van POST /api/v1/tenants/{id}/block.
type BlockTenantRequest struct {
	ID int64 // pad
}

// UnblockTenantRequest is de invoer van POST /api/v1/tenants/{id}/unblock.
type UnblockTenantRequest struct {
	ID int64 // pad
}

// Fouten van deze feature; de handler zet ze om naar de HTTP-status uit de spec.
var (
	ErrValidation          = errors.New("validation failed")
	ErrConflict            = errors.New("slug or domain already exists")
	ErrForbidden           = errors.New("forbidden")
	ErrDefaultTenant       = errors.New("the default tenant cannot be blocked")
	ErrNotFound      error = notFoundError{}
)

// errorStatus koppelt elke fout aan zijn HTTP-status.
var errorStatus = []struct {
	err    error
	status int
}{
	{ErrValidation, 400},
	{ErrConflict, 409},
	{ErrForbidden, 403},
	{ErrDefaultTenant, 409},
	{ErrNotFound, 404},
}

// notFoundError is ErrNotFound. Elke feature heeft er een; ze zijn voor errors.Is aan elkaar gelijk, zodat
// "niet gevonden" uit de store van een andere feature ook als ErrNotFound (404) telt.
type notFoundError struct{}

func (notFoundError) Error() string { return "not found" }

// IsNotFound markeert dit als de gedeelde niet-gevonden-fout.
func (notFoundError) IsNotFound() bool { return true }

// Is maakt errors.Is(err, X.ErrNotFound) waar voor de ErrNotFound van elke feature.
func (notFoundError) Is(target error) bool {
	t, ok := target.(interface{ IsNotFound() bool })
	return ok && t.IsNotFound()
}
