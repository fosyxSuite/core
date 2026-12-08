// Code gegenereerd door DevTeam2 uit spec.yaml. NIET MET DE HAND WIJZIGEN: pas de spec aan.

package logs

import (
	"errors"
)

// CreateLogRequest is de invoer van POST /api/v1/logs.
type CreateLogRequest struct {
	Body LogInput // JSON-body
}

// SearchLogsRequest is de invoer van GET /api/v1/logs.
type SearchLogsRequest struct {
	TenantID string // query ?tenant_id=
	From     string // query ?from=
	Until    string // query ?until=
	Source   string // query ?source=
	Text     string // query ?text=
}

// Fouten van deze feature; de handler zet ze om naar de HTTP-status uit de spec.
var (
	ErrValidation        = errors.New("validation failed")
	ErrForbidden         = errors.New("forbidden")
	ErrUnavailable       = errors.New("log storage unavailable")
	ErrNotFound    error = notFoundError{}
)

// errorStatus koppelt elke fout aan zijn HTTP-status.
var errorStatus = []struct {
	err    error
	status int
}{
	{ErrValidation, 400},
	{ErrForbidden, 403},
	{ErrUnavailable, 503},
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
