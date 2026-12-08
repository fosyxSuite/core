// Code gegenereerd door DevTeam2 uit spec.yaml. NIET MET DE HAND WIJZIGEN: pas de spec aan.

package installs

import (
	"errors"
	"time"
)

// Installation is een rij uit de tabel installations.
type Installation struct {
	ID         int64     `json:"id" db:"id"`
	Module     string    `json:"module" db:"module"`
	Version    string    `json:"version" db:"version"`
	HostID     int64     `json:"host_id" db:"host_id"`
	Status     string    `json:"status" db:"status"`
	Step       string    `json:"step" db:"step"`
	Progress   int       `json:"progress" db:"progress"`
	VMID       int64     `json:"vmid" db:"vmid"`
	RowCreated bool      `json:"row_created" db:"row_created"`
	LogJSON    string    `json:"log_json" db:"log_json"`
	CreatedAt  time.Time `json:"created_at" db:"created_at"`
	UpdatedAt  time.Time `json:"updated_at" db:"updated_at"`
}

// StartInstallRequest is de invoer van POST /api/v1/modules/{naam}/install.
type StartInstallRequest struct {
	Naam string       // pad
	Body InstallInput // JSON-body
}

// GetInstallRequest is de invoer van GET /api/v1/modules/{naam}/install.
type GetInstallRequest struct {
	Naam string // pad
	ID   int    // query ?id=
}

// Fouten van deze feature; de handler zet ze om naar de HTTP-status uit de spec.
var (
	ErrValidation           = errors.New("validation failed")
	ErrModuleUnknown        = errors.New("module_onbekend: De module staat niet in de modulecatalogus.")
	ErrVersionUnknown       = errors.New("versie_onbekend: Deze versie van de module staat niet in de modulecatalogus.")
	ErrHostUnknown          = errors.New("host_onbekend: De Proxmox-host is niet geregistreerd.")
	ErrQueueDown            = errors.New("wachtrij_niet_beschikbaar: De installatie kon niet in de wachtrij worden gezet. Probeer het later opnieuw.")
	ErrMVPNotReady          = errors.New("mvp_niet_klaar: Deze module is nog niet beschikbaar om te installeren (binnenkort beschikbaar).")
	ErrNotFound       error = notFoundError{}
)

// errorStatus koppelt elke fout aan zijn HTTP-status.
var errorStatus = []struct {
	err    error
	status int
}{
	{ErrValidation, 400},
	{ErrModuleUnknown, 404},
	{ErrVersionUnknown, 404},
	{ErrHostUnknown, 404},
	{ErrQueueDown, 503},
	{ErrMVPNotReady, 409},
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
