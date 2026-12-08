// Code gegenereerd door DevTeam2 uit spec.yaml. NIET MET DE HAND WIJZIGEN: pas de spec aan.

package hosttoken

import (
	"errors"
)

// SetupTokenRequest is de invoer van POST /api/v1/hosts/token-setup.
type SetupTokenRequest struct {
	Body TokenSetupInput // JSON-body
}

// Fouten van deze feature; de handler zet ze om naar de HTTP-status uit de spec.
var (
	ErrValidation            = errors.New("validation failed")
	ErrAdminLogin            = errors.New("aanmelding_mislukt: Aanmelden bij Proxmox met de beheerdersgegevens is mislukt. Controleer de gebruikersnaam en het wachtwoord (of het beheer-token). Er is niets aangemaakt.")
	ErrHostUnreachable       = errors.New("host_onbereikbaar: De Proxmox-host is niet bereikbaar. Controleer het adres en of de host aanstaat.")
	ErrCertUntrusted         = errors.New("certificaat_onbekend: Het certificaat van de Proxmox-host is niet vertrouwd.")
	ErrTokenExists           = errors.New("token_exists: Dit API-token bestaat al. Kies een andere tokennaam of vervang het bestaande token.")
	ErrProxmoxFailed         = errors.New("proxmox_fout: Proxmox gaf een onverwacht antwoord of weigerde de aanvraag. Er kan al een deel zijn aangemaakt; probeer het opnieuw.")
	ErrNotFound        error = notFoundError{}
)

// errorStatus koppelt elke fout aan zijn HTTP-status.
var errorStatus = []struct {
	err    error
	status int
}{
	{ErrValidation, 400},
	{ErrAdminLogin, 502},
	{ErrHostUnreachable, 502},
	{ErrCertUntrusted, 502},
	{ErrTokenExists, 409},
	{ErrProxmoxFailed, 502},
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
