package modules

import (
	"encoding/json"
	"fmt"
	"strings"
)

// Pure logica: geen database, geen HTTP. Namen worden altijd hoofdletterongevoeld vergeleken (strings.EqualFold);
// de geïnstalleerd-set (InstalledSet) heeft kleine letters (strings.ToLower) als sleutel.

// semverChars meldt of s niet leeg is en alleen uit [0-9A-Za-z.-] bestaat.
func semverChars(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		ok := c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c == '.' || c == '-'
		if !ok {
			return false
		}
	}
	return true
}

// semverNumber meldt of s een getal zonder voorloopnul is (0 mag).
func semverNumber(s string) bool {
	if s == "" || (len(s) > 1 && s[0] == '0') {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

// IsSemver meldt of s een geldige semver is: MAJOR.MINOR.PATCH met getallen zonder voorloopnul (0 mag),
// optioneel "-prerelease" en/of "+build" (tekens [0-9A-Za-z.-]). Voorbeelden geldig: "1.0.0", "0.1.0-rc.1", "2.3.4+b5".
// Ongeldig: "", "1.0", "v1.0.0", "01.0.0", "1.0.0-".
func IsSemver(s string) bool {
	if i := strings.IndexByte(s, '+'); i >= 0 {
		if !semverChars(s[i+1:]) {
			return false
		}
		s = s[:i]
	}
	if i := strings.IndexByte(s, '-'); i >= 0 {
		if !semverChars(s[i+1:]) {
			return false
		}
		s = s[:i]
	}
	parts := strings.Split(s, ".")
	if len(parts) != 3 {
		return false
	}
	for _, p := range parts {
		if !semverNumber(p) {
			return false
		}
	}
	return true
}

// ValidateCatalog controleert de catalogus en geeft de eerste fout (nil als alles klopt). Controles in deze volgorde,
// per module in catalogusvolgorde: lege naam; dubbele naam (hoofdletterongevoelig): `dubbele module "X"`;
// ongeldige versie (IsSemver): `module "X": ongeldige versie "v"`; edities leeg of anders dan "CE"/"EE":
// `module "X": ongeldige editie "v"`. Daarna per module de afhankelijkheden: onbekende naam (hoofdletterongevoelig)
// -> `module "X": onbekende afhankelijkheid "Y"`; verwijzing naar zichzelf telt als kring. Tot slot kringdetectie
// (DFS): foutmelding `afhankelijkheidskring: A -> B -> A` (de namen van de kring, begin en eind gelijk).
func ValidateCatalog(c []CatalogEntry) error {
	known := make(map[string]string, len(c))
	for _, m := range c {
		if m.Naam == "" {
			return fmt.Errorf("lege naam")
		}
		key := strings.ToLower(m.Naam)
		if _, ok := known[key]; ok {
			return fmt.Errorf("dubbele module %q", m.Naam)
		}
		known[key] = m.Naam
		if !IsSemver(m.Versie) {
			return fmt.Errorf("module %q: ongeldige versie %q", m.Naam, m.Versie)
		}
		if len(m.Edities) == 0 {
			return fmt.Errorf("module %q: ongeldige editie %q", m.Naam, "")
		}
		for _, ed := range m.Edities {
			if ed != "CE" && ed != "EE" {
				return fmt.Errorf("module %q: ongeldige editie %q", m.Naam, ed)
			}
		}
	}

	deps := make(map[string][]string, len(c))
	for _, m := range c {
		key := strings.ToLower(m.Naam)
		for _, d := range m.Afhankelijkheden {
			dk := strings.ToLower(d)
			if _, ok := known[dk]; !ok {
				return fmt.Errorf("module %q: onbekende afhankelijkheid %q", m.Naam, d)
			}
			deps[key] = append(deps[key], dk)
		}
	}

	const (
		wit = iota
		grijs
		zwart
	)
	kleur := make(map[string]int, len(c))
	var stapel []string

	var dfs func(string) error
	dfs = func(key string) error {
		kleur[key] = grijs
		stapel = append(stapel, known[key])
		for _, dk := range deps[key] {
			if kleur[dk] == grijs {
				naam := known[dk]
				i := 0
				for j, s := range stapel {
					if s == naam {
						i = j
						break
					}
				}
				kring := append(append([]string{}, stapel[i:]...), naam)
				return fmt.Errorf("afhankelijkheidskring: %s", strings.Join(kring, " -> "))
			}
			if kleur[dk] == wit {
				if err := dfs(dk); err != nil {
					return err
				}
			}
		}
		stapel = stapel[:len(stapel)-1]
		kleur[key] = zwart
		return nil
	}

	for _, m := range c {
		key := strings.ToLower(m.Naam)
		if kleur[key] == wit {
			if err := dfs(key); err != nil {
				return err
			}
		}
	}
	return nil
}

// ParseCatalog decodeert JSON (een lijst van CatalogEntry) en roept ValidateCatalog aan. Ongeldige JSON geeft een
// fout die met "catalogus: " begint; een validatiefout wordt ook met "catalogus: " omwikkeld (fmt.Errorf("catalogus: %w", err)).
// Een lege lijst is geldig. Geef bij succes de lijst terug met nil-lijsten (Edities, Afhankelijkheden) vervangen door lege.
func ParseCatalog(data []byte) ([]CatalogEntry, error) {
	var c []CatalogEntry
	if err := json.Unmarshal(data, &c); err != nil {
		return nil, fmt.Errorf("catalogus: %w", err)
	}
	if err := ValidateCatalog(c); err != nil {
		return nil, fmt.Errorf("catalogus: %w", err)
	}
	for i := range c {
		if c[i].Edities == nil {
			c[i].Edities = []string{}
		}
		if c[i].Afhankelijkheden == nil {
			c[i].Afhankelijkheden = []string{}
		}
	}
	return c, nil
}

// FindModule zoekt een module op naam, hoofdletterongevoelig, en geeft de entry met de naam zoals in de catalogus.
func FindModule(c []CatalogEntry, naam string) (CatalogEntry, bool) {
	naam = strings.ToLower(naam)
	for _, e := range c {
		if strings.ToLower(e.Naam) == naam {
			return e, true
		}
	}
	return CatalogEntry{}, false
}

// InstalledSet maakt uit de opgeslagen rijen een set: sleutel strings.ToLower(row.Name), waarde true.
func InstalledSet(rows []InstalledModule) map[string]bool {
	set := make(map[string]bool, len(rows))
	for _, row := range rows {
		set[strings.ToLower(row.Name)] = true
	}
	return set
}

// ResolveInstall bepaalt wat er geïnstalleerd moet worden om `naam` te installeren. `installed` is de set uit
// InstalledSet. Resultaat: order = niet-geïnstalleerde modules, afhankelijkheden eerst (diepste eerst, DFS-postorde in
// de volgorde van Afhankelijkheden), de module zelf als laatste, nooit dubbel; missing = order zonder de module zelf
// (altijd niet-nil, lege slice als leeg). Een reeds geïnstalleerde afhankelijkheid komt niet in order en haar eigen
// afhankelijkheden worden niet bekeken. Is de module zelf al geïnstalleerd, dan blijft order met alleen de module zelf
// (de aanroeper toont geinstalleerd=true) en missing leeg. Onbekende `naam` of onbekende afhankelijkheid ->
// fout `onbekende module "X"`; een kring -> fout `afhankelijkheidskring: A -> B -> A`. Namen in order zijn die van de catalogus.
func ResolveInstall(c []CatalogEntry, naam string, installed map[string]bool) (order, missing []string, err error) {
	root, ok := FindModule(c, naam)
	if !ok {
		return nil, nil, fmt.Errorf("onbekende module %q", naam)
	}
	if installed[strings.ToLower(root.Naam)] {
		return []string{root.Naam}, []string{}, nil
	}

	state := map[string]int{}
	var path []string
	var visit func(CatalogEntry) error
	visit = func(e CatalogEntry) error {
		key := strings.ToLower(e.Naam)
		switch state[key] {
		case 2:
			return nil
		case 1:
			i := 0
			for i < len(path) && !strings.EqualFold(path[i], e.Naam) {
				i++
			}
			cyc := append(append([]string{}, path[i:]...), e.Naam)
			return fmt.Errorf("afhankelijkheidskring: %s", strings.Join(cyc, " -> "))
		}
		state[key] = 1
		path = append(path, e.Naam)
		for _, depNaam := range e.Afhankelijkheden {
			dep, ok := FindModule(c, depNaam)
			if !ok {
				return fmt.Errorf("onbekende module %q", depNaam)
			}
			if installed[strings.ToLower(dep.Naam)] {
				continue
			}
			if err := visit(dep); err != nil {
				return err
			}
		}
		path = path[:len(path)-1]
		state[key] = 2
		order = append(order, e.Naam)
		return nil
	}
	if err = visit(root); err != nil {
		return nil, nil, err
	}
	if len(order) == 1 {
		return order, []string{}, nil
	}
	return order, order[:len(order)-1], nil
}

// NotInstallableReason geeft "" als e.MVPKlaar true is, anders MsgNotMVPReady.
func NotInstallableReason(e CatalogEntry) string {
	if e.MVPKlaar {
		return ""
	}
	return MsgNotMVPReady
}

// BuildModuleView maakt de API-view van e: velden uit e (lijsten nooit nil), Geinstalleerd = installed[lower(naam)],
// Installeerbaar = e.MVPKlaar, Reden = NotInstallableReason(e), Ontbrekend en Installatievolgorde uit
// ResolveInstall(c, e.Naam, installed). Een fout van ResolveInstall wordt teruggegeven.
func BuildModuleView(c []CatalogEntry, e CatalogEntry, installed map[string]bool) (ModuleView, error) {
	order, missing, err := ResolveInstall(c, e.Naam, installed)
	if err != nil {
		return ModuleView{}, err
	}
	edities := e.Edities
	if edities == nil {
		edities = []string{}
	}
	deps := e.Afhankelijkheden
	if deps == nil {
		deps = []string{}
	}
	if order == nil {
		order = []string{}
	}
	if missing == nil {
		missing = []string{}
	}
	return ModuleView{
		Naam:                e.Naam,
		Versie:              e.Versie,
		Beschrijving:        e.Beschrijving,
		Edities:             edities,
		Afhankelijkheden:    deps,
		MVPKlaar:            e.MVPKlaar,
		Geinstalleerd:       installed[strings.ToLower(e.Naam)],
		Installeerbaar:      e.MVPKlaar,
		Reden:               NotInstallableReason(e),
		Ontbrekend:          missing,
		Installatievolgorde: order,
	}, nil
}

// BuildModulePage maakt de pagina: een view per catalogusmodule in catalogusvolgorde, Items nooit nil, Total = len(c).
// Een module waarvan BuildModuleView faalt wordt overgeslagen (komt niet voor bij een gevalideerde catalogus).
func BuildModulePage(c []CatalogEntry, installed map[string]bool) ModulePage {
	items := make([]ModuleView, 0, len(c))
	for _, entry := range c {
		view, err := BuildModuleView(c, entry, installed)
		if err != nil {
			continue
		}
		items = append(items, view)
	}
	return ModulePage{Items: items, Total: len(c)}
}
