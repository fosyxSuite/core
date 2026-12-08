package hosttoken

// Standaardwaarden van het formulier.
const (
	DefaultUser      = "fosyx@pve"
	DefaultRole      = "FosyxCore"
	DefaultTokenName = "core"
	DefaultAdminUser = "root@pam"
	DefaultPort      = "8006"
	ACLPath          = "/"
)

// ExtraPrivileges zijn rechten die databasebeheer nodig heeft, naast hostperms.RequiredPrivileges().
var ExtraPrivileges = []string{
	"Datastore.Audit", "Datastore.AllocateSpace", "Datastore.AllocateTemplate", "Datastore.Allocate",
	"VM.Allocate", "VM.Audit", "VM.Console", "VM.PowerMgmt", "VM.Config.Disk", "VM.Config.CPU",
	"VM.Config.Memory", "VM.Config.Network", "VM.Config.Options", "Sys.Audit", "SDN.Use",
}

// TokenSetupInput is de body van POST /api/v1/hosts/token-setup. Precies één van AdminPassword en AdminToken.
// AdminToken heeft de vorm "gebruiker@realm!naam=geheim".
type TokenSetupInput struct {
	HostURL          string `json:"host_url"`
	AdminUser        string `json:"admin_user,omitempty"`
	AdminPassword    string `json:"admin_password,omitempty"`
	AdminToken       string `json:"admin_token,omitempty"`
	User             string `json:"user,omitempty"`
	Role             string `json:"role,omitempty"`
	TokenName        string `json:"token_name,omitempty"`
	TrustFingerprint string `json:"trust_fingerprint,omitempty"`
	Replace          bool   `json:"replace,omitempty"`
}

// TokenSetupResult is het antwoord; bevat nooit het beheerderswachtwoord.
type TokenSetupResult struct {
	TokenID      string `json:"token_id"`
	TokenSecret  string `json:"token_secret"`
	ConnectionOK bool   `json:"connection_ok"`
}

// ClientSpec is wat de Proxmox-beheerclient nodig heeft. Leeft alleen in het geheugen van één aanroep.
type ClientSpec struct {
	BaseURL          string // https://host:8006
	AdminUser        string
	AdminPassword    string
	AdminToken       string
	TrustFingerprint string // SHA-256 van het te vertrouwen certificaat (met of zonder dubbele punten); leeg = alleen geldige certificaten
}
