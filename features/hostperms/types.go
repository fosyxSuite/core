package hostperms

import (
	"context"
	"time"

	"fosyx-platform/platform"
)

// Vaste instellingen.
const (
	SSHUser        = "root"
	SSHPort        = "22"
	InspectTimeout = 15 * time.Second
	SSHTimeout     = 30 * time.Second
	PrivTemplate   = "Datastore.AllocateTemplate"
	MaskText       = "***"
)

// FixInput is de body van POST .../permissions/fix: precies één van beide velden is gevuld.
type FixInput struct {
	Sleutel    string `json:"sleutel"`    // SSH-privésleutel (PEM)
	Wachtwoord string `json:"wachtwoord"` // root-wachtwoord
}

// PrivStatus: één benodigd recht en of het token het heeft.
type PrivStatus struct {
	Recht    string `json:"recht"`
	Aanwezig bool   `json:"aanwezig"`
}

// PermStatus is de rechtenstatus. Ontbrekend is nooit nil. Compleet is true als niets ontbreekt.
type PermStatus struct {
	Rol        string       `json:"rol"`
	Rechten    []PrivStatus `json:"rechten"`
	Ontbrekend []string     `json:"ontbrekend"`
	Compleet   bool         `json:"compleet"`
}

// PermInfo is wat de Proxmox-koppeling over het token weet: de rol van het token, de rechten van die rol en
// de effectieve rechten van het token.
type PermInfo struct {
	Role      string
	RolePrivs []string
	Effective []string
}

// SSHTarget is een SSH-bestemming. Sleutel en wachtwoord verschijnen nooit in tekst (%v/%+v/%#v).
type SSHTarget struct {
	Addr     string // host:poort
	User     string
	Key      string
	Password string
}

// String verbergt de geheimen.
func (t SSHTarget) String() string { return "SSHTarget{" + t.User + "@" + t.Addr + ", ***}" }

// GoString verbergt de geheimen.
func (t SSHTarget) GoString() string { return t.String() }

// SSHRunner voert één commando uit op de host via SSH. Output is stdout+stderr; een niet-nul exitcode is een fout.
type SSHRunner interface {
	Run(ctx context.Context, t SSHTarget, command string) (string, error)
}

// PermSource leest de rechten van het API-token van een host (Proxmox API).
type PermSource interface {
	Inspect(ctx context.Context, c ConnLike) (PermInfo, error)
}

// ResumeFunc hervat de wachtende installaties van een host.
type ResumeFunc func(ctx context.Context, hostID int64) error

// AuditFunc legt een auditregel vast (actor uit who).
type AuditFunc func(ctx context.Context, who platform.Principal, action, entity, entityID string) error
