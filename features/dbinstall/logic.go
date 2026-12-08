package dbinstall

import (
	"errors"
	"fmt"
	"net"
	"strconv"
	"strings"

	"fosyx-platform/features/dbclusters"
	"fosyx-platform/features/hosts"
)

// ErrNodeCount: een cluster heeft 1 of minstens 3 nodes.
var ErrNodeCount = errors.New("node count must be 1 or at least 3")

// ReplicationFactor geeft de RF voor een aantal nodes: 1 → 1; 3 of meer → 3; 0, negatief of 2 → (0, ErrNodeCount).
func ReplicationFactor(nodes int) (int, error) {
	switch {
	case nodes == 1:
		return 1, nil
	case nodes >= 3:
		return 3, nil
	}
	return 0, ErrNodeCount
}

// PrepareInput normaliseert en controleert een aanvraag. Eerst normaliseren: Name en IdempotencyKey getrimd; lege Version =
// DefaultVersion, Storage = DefaultStorage, Bridge = DefaultBridge, VCPU/MemoryMB/DiskGB (<= 0) = DefaultVCPU/DefaultMemoryMB/
// DefaultDiskGB; Database leeg = kleine letters van Name met '-' vervangen door '_'; User leeg = Database + "_app"; Storage, Bridge,
// Gateway en IPs-elementen getrimd. Daarna controleren; de sleutels van de foutmap zijn de JSON-namen:
// "host" (<= 0), "naam" (dbclusters.ValidateName faalt: leeg, ongeldige tekens, begin/eind '-'), "nodes" (ReplicationFactor faalt:
// < 1 of 2), "ips" (niet leeg en len != Nodes), "base_vmid" (< 0). Geldig: lege (niet-nil) map. Geeft altijd de genormaliseerde invoer terug.
// Pure functie (geen opslag, geen Proxmox).
func PrepareInput(in ClusterInput) (ClusterInput, map[string]string) {
	in.Name = strings.TrimSpace(in.Name)
	in.IdempotencyKey = strings.TrimSpace(in.IdempotencyKey)
	in.Storage = strings.TrimSpace(in.Storage)
	in.Bridge = strings.TrimSpace(in.Bridge)
	in.Gateway = strings.TrimSpace(in.Gateway)
	if len(in.IPs) > 0 {
		ips := make([]string, len(in.IPs))
		for i, ip := range in.IPs {
			ips[i] = strings.TrimSpace(ip)
		}
		in.IPs = ips
	}

	if in.Version == "" {
		in.Version = DefaultVersion
	}
	if in.Storage == "" {
		in.Storage = DefaultStorage
	}
	if in.Bridge == "" {
		in.Bridge = DefaultBridge
	}
	if in.VCPU <= 0 {
		in.VCPU = DefaultVCPU
	}
	if in.MemoryMB <= 0 {
		in.MemoryMB = DefaultMemoryMB
	}
	if in.DiskGB <= 0 {
		in.DiskGB = DefaultDiskGB
	}
	if in.Database == "" {
		in.Database = strings.ReplaceAll(strings.ToLower(in.Name), "-", "_")
	}
	if in.User == "" {
		in.User = in.Database + "_app"
	}

	fouten := make(map[string]string)
	if in.Host <= 0 {
		fouten["host"] = "host is verplicht"
	}
	if err := dbclusters.ValidateName(in.Name); err != nil {
		fouten["naam"] = err.Error()
	}
	if _, err := ReplicationFactor(in.Nodes); err != nil {
		fouten["nodes"] = err.Error()
	}
	if len(in.IPs) != 0 && len(in.IPs) != in.Nodes {
		fouten["ips"] = "geef leeg (DHCP) of precies één IP per node"
	}
	if in.BaseVMID < 0 {
		fouten["base_vmid"] = "base_vmid mag niet negatief zijn"
	}
	return in, fouten
}

// ChooseTemplate kiest de Debian-template. override != "": die volume-ID moet in locals staan (anders fout "template <x> niet
// gevonden") en wordt gekozen (Download false). Anders: de nieuwste lokale uit locals (volume-ID's als "local:vztmpl/<bestand>")
// waarvan het bestand begint met "debian-12-standard_"; versies numeriek vergelijken (12.10-1 > 12.9-1; neem over uit
// referentie/fosyxdbm/features/install/template_logic.go: ParseTemplateVersion, CompareVersions, NewestLocal). Is er geen lokale:
// de nieuwste uit apps (Appliance.Template is de bestandsnaam, zelfde prefix en vergelijking; NewestAppliance) met Download true,
// File = bestandsnaam en Storage = "local" als die in storages staat, anders storages[0]; VolID = hosts.TemplateVolID(Storage,
// File). Geen passende template, of Download nodig maar storages leeg: fout met een leesbare Nederlandse tekst die de herstelactie
// noemt (bv. "Geen Debian 12-template gevonden op de host en geen opslag om er een te downloaden"). Pure functie.
func ChooseTemplate(override string, locals []string, apps []hosts.Appliance, storages []string) (TemplateChoice, error) {
	if override != "" {
		for _, v := range locals {
			if v == override {
				return TemplateChoice{VolID: v, Storage: tplStorage(v), File: tplFile(v)}, nil
			}
		}
		return TemplateChoice{}, fmt.Errorf("template %s niet gevonden", override)
	}

	// Nieuwste lokale template.
	var bestVol string
	var bestVer []int
	found := false
	for _, v := range locals {
		ver, ok := tplVersion(tplFile(v))
		if !ok {
			continue
		}
		if !found || tplCompare(ver, bestVer) > 0 {
			bestVol, bestVer, found = v, ver, true
		}
	}
	if found {
		return TemplateChoice{VolID: bestVol, Storage: tplStorage(bestVol), File: tplFile(bestVol)}, nil
	}

	// Nieuwste downloadbare appliance.
	var bestFile string
	bestVer = nil
	found = false
	for _, a := range apps {
		if a.Type != "" && a.Type != "lxc" {
			continue
		}
		ver, ok := tplVersion(a.Template)
		if !ok {
			continue
		}
		if !found || tplCompare(ver, bestVer) > 0 {
			bestFile, bestVer, found = a.Template, ver, true
		}
	}
	if !found {
		return TemplateChoice{}, errors.New("Geen Debian 12-template gevonden op de host en geen downloadbare in de catalogus. Voer op de Proxmox-host pveam update uit en controleer de beschikbare Debian 12-templates.")
	}
	if len(storages) == 0 {
		return TemplateChoice{}, errors.New("Geen Debian 12-template gevonden op de host en geen opslag om er een te downloaden. Schakel 'Container template' in op een actieve opslag in Proxmox en probeer het opnieuw.")
	}
	st := storages[0]
	for _, s := range storages {
		if s == "local" {
			st = "local"
			break
		}
	}
	return TemplateChoice{VolID: hosts.TemplateVolID(st, bestFile), Download: true, Storage: st, File: bestFile}, nil
}

// tplFile geeft de bestandsnaam na de laatste "/" van een volume-ID.
func tplFile(volid string) string {
	if i := strings.LastIndex(volid, "/"); i >= 0 {
		return volid[i+1:]
	}
	return volid
}

// tplStorage geeft de opslagnaam voor de eerste ":" van een volume-ID.
func tplStorage(volid string) string {
	name, _, _ := strings.Cut(volid, ":")
	return name
}

// tplVersion leest de versie uit een Debian 12-templatebestandsnaam, bv. [12,10,1].
func tplVersion(file string) ([]int, bool) {
	const prefix = "debian-12-standard_"
	if !strings.HasPrefix(file, prefix) {
		return nil, false
	}
	rest := file[len(prefix):]
	var ver string
	found := false
	for _, ext := range []string{"zst", "gz", "xz"} {
		suffix := "_amd64.tar." + ext
		if strings.HasSuffix(rest, suffix) {
			ver = strings.TrimSuffix(rest, suffix)
			found = true
			break
		}
	}
	if !found {
		return nil, false
	}
	parts := strings.Split(strings.ReplaceAll(ver, "-", "."), ".")
	out := make([]int, 0, len(parts))
	for _, p := range parts {
		if p == "" {
			return nil, false
		}
		for _, r := range p {
			if r < '0' || r > '9' {
				return nil, false
			}
		}
		n, err := strconv.Atoi(p)
		if err != nil {
			return nil, false
		}
		out = append(out, n)
	}
	return out, true
}

// tplCompare vergelijkt twee versies numeriek deel voor deel; een ontbrekend deel telt als 0.
func tplCompare(a, b []int) int {
	n := len(a)
	if len(b) > n {
		n = len(b)
	}
	for i := 0; i < n; i++ {
		x, y := 0, 0
		if i < len(a) {
			x = a[i]
		}
		if i < len(b) {
			y = b[i]
		}
		if x < y {
			return -1
		}
		if x > y {
			return 1
		}
	}
	return 0
}

// NodePlan plant de nodes: Seq 1..nodes; Hostname = kleine letters van name + "-" + Seq (bv. "crm-db-2"); VMID = baseVMID + index;
// IP = "dhcp" als ips leeg is, anders ips[index] (getrimd). nodes < 1, len(ips) niet 0 en != nodes, of een leeg element in ips: fout.
// Neem over uit referentie/fosyxdbm/features/install/logic.go: CheckIPCount, IPFor, HostnameFor, VMIDFor. Pure functie.
func NodePlan(name string, nodes, baseVMID int, ips []string) ([]NodePlanItem, error) {
	if nodes < 1 {
		return nil, fmt.Errorf("nodes moet minimaal 1 zijn, is %d", nodes)
	}
	if len(ips) != 0 && len(ips) != nodes {
		return nil, fmt.Errorf("aantal ips (%d) past niet bij aantal nodes (%d)", len(ips), nodes)
	}
	prefix := strings.ToLower(name)
	plan := make([]NodePlanItem, 0, nodes)
	for i := 0; i < nodes; i++ {
		ip := "dhcp"
		if len(ips) > 0 {
			ip = strings.TrimSpace(ips[i])
			if ip == "" {
				return nil, fmt.Errorf("leeg ip-adres voor node %d", i+1)
			}
		}
		plan = append(plan, NodePlanItem{
			Seq:      i + 1,
			Hostname: prefix + "-" + strconv.Itoa(i+1),
			VMID:     baseVMID + i,
			IP:       ip,
		})
	}
	return plan, nil
}

// FailureMessage maakt de melding voor een mislukte stap: "<step>: <tekst>". tekst = alleen de EERSTE niet-lege regel van
// err.Error() (dus geen stacktrace of goroutine-regels), getrimd, met elke niet-lege waarde uit secrets vervangen door "***".
// err nil of lege tekst: "<step>: onbekende fout". Het geheel is hoogstens MaxMessage tekens (runes); langer wordt afgekapt met "…"
// aan het eind (totaal nog steeds <= MaxMessage). Pure functie.
func FailureMessage(step string, err error, secrets []string) string {
	text := ""
	if err != nil {
		for _, line := range strings.Split(err.Error(), "\n") {
			if t := strings.TrimSpace(line); t != "" {
				text = t
				break
			}
		}
	}
	if text == "" {
		return step + ": onbekende fout"
	}
	for _, s := range secrets {
		if s != "" {
			text = strings.ReplaceAll(text, s, "***")
		}
	}
	msg := step + ": " + text
	if r := []rune(msg); len(r) > MaxMessage {
		msg = string(r[:MaxMessage-1]) + "…"
	}
	return msg
}

// StartArgs bouwt de argumenten voor `yugabyted` (zonder programmanaam): ["start", "--advertise_address=<ip>",
// "--base_dir=/var/lib/yugabyte", "--master_flags=replication_factor=<rf>"] en bij join != "" er als laatste "--join=<join>" achter.
// ip en join moeten (na het weghalen van een CIDR-achtervoegsel "/24") geldige IP-adressen zijn, rf 1 of 3; anders een fout
// (errors.New("invalid yugabyted start argument")). Neem over uit referentie/fosyxdbm/features/install/yb_logic.go: StartArgs
// (met StripCIDR uit logic.go). Pure functie.
func StartArgs(ip, join string, rf int) ([]string, error) {
	errBad := errors.New("invalid yugabyted start argument")
	if rf != 1 && rf != 3 {
		return nil, errBad
	}
	ipS := stripCIDR(ip)
	if net.ParseIP(ipS) == nil {
		return nil, errBad
	}
	args := []string{
		"start",
		"--advertise_address=" + ipS,
		"--base_dir=/var/lib/yugabyte",
		"--master_flags=replication_factor=" + strconv.Itoa(rf),
	}
	if join != "" {
		joinS := stripCIDR(join)
		if net.ParseIP(joinS) == nil {
			return nil, errBad
		}
		args = append(args, "--join="+joinS)
	}
	return args, nil
}

// stripCIDR haalt spaties rond en een eventueel "/24"-achtervoegsel van een IP af.
func stripCIDR(ip string) string {
	ip = strings.TrimSpace(ip)
	if i := strings.IndexByte(ip, '/'); i >= 0 {
		ip = ip[:i]
	}
	return ip
}
