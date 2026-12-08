// Code gegenereerd door DevTeam2 uit spec.yaml. NIET MET DE HAND WIJZIGEN: pas de spec aan.

package gateway

import (
	"errors"
)

// CreateAppRequest is de invoer van POST /api/v1/gateway/apps.
type CreateAppRequest struct {
	Body AppInput // JSON-body
}

// ListAppsRequest is de invoer van GET /api/v1/gateway/apps.
type ListAppsRequest struct {
}

// DeleteAppRequest is de invoer van DELETE /api/v1/gateway/apps/{name}.
type DeleteAppRequest struct {
	Name string // pad
}

// Fouten van deze feature; de handler zet ze om naar de HTTP-status uit de spec.
var (
	ErrValidation       = errors.New("validation failed")
	ErrConflict         = errors.New("app already registered")
	ErrNotFound   error = notFoundError{}
)

// errorStatus koppelt elke fout aan zijn HTTP-status.
var errorStatus = []struct {
	err    error
	status int
}{
	{ErrValidation, 400},
	{ErrConflict, 409},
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
