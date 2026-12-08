// Code gegenereerd door DevTeam2 uit spec.yaml. NIET MET DE HAND WIJZIGEN: pas de spec aan.

package audit

import (
	"errors"
	"time"
)

// AuditEvent is een rij uit de tabel audit_events.
type AuditEvent struct {
	ID         string    `json:"id" db:"id"`
	TenantID   string    `json:"tenant_id" db:"tenant_id"`
	Actor      string    `json:"actor" db:"actor"`
	Action     string    `json:"action" db:"action"`
	Entity     string    `json:"entity" db:"entity"`
	EntityID   string    `json:"entity_id" db:"entity_id"`
	OccurredAt time.Time `json:"occurred_at" db:"occurred_at"`
	RequestID  string    `json:"request_id" db:"request_id"`
	IP         string    `json:"ip" db:"ip"`
	Detail     string    `json:"detail" db:"detail"`
}

// CreateEventRequest is de invoer van POST /api/v1/audit/events.
type CreateEventRequest struct {
	Body AuditEventInput // JSON-body
}

// ListEventsRequest is de invoer van GET /api/v1/audit/events.
type ListEventsRequest struct {
	Limit    int    // query ?limit=
	After    string // query ?after=
	Actor    string // query ?actor=
	Action   string // query ?action=
	Entity   string // query ?entity=
	EntityID string // query ?entity_id=
	From     string // query ?from=
	Tot      string // query ?tot=
}

// ReplaceEventRequest is de invoer van PUT /api/v1/audit/events/{id}.
type ReplaceEventRequest struct {
	ID string // pad
}

// PatchEventRequest is de invoer van PATCH /api/v1/audit/events/{id}.
type PatchEventRequest struct {
	ID string // pad
}

// DeleteEventRequest is de invoer van DELETE /api/v1/audit/events/{id}.
type DeleteEventRequest struct {
	ID string // pad
}

// Fouten van deze feature; de handler zet ze om naar de HTTP-status uit de spec.
var (
	ErrValidation             = errors.New("validation failed")
	ErrMethodNotAllowed       = errors.New("method not allowed")
	ErrNotFound         error = notFoundError{}
)

// errorStatus koppelt elke fout aan zijn HTTP-status.
var errorStatus = []struct {
	err    error
	status int
}{
	{ErrValidation, 400},
	{ErrMethodNotAllowed, 405},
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
