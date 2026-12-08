// Code gegenereerd door DevTeam2 uit spec.yaml. NIET MET DE HAND WIJZIGEN: pas de spec aan.

package dbsizing

import (
	"errors"
)

// ListSupportedVersionsRequest is de invoer van GET /api/v1/databases/sizing/versions.
type ListSupportedVersionsRequest struct {
}

// GetHostCapacityRequest is de invoer van GET /api/v1/databases/sizing/host.
type GetHostCapacityRequest struct {
	Host int64 // query ?host=
}

// ProposeSizingRequest is de invoer van POST /api/v1/databases/sizing/proposal.
type ProposeSizingRequest struct {
	Body ProposalInput // JSON-body
}

// Fouten van deze feature; de handler zet ze om naar de HTTP-status uit de spec.
var (
	ErrInvalidNodes               = errors.New("invalid node count")
	ErrInvalidSizing              = errors.New("invalid sizing request")
	ErrInsufficientCapacity       = errors.New("host capacity too low")
	ErrNotConfigured              = errors.New("no host registered")
	ErrHostUnavailable            = errors.New("host capacity unavailable")
	ErrNotFound             error = notFoundError{}
)

// errorStatus koppelt elke fout aan zijn HTTP-status.
var errorStatus = []struct {
	err    error
	status int
}{
	{ErrInvalidNodes, 422},
	{ErrInvalidSizing, 422},
	{ErrInsufficientCapacity, 422},
	{ErrNotConfigured, 409},
	{ErrHostUnavailable, 503},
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
