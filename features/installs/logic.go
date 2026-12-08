package installs

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	"fosyx-platform/features/hosts"
)

// Pure logica: geen database, geen HTTP, geen klok (tijd en sleep worden meegegeven).

// ValidateInstallInput controleert de body. Geeft een map veldnaam -> uitleg; een lege map als alles klopt.
// "host" na strings.TrimSpace(string(in.Host)) leeg: fields["host"] = "is verplicht". "versie" na TrimSpace leeg:
// fields["versie"] = "is verplicht". Verder wordt niets gecontroleerd (bestaan van module/versie/host doet de actie).
func ValidateInstallInput(in InstallInput) map[string]string {
	fields := map[string]string{}
	if strings.TrimSpace(string(in.Host)) == "" {
		fields["host"] = "is verplicht"
	}
	if strings.TrimSpace(in.Versie) == "" {
		fields["versie"] = "is verplicht"
	}
	return fields
}

// ResolveHost zoekt de host die ref aanwijst. ref wordt met TrimSpace schoongemaakt; leeg: (Host{}, false).
// Is ref een positief geheel getal (strconv.ParseInt) en heeft een host dat ID, dan die host. Anders de eerste host
// waarvan Name hoofdletterongevoelig (strings.EqualFold) gelijk is aan ref. Niets gevonden: (hosts.Host{}, false).
func ResolveHost(hs []hosts.Host, ref string) (hosts.Host, bool) {
	ref = strings.TrimSpace(ref)
	if ref == "" {
		return hosts.Host{}, false
	}
	if id, err := strconv.ParseInt(ref, 10, 64); err == nil && id > 0 {
		for _, h := range hs {
			if h.ID == id {
				return h, true
			}
		}
	}
	for _, h := range hs {
		if strings.EqualFold(h.Name, ref) {
			return h, true
		}
	}
	return hosts.Host{}, false
}

// FindActive zoekt in list (installaties van één module) een installatie voor hostID waarvan de status StatusWacht,
// StatusBezig of StatusKlaar is. Zijn er meer, dan die met het hoogste ID. StatusMislukt telt niet mee, en een andere
// host ook niet. Niets gevonden: (Installation{}, false).
func FindActive(list []Installation, hostID int64) (Installation, bool) {
	var best Installation
	found := false
	for _, v := range list {
		if v.HostID != hostID {
			continue
		}
		if v.Status != StatusWacht && v.Status != StatusBezig && v.Status != StatusKlaar {
			continue
		}
		if !found || v.ID > best.ID {
			best = v
			found = true
		}
	}
	return best, found
}

// LatestInstallation kiest uit list (installaties van één module): is id > 0 dan de installatie met dat ID
// (niet aanwezig: (Installation{}, false)); anders de installatie met het hoogste ID (lege lijst: false).
func LatestInstallation(list []Installation, id int64) (Installation, bool) {
	if id > 0 {
		for _, v := range list {
			if v.ID == id {
				return v, true
			}
		}
		return Installation{}, false
	}
	if len(list) == 0 {
		return Installation{}, false
	}
	best := list[0]
	for _, v := range list[1:] {
		if v.ID > best.ID {
			best = v
		}
	}
	return best, true
}

// WaitHealthy roept check hoogstens attempts keer aan (attempts < 1 telt als 1). Per poging n (vanaf 1): is ctx.Err() != nil
// dan die fout teruggeven zonder check aan te roepen; check(ctx) == nil geeft nil. Bij een fout van check: onFail(n, err) (als
// onFail niet nil is) en, behalve na de laatste poging, sleep(ctx, interval); geeft sleep een fout, dan die fout teruggeven.
// Na de laatste mislukte poging: fmt.Errorf("/health antwoordde na %d pogingen niet met 200: %v", attempts, laatsteFout).
func WaitHealthy(ctx context.Context, attempts int, interval time.Duration,
	check func(ctx context.Context) error,
	sleep func(ctx context.Context, d time.Duration) error,
	onFail func(attempt int, err error)) error {
	if attempts < 1 {
		attempts = 1
	}
	var last error
	for n := 1; n <= attempts; n++ {
		if err := ctx.Err(); err != nil {
			return err
		}
		err := check(ctx)
		if err == nil {
			return nil
		}
		last = err
		if onFail != nil {
			onFail(n, err)
		}
		if n < attempts {
			if serr := sleep(ctx, interval); serr != nil {
				return serr
			}
		}
	}
	return fmt.Errorf("/health antwoordde na %d pogingen niet met 200: %v", attempts, last)
}

// BuildSpec maakt de containerspecificatie. slug := module in kleine letters, elk teken buiten a-z0-9 wordt '-', herhaalde
// '-' worden één '-', geen '-' aan begin of einde; leeg: "module". Hostname = "fosyx-" + slug, afgekapt op 63 tekens (daarna
// een eventuele '-' aan het eind weg). Template = TemplateStorage + ":vztmpl/fosyx-" + slug + "-" + version + ".tar.zst".
// Storage = d.RootfsStorage, Bridge = d.Bridge; lege TemplateStorage/RootfsStorage/Bridge worden "local", "local-lvm",
// "vmbr0". Cores, MemoryMB, DiskGB = DefaultCores, DefaultMemoryMB, DefaultDiskGB.
// Description = "Fosyx module " + module + " " + version + " (beheerd door Fosyx Core)".
func BuildSpec(module, version string, d SpecDefaults) ProvisionSpec {
	var b strings.Builder
	dash := true // true zolang het laatste geschreven teken een '-' is of er nog niets staat
	for _, r := range strings.ToLower(module) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
			dash = false
		} else if !dash {
			b.WriteByte('-')
			dash = true
		}
	}
	slug := strings.TrimSuffix(b.String(), "-")
	if slug == "" {
		slug = "module"
	}

	host := "fosyx-" + slug
	if len(host) > 63 {
		host = host[:63]
	}
	host = strings.TrimSuffix(host, "-")

	tplStorage := d.TemplateStorage
	if tplStorage == "" {
		tplStorage = "local"
	}
	rootfs := d.RootfsStorage
	if rootfs == "" {
		rootfs = "local-lvm"
	}
	bridge := d.Bridge
	if bridge == "" {
		bridge = "vmbr0"
	}

	return ProvisionSpec{
		Hostname:    host,
		Template:    tplStorage + ":vztmpl/fosyx-" + slug + "-" + version + ".tar.zst",
		Storage:     rootfs,
		Bridge:      bridge,
		Cores:       DefaultCores,
		MemoryMB:    DefaultMemoryMB,
		DiskGB:      DefaultDiskGB,
		Description: "Fosyx module " + module + " " + version + " (beheerd door Fosyx Core)",
	}
}

// StepProgress geeft het voortgangspercentage bij het BEGIN van een stap: container aanmaken 10, installeren 40,
// starten 60, health-check 80; een onbekende stap 0.
func StepProgress(step string) int {
	switch step {
	case StepCreate:
		return 10
	case StepInstall:
		return 40
	case StepStart:
		return 60
	case StepHealth:
		return 80
	}
	return 0
}

// HealthURL is de /health-URL van een module met basisadres base (zonder slash aan het eind).
func HealthURL(base string) string {
	return strings.TrimRight(base, "/") + "/health"
}

// ParseLog leest het opgeslagen log (JSON-lijst). Leeg of onleesbaar geeft een lege, niet-nil lijst.
func ParseLog(logJSON string) []LogLine {
	lines := []LogLine{}
	if logJSON == "" {
		return lines
	}
	if err := json.Unmarshal([]byte(logJSON), &lines); err != nil || lines == nil {
		return []LogLine{}
	}
	return lines
}

// AppendLog voegt line toe aan het opgeslagen log en geeft de nieuwe JSON-tekst (bij een fout het oude log).
func AppendLog(logJSON string, line LogLine) string {
	b, err := json.Marshal(append(ParseLog(logJSON), line))
	if err != nil {
		return logJSON
	}
	return string(b)
}

// ToView zet een opgeslagen installatie om naar het antwoord. Voortgang wordt begrensd op 0-100; Log is nooit nil.
func ToView(in Installation) InstallView {
	p := in.Progress
	if p < 0 {
		p = 0
	}
	if p > 100 {
		p = 100
	}
	return InstallView{
		ID: in.ID, Module: in.Module, Versie: in.Version, Host: in.HostID, Status: in.Status, Stap: in.Step,
		Voortgang: p, Log: ParseLog(in.LogJSON), Aangemaakt: in.CreatedAt, Bijgewerkt: in.UpdatedAt,
	}
}
