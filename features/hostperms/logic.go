package hostperms

import (
	"fmt"
	"net"
	"net/url"
	"sort"
	"strings"
)

// RequiredPrivileges geeft de Proxmox-rechten die het API-token van Core nodig heeft, in vaste volgorde
// (inclusief Datastore.AllocateTemplate). Geeft elke keer een nieuwe kopie. De instructie in de webinterface
// (web/src/features/hosts/setup_logic.ts, PRIVILEGES) moet exact dezelfde rechten bevatten (zie setup_sync_test.go).
func RequiredPrivileges() []string {
	return []string{
		"Datastore.Audit", "Datastore.AllocateSpace", PrivTemplate,
		"VM.Allocate", "VM.Audit", "VM.Config.Disk", "VM.Config.CPU", "VM.Config.Memory",
		"VM.Config.Network", "VM.Config.Options", "VM.PowerMgmt", "Sys.Audit",
		"Datastore.Allocate", "VM.Console", "SDN.Use",
	}
}

// MissingPrivileges geeft de rechten uit RequiredPrivileges die niet in have staan, in de volgorde van
// RequiredPrivileges. Vergelijking is hoofdlettergevoelig (Proxmox-rechten zijn dat ook). Nooit nil.
func MissingPrivileges(have []string) []string {
	present := make(map[string]struct{}, len(have))
	for _, p := range have {
		present[p] = struct{}{}
	}
	missing := make([]string, 0)
	for _, p := range RequiredPrivileges() {
		if _, ok := present[p]; !ok {
			missing = append(missing, p)
		}
	}
	return missing
}

// BuildStatus maakt de PermStatus uit info: Rol = info.Role; Rechten = één PrivStatus per RequiredPrivileges (volgorde
// gelijk) met Aanwezig uit info.Effective; Ontbrekend = MissingPrivileges(info.Effective) (nooit nil); Compleet =
// len(Ontbrekend) == 0.
func BuildStatus(info PermInfo) PermStatus {
	present := make(map[string]struct{}, len(info.Effective))
	for _, p := range info.Effective {
		present[p] = struct{}{}
	}
	required := RequiredPrivileges()
	rechten := make([]PrivStatus, 0, len(required))
	for _, p := range required {
		_, ok := present[p]
		rechten = append(rechten, PrivStatus{Recht: p, Aanwezig: ok})
	}
	ontbrekend := MissingPrivileges(info.Effective)
	return PermStatus{
		Rol:        info.Role,
		Rechten:    rechten,
		Ontbrekend: ontbrekend,
		Compleet:   len(ontbrekend) == 0,
	}
}

// ValidateFixInput controleert FixInput: precies één van Sleutel en Wachtwoord is gevuld (na TrimSpace niet leeg).
// Geen van beide: {"sleutel": "geef een SSH-sleutel of een wachtwoord"}. Beide: {"sleutel": "geef een sleutel of een
// wachtwoord, niet beide", "wachtwoord": "geef een sleutel of een wachtwoord, niet beide"}. Een sleutel moet
// "PRIVATE KEY" bevatten, anders {"sleutel": "dit lijkt geen SSH-privésleutel"}. Geen fouten: lege map (niet nil).
func ValidateFixInput(in FixInput) map[string]string {
	sleutel := strings.TrimSpace(in.Sleutel)
	wachtwoord := strings.TrimSpace(in.Wachtwoord)
	hasKey := sleutel != ""
	hasPw := wachtwoord != ""

	fouten := map[string]string{}
	switch {
	case !hasKey && !hasPw:
		fouten["sleutel"] = "geef een SSH-sleutel of een wachtwoord"
	case hasKey && hasPw:
		fouten["sleutel"] = "geef een sleutel of een wachtwoord, niet beide"
		fouten["wachtwoord"] = "geef een sleutel of een wachtwoord, niet beide"
	case hasKey:
		if !strings.Contains(sleutel, "PRIVATE KEY") {
			fouten["sleutel"] = "dit lijkt geen SSH-privésleutel"
		}
	}
	return fouten
}

// MergePrivileges geeft de rechten van de bestaande rol met de ontbrekende erbij: eerst existing in zijn volgorde,
// daarna missing in zijn volgorde, zonder dubbelen en zonder lege namen (bestaande rechten blijven altijd behouden).
// Wijzig de invoer niet.
func MergePrivileges(existing, missing []string) []string {
	out := make([]string, 0, len(existing)+len(missing))
	seen := make(map[string]bool, len(existing)+len(missing))
	for _, list := range [][]string{existing, missing} {
		for _, p := range list {
			if p == "" || seen[p] {
				continue
			}
			seen[p] = true
			out = append(out, p)
		}
	}
	return out
}

// BuildPveumCommand bouwt "pveum role modify <rol> --privs <a,b,c>" (rechten door komma's, zonder spaties of quotes).
// Rol en elk recht mogen alleen letters, cijfers en . _ - @ bevatten en niet leeg zijn; anders een fout (er wordt dan
// niets uitgevoerd; dit voorkomt shell-injectie). Een lege rechtenlijst is ook een fout.
func BuildPveumCommand(role string, privs []string) (string, error) {
	safe := func(s string) bool {
		if s == "" {
			return false
		}
		for _, r := range s {
			switch {
			case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', strings.ContainsRune("._-@", r):
			default:
				return false
			}
		}
		return true
	}
	if !safe(role) {
		return "", fmt.Errorf("ongeldige rol %q", role)
	}
	if len(privs) == 0 {
		return "", fmt.Errorf("geen rechten opgegeven")
	}
	for _, p := range privs {
		if !safe(p) {
			return "", fmt.Errorf("ongeldig recht %q", p)
		}
	}
	return "pveum role modify " + role + " --privs " + strings.Join(privs, ","), nil
}

// SSHAddr maakt van het Proxmox-adres (bv. "https://pve1:8006", "192.168.1.10:8006", "pve", "https://[fe80::1]:8006")
// het SSH-adres host:poort met poort SSHPort: "pve1:22", "192.168.1.10:22", "pve:22", "[fe80::1]:22". Schema, pad en
// API-poort vervallen. Een leeg of onleesbaar adres is een fout.
func SSHAddr(address string) (string, error) {
	s := strings.TrimSpace(address)
	if s == "" {
		return "", fmt.Errorf("leeg Proxmox-adres")
	}
	if !strings.Contains(s, "://") {
		s = "//" + s
	}
	u, err := url.Parse(s)
	if err != nil {
		return "", fmt.Errorf("onleesbaar Proxmox-adres %q: %w", address, err)
	}
	host := u.Hostname()
	if host == "" {
		return "", fmt.Errorf("geen host in Proxmox-adres %q", address)
	}
	return net.JoinHostPort(host, SSHPort), nil
}

// Redact vervangt in text elk geheim door MaskText. Lege geheimen worden overgeslagen. Bevat een geheim regeleinden
// (een PEM-sleutel), vervang dan ook elke afzonderlijke regel (getrimd) van minimaal 8 tekens. Langere geheimen eerst,
// zodat een deelreeks geen restant achterlaat.
func Redact(text string, secrets ...string) string {
	var all []string
	for _, s := range secrets {
		if s == "" {
			continue
		}
		all = append(all, s)
		if strings.Contains(s, "\n") {
			for _, line := range strings.Split(s, "\n") {
				line = strings.TrimSpace(line)
				if len(line) >= 8 {
					all = append(all, line)
				}
			}
		}
	}
	sort.SliceStable(all, func(i, j int) bool { return len(all[i]) > len(all[j]) })
	for _, s := range all {
		text = strings.ReplaceAll(text, s, MaskText)
	}
	return text
}
