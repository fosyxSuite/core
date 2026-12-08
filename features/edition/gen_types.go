// Code gegenereerd door DevTeam2 uit spec.yaml. NIET MET DE HAND WIJZIGEN: pas de spec aan.

package edition

import (
	"errors"
)

// GetEditionRequest is de invoer van GET /api/v1/edition.
type GetEditionRequest struct {
}

// ActivateEditionRequest is de invoer van POST /api/v1/edition/activate.
type ActivateEditionRequest struct {
	Body ActivateInput // JSON-body
}

// Fouten van deze feature; de handler zet ze om naar de HTTP-status uit de spec.
var (
	ErrInvalidKey          = errors.New("invalid key")
	ErrNotConfigured       = errors.New("edition activation is not configured: set LICENSE_PUBLIC_KEY")
	ErrNotFound      error = notFoundError{}
)

// errorStatus koppelt elke fout aan zijn HTTP-status.
var errorStatus = []struct {
	err    error
	status int
}{
	{ErrInvalidKey, 400},
	{ErrNotConfigured, 503},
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
