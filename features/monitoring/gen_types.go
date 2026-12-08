// Code gegenereerd door DevTeam2 uit spec.yaml. NIET MET DE HAND WIJZIGEN: pas de spec aan.

package monitoring

import (
	"time"
)

// AppState is een rij uit de tabel monitoring_states.
type AppState struct {
	ID        int64     `json:"id" db:"id"`
	HostID    int64     `json:"host_id" db:"host_id"`
	App       string    `json:"app" db:"app"`
	Healthy   bool      `json:"healthy" db:"healthy"`
	UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
}

// GetMonitoringRequest is de invoer van GET /api/v1/monitoring.
type GetMonitoringRequest struct {
}

// Fouten van deze feature; de handler zet ze om naar de HTTP-status uit de spec.
var (
	ErrNotFound error = notFoundError{}
)

// errorStatus koppelt elke fout aan zijn HTTP-status.
var errorStatus = []struct {
	err    error
	status int
}{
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
