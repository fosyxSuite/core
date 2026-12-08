// Code gegenereerd door DevTeam2 uit spec.yaml. NIET MET DE HAND WIJZIGEN: pas de spec aan.

package license

import (
	"errors"
)

// IssueLicenseRequest is de invoer van POST /api/v1/licenses.
type IssueLicenseRequest struct {
	Body CreateLicenseInput // JSON-body
}

// ListLicensesRequest is de invoer van GET /api/v1/licenses.
type ListLicensesRequest struct {
	Limit  int // query ?limit=
	Offset int // query ?offset=
}

// GetLicenseRequest is de invoer van GET /api/v1/licenses/{id}.
type GetLicenseRequest struct {
	ID int64 // pad
}

// RevokeLicenseRequest is de invoer van POST /api/v1/licenses/{id}/revoke.
type RevokeLicenseRequest struct {
	ID int64 // pad
}

// Fouten van deze feature; de handler zet ze om naar de HTTP-status uit de spec.
var (
	ErrValidation          = errors.New("validation failed")
	ErrNotConfigured       = errors.New("license issuing is not configured: set LICENSE_PRIVATE_KEY to the path of a PEM private key file or to the PEM value itself")
	ErrNotFound      error = notFoundError{}
)

// errorStatus koppelt elke fout aan zijn HTTP-status.
var errorStatus = []struct {
	err    error
	status int
}{
	{ErrValidation, 400},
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
