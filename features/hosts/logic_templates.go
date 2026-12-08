package hosts

import (
	"context"
	"errors"
	"sort"
	"strings"
)

// TemplateVolID maakt het volledige volume-ID van een template: "<storage>:vztmpl/<bestand>".
func TemplateVolID(storage, file string) string {
	return storage + ":vztmpl/" + file
}

// CleanAppliances maakt de catalogus bruikbaar. Geeft een NIEUWE lijst (nooit nil; de invoer blijft ongewijzigd):
// items waarvan Template na strings.TrimSpace leeg is vervallen; items met een Type dat niet "" en niet "lxc" is
// vervallen; bij dubbele Template wint het eerste item; het resultaat is oplopend gesorteerd op Template (sort.Slice).
func CleanAppliances(in []Appliance) []Appliance {
	out := make([]Appliance, 0, len(in))
	seen := make(map[string]bool, len(in))
	for _, a := range in {
		if strings.TrimSpace(a.Template) == "" {
			continue
		}
		if a.Type != "" && a.Type != "lxc" {
			continue
		}
		if seen[a.Template] {
			continue
		}
		seen[a.Template] = true
		out = append(out, a)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Template < out[j].Template })
	return out
}

// FilterTemplates zet catalogusitems om naar TemplateInfo{Naam: a.Template, Versie: a.Version, Omschrijving:
// a.Description, Grootte: int64(a.Size)}. q wordt met strings.TrimSpace getrimd: is q leeg dan blijven alle items,
// anders alleen items waarvan strings.ToLower(a.Template) strings.ToLower(q) bevat (hoofdletterongevoelig, alleen op de
// naam). De volgorde van de invoer blijft; het resultaat is nooit nil.
func FilterTemplates(as []Appliance, q string) []TemplateInfo {
	q = strings.ToLower(strings.TrimSpace(q))
	out := make([]TemplateInfo, 0, len(as))
	for _, a := range as {
		if q != "" && !strings.Contains(strings.ToLower(a.Template), q) {
			continue
		}
		out = append(out, TemplateInfo{
			Naam:         a.Template,
			Versie:       a.Version,
			Omschrijving: a.Description,
			Grootte:      int64(a.Size),
		})
	}
	return out
}

// TemplateStorageNames geeft de namen (Storage) van de rijen met Active == 1 waarvan Content (kommagescheiden, bv.
// "iso,vztmpl,backup") na strings.TrimSpace per element exact "vztmpl" bevat ("vztmpl2" telt niet). Rijen zonder
// naam vervallen. Volgorde blijft; het resultaat is nooit nil.
func TemplateStorageNames(rows []StorageRow) []string {
	out := []string{}
	for _, r := range rows {
		if r.Active != 1 || r.Storage == "" {
			continue
		}
		if hasvztmpl(r.Content) {
			out = append(out, r.Storage)
		}
	}
	return out
}

// hasvztmpl meldt of een kommagescheiden lijst het element "vztmpl" bevat (na trimmen per element).
func hasvztmpl(content string) bool {
	for _, part := range strings.Split(content, ",") {
		if strings.TrimSpace(part) == "vztmpl" {
			return true
		}
	}
	return false
}

// TemplateVolIDs geeft de VolID's van de rijen in een opslag. Rijen met lege VolID vervallen, en rijen waarvan Content
// gevuld is maar niet exact "vztmpl" is (bv. "iso"). Het VOLLEDIGE volume-ID blijft staan. Volgorde blijft; nooit nil.
func TemplateVolIDs(rows []ContentRow) []string {
	out := make([]string, 0, len(rows))
	for _, r := range rows {
		if r.VolID == "" {
			continue
		}
		if r.Content != "" && r.Content != "vztmpl" {
			continue
		}
		out = append(out, r.VolID)
	}
	return out
}

// TemplatePresent is waar als volids het volume TemplateVolID(storage, template) bevat (exacte vergelijking).
func TemplatePresent(volids []string, storage, template string) bool {
	want := TemplateVolID(storage, template)
	for _, v := range volids {
		if v == want {
			return true
		}
	}
	return false
}

// ValidateDownloadInput controleert de downloadinvoer zonder Proxmox. Sleutels: "template" en "storage". Leeg of alleen
// witruimte: "is verplicht". Template: na strings.TrimSpace alleen tekens A-Z a-z 0-9 . _ + - en maximaal 200 tekens
// (dus geen "/", ":" of spatie), anders "is ongeldig: gebruik de bestandsnaam uit de lijst, bv. debian-12-standard_12.7-1_amd64.tar.zst".
// Storage: alleen A-Z a-z 0-9 . _ - en maximaal 100 tekens, anders "is ongeldig: gebruik de naam van een datastore, bv. local".
// Alleen lege velden geven "is verplicht" (niet ook "ongeldig"). Geen fouten: lege, niet-nil map. Meldingen bevatten nooit "; ".
func ValidateDownloadInput(in TemplateDownloadInput) map[string]string {
	okChars := func(s, extra string, max int) bool {
		if len(s) > max {
			return false
		}
		for i := 0; i < len(s); i++ {
			c := s[i]
			switch {
			case c >= 'a' && c <= 'z', c >= 'A' && c <= 'Z', c >= '0' && c <= '9':
			case strings.IndexByte(extra, c) >= 0:
			default:
				return false
			}
		}
		return true
	}

	out := map[string]string{}
	tpl := strings.TrimSpace(in.Template)
	st := strings.TrimSpace(in.Storage)

	if tpl == "" {
		out["template"] = "is verplicht"
	} else if !okChars(tpl, "._+-", 200) {
		out["template"] = "is ongeldig: gebruik de bestandsnaam uit de lijst, bv. debian-12-standard_12.7-1_amd64.tar.zst"
	}

	if st == "" {
		out["storage"] = "is verplicht"
	} else if !okChars(st, "._-", 100) {
		out["storage"] = "is ongeldig: gebruik de naam van een datastore, bv. local"
	}

	return out
}

// CheckDownloadTarget controleert de (al syntactisch geldige) invoer tegen wat Proxmox kent. Met t = strings.TrimSpace(in.Template)
// en s = strings.TrimSpace(in.Storage): staat t niet exact als Template in apps, dan fields["template"] = "is onbekend: kies een
// template uit de lijst"; staat s niet exact in storages, dan fields["storage"] = "is onbekend of niet geschikt voor templates".
// Geen fouten: lege, niet-nil map. Meldingen bevatten nooit "; ".
func CheckDownloadTarget(in TemplateDownloadInput, apps []Appliance, storages []string) map[string]string {
	fields := map[string]string{}
	t := strings.TrimSpace(in.Template)
	s := strings.TrimSpace(in.Storage)

	templateOK := false
	for _, a := range apps {
		if a.Template == t {
			templateOK = true
			break
		}
	}
	if !templateOK {
		fields["template"] = "is onbekend: kies een template uit de lijst"
	}

	storageOK := false
	for _, st := range storages {
		if st == s {
			storageOK = true
			break
		}
	}
	if !storageOK {
		fields["storage"] = "is onbekend of niet geschikt voor templates"
	}

	return fields
}

// TemplateProxmoxError zet een fout van de Adapter om naar een API-fout, zonder de tekst van err over te nemen
// (die kan details van Proxmox bevatten): nil blijft nil; errors.Is(err, ErrTokenInvalid) geeft ErrTemplateRights;
// errors.Is(err, ErrHostUnreachable), context.DeadlineExceeded of context.Canceled geeft ErrHostUnreachable; een fout
// die al ErrTemplateRights, ErrProxmoxFailed of ErrNoKey is blijft zoals ze is; elke andere fout geeft ErrProxmoxFailed.
func TemplateProxmoxError(err error) error {
	if err == nil {
		return nil
	}
	switch {
	case errors.Is(err, ErrTokenInvalid):
		return ErrTemplateRights
	case errors.Is(err, ErrHostUnreachable),
		errors.Is(err, context.DeadlineExceeded),
		errors.Is(err, context.Canceled):
		return ErrHostUnreachable
	case errors.Is(err, ErrTemplateRights):
		return ErrTemplateRights
	case errors.Is(err, ErrProxmoxFailed):
		return ErrProxmoxFailed
	case errors.Is(err, ErrNoKey):
		return ErrNoKey
	default:
		return ErrProxmoxFailed
	}
}
