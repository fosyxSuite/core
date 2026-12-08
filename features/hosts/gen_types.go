// Code gegenereerd door DevTeam2 uit spec.yaml. NIET MET DE HAND WIJZIGEN: pas de spec aan.

package hosts

import (
	"errors"
	"time"
)

// Host is een rij uit de tabel hosts.
type Host struct {
	ID             int64     `json:"id" db:"id"`
	Name           string    `json:"naam" db:"naam"`
	Label          string    `json:"label" db:"label"`
	Node           string    `json:"node" db:"node"`
	Address        string    `json:"adres" db:"adres"`
	TokenID        string    `json:"token_id" db:"token_id"`
	TokenSecretEnc string    `json:"token_secret_enc" db:"token_secret_enc"`
	Status         string    `json:"status" db:"status"`
	SnapshotJSON   string    `json:"snapshot" db:"snapshot"`
	SelfSigned     bool      `json:"zelfondertekend" db:"zelfondertekend"`
	LastSeenAt     time.Time `json:"last_seen_at" db:"last_seen_at"`
	CreatedAt      time.Time `json:"created_at" db:"created_at"`
}

// CreateHostRequest is de invoer van POST /api/v1/hosts.
type CreateHostRequest struct {
	Body HostInput // JSON-body
}

// CheckHostConnectionRequest is de invoer van POST /api/v1/hosts/check.
type CheckHostConnectionRequest struct {
	Body HostInput // JSON-body
}

// ListHostsRequest is de invoer van GET /api/v1/hosts.
type ListHostsRequest struct {
}

// GetHostOverviewRequest is de invoer van GET /api/v1/hosts/overview.
type GetHostOverviewRequest struct {
}

// GetHostRequest is de invoer van GET /api/v1/hosts/{id}.
type GetHostRequest struct {
	ID int64 // pad
}

// GetHostHistoryRequest is de invoer van GET /api/v1/hosts/{id}/history.
type GetHostHistoryRequest struct {
	ID int64 // pad
}

// DeleteHostRequest is de invoer van DELETE /api/v1/hosts/{id}.
type DeleteHostRequest struct {
	ID int64 // pad
}

// ListContainersRequest is de invoer van GET /api/v1/hosts/{id}/containers.
type ListContainersRequest struct {
	ID int64 // pad
}

// ListTemplatesRequest is de invoer van GET /api/v1/hosts/{id}/templates.
type ListTemplatesRequest struct {
	ID int64  // pad
	Q  string // query ?q=
}

// DownloadTemplateRequest is de invoer van POST /api/v1/hosts/{id}/templates/download.
type DownloadTemplateRequest struct {
	ID   int64                 // pad
	Body TemplateDownloadInput // JSON-body
}

// Fouten van deze feature; de handler zet ze om naar de HTTP-status uit de spec.
var (
	ErrValidation            = errors.New("validation failed")
	ErrTokenInvalid          = errors.New("token_ongeldig: Het API-token is ongeldig of heeft onvoldoende rechten. Controleer het token-ID en het geheim.")
	ErrHostUnreachable       = errors.New("host_onbereikbaar: De Proxmox-host is niet bereikbaar. Controleer het adres en of de host aanstaat.")
	ErrHostNotFound          = errors.New("host_niet_gevonden: De hostnaam is niet te vinden.")
	ErrNoConnection          = errors.New("geen_verbinding: Geen verbinding met de host (poort dicht of host uit).")
	ErrCertUntrusted         = errors.New("certificaat_onbetrouwbaar: Het certificaat van de host wordt niet vertrouwd.")
	ErrTokenNoRights         = errors.New("token_geen_rechten: Het token heeft geen rechten: geef de rol PVEAuditor (of hoger) op / of zet privilege separation uit.")
	ErrProxmoxStatus         = errors.New("proxmox_status: Proxmox gaf een onverwachte status.")
	ErrMaxOneHost            = errors.New("max_een_host: Er is al een host geregistreerd; meerdere hosts volgen later.")
	ErrHostInUse             = errors.New("host_in_gebruik: De host draait nog applicaties.")
	ErrNoKey                 = errors.New("geen_sleutel: De encryptiesleutel voor tokens ontbreekt op de server (HOSTS_TOKEN_KEY).")
	ErrTemplateRights        = errors.New("token_rechten: Het API-token is ongeldig of mag geen templates ophalen of downloaden. Geef het token het recht Datastore.AllocateTemplate op de datastore en probeer het opnieuw.")
	ErrProxmoxFailed         = errors.New("proxmox_fout: Proxmox gaf een onverwacht antwoord op de templatevraag. Probeer het later opnieuw.")
	ErrNotFound        error = notFoundError{}
)

// errorStatus koppelt elke fout aan zijn HTTP-status.
var errorStatus = []struct {
	err    error
	status int
}{
	{ErrValidation, 400},
	{ErrTokenInvalid, 422},
	{ErrHostUnreachable, 502},
	{ErrHostNotFound, 502},
	{ErrNoConnection, 502},
	{ErrCertUntrusted, 502},
	{ErrTokenNoRights, 422},
	{ErrProxmoxStatus, 502},
	{ErrMaxOneHost, 409},
	{ErrHostInUse, 409},
	{ErrNoKey, 500},
	{ErrTemplateRights, 502},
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
