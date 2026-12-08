package hosts

import (
	"context"
	"fmt"
)

// Conn zijn de verbindingsgegevens met het ONTSLEUTELDE token. Het geheim verschijnt nooit in tekst (%v/%+v/%#v).
type Conn struct {
	Address       string // genormaliseerd, bv. https://pve.local:8006
	TokenID       string // user@realm!naam
	TokenSecret   string
	Node          string // Proxmox-node voor alle aanroepen; leeg = eerste node van de host
	SkipTLSVerify bool   // true: zelfondertekend certificaat accepteren (alleen als de admin dat vroeg; opgeslagen als Host.SelfSigned)
}

// String verbergt het geheim.
func (c Conn) String() string { return fmt.Sprintf("Conn{%s, %s, ***}", c.Address, c.TokenID) }

// GoString verbergt het geheim.
func (c Conn) GoString() string { return c.String() }

// Adapter is de Proxmox-laag. Fouten: ErrTokenInvalid (token geweigerd), ErrTokenForbidden (403 of lege nodelijst),
// ConnError (host_niet_gevonden, geen_verbinding, certificaat_onbetrouwbaar, proxmox_status), ErrHostUnreachable (overig);
// andere fouten worden door de acties als onbereikbaar behandeld (templates: zie TemplateProxmoxError).
// Optioneel: NodeLister en HistoryAdapter (adapter_ext.go).
type Adapter interface {
	// Check controleert de verbinding en het token.
	Check(ctx context.Context, c Conn) error
	// Capacity geeft CPU, geheugen, opslag en netwerk van de host (node c.Node).
	Capacity(ctx context.Context, c Conn) (Snapshot, error)
	// Containers geeft de LXC-containers van de host (lege lijst zonder containers).
	Containers(ctx context.Context, c Conn) ([]Container, error)
	// Appliances geeft de ruwe catalogus van downloadbare templates (aplinfo van de node).
	Appliances(ctx context.Context, c Conn) ([]Appliance, error)
	// TemplateStorages geeft de namen van de actieve opslag die templates (content vztmpl) kan bevatten.
	TemplateStorages(ctx context.Context, c Conn) ([]string, error)
	// StorageTemplates geeft de volledige volume-ID's (bv. local:vztmpl/x.tar.zst) van de templates in opslag storage.
	StorageTemplates(ctx context.Context, c Conn, storage string) ([]string, error)
	// DownloadTemplate start de download van template naar storage en geeft de taak-id (UPID); wacht niet op de taak.
	DownloadTemplate(ctx context.Context, c Conn, storage, template string) (string, error)
}
