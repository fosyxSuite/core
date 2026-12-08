// Code gegenereerd door DevTeam2 uit spec.yaml. NIET MET DE HAND WIJZIGEN: pas de spec aan.

package hostperms

import (
	"errors"
)

// GetPermissionsRequest is de invoer van GET /api/v1/hosts/{id}/permissions.
type GetPermissionsRequest struct {
	ID int64 // pad
}

// FixPermissionsRequest is de invoer van POST /api/v1/hosts/{id}/permissions/fix.
type FixPermissionsRequest struct {
	ID   int64    // pad
	Body FixInput // JSON-body
}

// Fouten van deze feature; de handler zet ze om naar de HTTP-status uit de spec.
var (
	ErrValidation            = errors.New("validation failed")
	ErrNoKey                 = errors.New("geen_sleutel: De encryptiesleutel voor tokens ontbreekt op de server (HOSTS_TOKEN_KEY).")
	ErrHostUnreachable       = errors.New("host_onbereikbaar: De Proxmox-host is niet bereikbaar of het API-token is niet geldig. Controleer het adres en het token.")
	ErrCertInvalid           = errors.New("certificaat_ongeldig: Het certificaat van de Proxmox-host is niet geldig of niet vertrouwd. Accepteer het zelfondertekende certificaat bij deze host of installeer een geldig certificaat.")
	ErrNoRole                = errors.New("geen_rol: De rol van het API-token kon niet worden bepaald, dus er is niets gewijzigd.")
	ErrSSHFailed             = errors.New("ssh_mislukt: De SSH-verbinding of het pveum-commando op de host is mislukt. Controleer de sleutel of het wachtwoord en of SSH bereikbaar is.")
	ErrStillMissing          = errors.New("rechten_ontbreken: Na het bijwerken ontbreken er nog rechten op het API-token. De installatie is niet hervat.")
	ErrNotFound        error = notFoundError{}
)

// errorStatus koppelt elke fout aan zijn HTTP-status.
var errorStatus = []struct {
	err    error
	status int
}{
	{ErrValidation, 400},
	{ErrNoKey, 500},
	{ErrHostUnreachable, 502},
	{ErrCertInvalid, 502},
	{ErrNoRole, 422},
	{ErrSSHFailed, 502},
	{ErrStillMissing, 502},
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
