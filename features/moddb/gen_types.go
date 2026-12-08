// Code gegenereerd door DevTeam2 uit spec.yaml. NIET MET DE HAND WIJZIGEN: pas de spec aan.

package moddb

import (
	"errors"
	"time"
)

// ModuleDatabase is een rij uit de tabel moddb_databases.
type ModuleDatabase struct {
	ID        int64     `json:"id" db:"id"`
	Module    string    `json:"module" db:"module"`
	DBName    string    `json:"db_name" db:"db_name"`
	RoleName  string    `json:"role_name" db:"role_name"`
	Status    string    `json:"status" db:"status"`
	Fresh     bool      `json:"fresh" db:"fresh"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
	UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
}

// ReserveDatabaseRequest is de invoer van POST /api/v1/modules/{naam}/database.
type ReserveDatabaseRequest struct {
	Naam string // pad
}

// RemoveModuleDatabaseRequest is de invoer van DELETE /api/v1/modules/{naam}/database.
type RemoveModuleDatabaseRequest struct {
	Naam     string // pad
	Actie    string // query ?actie=
	Bevestig bool   // query ?bevestig=
}

// Fouten van deze feature; de handler zet ze om naar de HTTP-status uit de spec.
var (
	ErrInvalidModule        = errors.New("module_ongeldig: De modulenaam is ongeldig voor een databasenaam.")
	ErrInvalidAction        = errors.New("actie_ongeldig: Kies actie=bewaren of actie=verwijderen.")
	ErrNotConfirmed         = errors.New("bevestiging_ontbreekt: Bevestig met bevestig=true; er is niets gewijzigd.")
	ErrDatabaseExists       = errors.New("database_bestaat: De database of rol van deze module bestaat al en wordt niet overschreven.")
	ErrAdminFailed          = errors.New("database_beheer_mislukt: De database of rol kon niet worden aangemaakt of verwijderd.")
	ErrNotFound       error = notFoundError{}
)

// errorStatus koppelt elke fout aan zijn HTTP-status.
var errorStatus = []struct {
	err    error
	status int
}{
	{ErrInvalidModule, 400},
	{ErrInvalidAction, 400},
	{ErrNotConfirmed, 400},
	{ErrDatabaseExists, 409},
	{ErrAdminFailed, 502},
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
