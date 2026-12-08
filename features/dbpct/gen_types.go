// Code gegenereerd door DevTeam2 uit spec.yaml. NIET MET DE HAND WIJZIGEN: pas de spec aan.

package dbpct

import (
	"errors"
)

// ExecCommandRequest is de invoer van POST /api/v1/hosts/{id}/containers/{vmid}/exec.
type ExecCommandRequest struct {
	ID   int64     // pad
	Vmid string    // pad
	Body ExecInput // JSON-body
}

// Fouten van deze feature; de handler zet ze om naar de HTTP-status uit de spec.
var (
	ErrNotAllowed            = errors.New("niet_toegestaan: Dit commando, programma of deze optie staat niet in de lijst met toegestane commando's.")
	ErrShellMeta             = errors.New("shell_tekens: Het commando bevat shell-tekens (; | & $( > < backtick of een nieuwe regel) en is geweigerd.")
	ErrInvalidVMID           = errors.New("ongeldig_vmid: De container-id moet een positief geheel getal van minimaal 100 zijn.")
	ErrInvalidPath           = errors.New("ongeldig_pad: Het pad is ongeldig; gebruik een absoluut pad zonder .. en zonder speciale tekens.")
	ErrInvalidArg            = errors.New("ongeldig_argument: Een argument is ongeldig (te lang, te veel argumenten of een NUL-teken).")
	ErrHostUnreachable       = errors.New("host_onbereikbaar: De Proxmox-host is niet bereikbaar of het API-token is niet geldig. Er is niets uitgevoerd.")
	ErrNoKey                 = errors.New("geen_sleutel: De encryptiesleutel voor tokens ontbreekt op de server (HOSTS_TOKEN_KEY).")
	ErrExecFailed            = errors.New("uitvoeren_mislukt: Het commando kon niet worden uitgevoerd in de container.")
	ErrNotFound        error = notFoundError{}
)

// errorStatus koppelt elke fout aan zijn HTTP-status.
var errorStatus = []struct {
	err    error
	status int
}{
	{ErrNotAllowed, 400},
	{ErrShellMeta, 400},
	{ErrInvalidVMID, 400},
	{ErrInvalidPath, 400},
	{ErrInvalidArg, 400},
	{ErrHostUnreachable, 502},
	{ErrNoKey, 500},
	{ErrExecFailed, 502},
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
