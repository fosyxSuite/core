package licensecheck

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io/fs"
	"path"
	"sort"
	"strings"
	"time"
	"unicode/utf8"
)

// NormalizeLicense maakt van een licentietekst een SPDX-id. Verwijder spaties rondom; hoofdletterongevoelig; aliassen:
// "Apache 2.0"/"Apache-2"/"Apache License 2.0"->"Apache-2.0", "BSD"/"BSD-3"/"New BSD"->"BSD-3-Clause", "BSD-2"/"Simplified BSD"
// ->"BSD-2-Clause", "Expat"->"MIT", "CC0"->"CC0-1.0", "AGPL-3.0"/"AGPL-3.0-only"/"AGPL-3.0-or-later" blijven zoals geschreven
// (behalve hoofdletters), "GPL-2.0+"->"GPL-2.0-or-later", "BUSL"/"BSL-1.1"->"BUSL-1.1". Onbekende tekst ongewijzigd (getrimd).
func NormalizeLicense(s string) string {
	trimmed := strings.TrimSpace(s)
	aliases := map[string]string{
		"mit":                "MIT",
		"expat":              "MIT",
		"apache 2.0":         "Apache-2.0",
		"apache-2.0":         "Apache-2.0",
		"apache-2":           "Apache-2.0",
		"apache license 2.0": "Apache-2.0",
		"bsd":                "BSD-3-Clause",
		"bsd-3":              "BSD-3-Clause",
		"bsd-3-clause":       "BSD-3-Clause",
		"new bsd":            "BSD-3-Clause",
		"bsd-2":              "BSD-2-Clause",
		"bsd-2-clause":       "BSD-2-Clause",
		"simplified bsd":     "BSD-2-Clause",
		"cc0":                "CC0-1.0",
		"cc0-1.0":            "CC0-1.0",
		"gpl-2.0+":           "GPL-2.0-or-later",
		"busl":               "BUSL-1.1",
		"bsl-1.1":            "BUSL-1.1",
		"busl-1.1":           "BUSL-1.1",
	}
	key := strings.ToLower(trimmed)
	if canon, ok := aliases[key]; ok {
		return canon
	}
	switch key {
	case "agpl-3.0", "agpl-3.0-only", "agpl-3.0-or-later":
		return strings.ToUpper(key)
	}
	return trimmed
}

// ClassifyLicense geeft de klasse van een SPDX-id of -expressie. Leeg/"NOASSERTION"/"UNKNOWN"/"NONE" -> ClassUnknown.
// Expressie met haakjes en OR/AND (hoofdletterongevoelig): OR = beste van de alternatieven (allowed > unknown > blocked),
// AND = slechtste van de delen (blocked > unknown > allowed). Een los id: in AllowedLicenses (na NormalizeLicense) -> allowed;
// een bekende andere licentie (GPL-*, AGPL-*, LGPL-*, MPL-*, EPL-*, CDDL-*, EUPL-*, OSL-*, SSPL-*, BUSL-*, Elastic-*, Commons-Clause,
// Confluent-*, RSAL, enz.) -> blocked; alles wat we niet kennen -> unknown. "WITH exception"-delen worden genegeerd.
func ClassifyLicense(expr string) Class {
	rank := map[Class]int{ClassBlocked: 0, ClassUnknown: 1, ClassAllowed: 2}

	leaf := func(id string) Class {
		id = strings.TrimSpace(id)
		switch strings.ToUpper(id) {
		case "", "NOASSERTION", "UNKNOWN", "NONE":
			return ClassUnknown
		}
		n := NormalizeLicense(id)
		for _, a := range AllowedLicenses {
			if strings.EqualFold(a, n) {
				return ClassAllowed
			}
		}
		u := strings.ToUpper(n)
		for _, p := range []string{"GPL-", "AGPL-", "LGPL-", "MPL-", "EPL-", "CDDL-", "EUPL-", "OSL-", "SSPL-", "BUSL-", "ELASTIC-", "CONFLUENT-", "COMMONS-CLAUSE", "RSAL"} {
			if strings.HasPrefix(u, p) {
				return ClassBlocked
			}
		}
		return ClassUnknown
	}

	toks := strings.Fields(strings.NewReplacer("(", " ( ", ")", " ) ").Replace(expr))
	pos := 0

	isOp := func(op string) bool {
		return pos < len(toks) && strings.EqualFold(toks[pos], op)
	}

	var parseOr func() (Class, bool)

	atom := func() (Class, bool) {
		if pos >= len(toks) {
			return "", false
		}
		t := toks[pos]
		if t == "(" {
			pos++
			c, ok := parseOr()
			if !ok || pos >= len(toks) || toks[pos] != ")" {
				return "", false
			}
			pos++
			return c, true
		}
		if t == ")" || strings.EqualFold(t, "AND") || strings.EqualFold(t, "OR") || strings.EqualFold(t, "WITH") {
			return "", false
		}
		pos++
		if isOp("WITH") {
			pos++ // WITH-keyword
			if pos >= len(toks) {
				return "", false
			}
			pos++ // exception-id wordt genegeerd
		}
		return leaf(t), true
	}

	parseAnd := func() (Class, bool) {
		c, ok := atom()
		if !ok {
			return "", false
		}
		for isOp("AND") {
			pos++
			d, ok := atom()
			if !ok {
				return "", false
			}
			if rank[d] < rank[c] {
				c = d
			}
		}
		return c, true
	}

	parseOr = func() (Class, bool) {
		c, ok := parseAnd()
		if !ok {
			return "", false
		}
		for isOp("OR") {
			pos++
			d, ok := parseAnd()
			if !ok {
				return "", false
			}
			if rank[d] > rank[c] {
				c = d
			}
		}
		return c, true
	}

	if len(toks) == 0 {
		return ClassUnknown
	}
	c, ok := parseOr()
	if !ok || pos != len(toks) {
		return ClassUnknown
	}
	return c
}

// DetectLicenseText herkent de licentie uit de tekst van een LICENSE-bestand en geeft het SPDX-id, of "" als niets herkend is.
// Herken aan kenmerkende zinnen (hoofdletterongevoelig, witruimte genormaliseerd): MIT ("permission is hereby granted, free of
// charge"), Apache-2.0 ("apache license" + "version 2.0"), BSD-3 (redistribution... + "neither the name"), BSD-2 (redistribution
// zonder die clausule), ISC ("permission to use, copy, modify, and/or distribute"), 0BSD, Zlib ("this software is provided 'as-is'"
// + "altered source versions"), Unlicense ("this is free and unencumbered software"), CC0 ("cc0 1.0 universal"), AGPL ("gnu affero
// general public license"), LGPL ("gnu lesser general public license"), GPL ("gnu general public license" met versie), MPL-2.0
// ("mozilla public license" + "2.0"), EPL, SSPL ("server side public license"), BUSL ("business source license"), Elastic.
// Controleer AGPL/LGPL/MPL/SSPL/BUSL vóór GPL en MIT, zodat een licentie die een andere noemt niet verkeerd matcht.
func DetectLicenseText(text string) string {
	t := strings.ToLower(strings.Join(strings.Fields(text), " "))
	has := func(parts ...string) bool {
		for _, p := range parts {
			if !strings.Contains(t, p) {
				return false
			}
		}
		return true
	}

	if has("gnu affero general public license") {
		return "AGPL-3.0"
	}
	if has("gnu lesser general public license") {
		if has("version 3") {
			return "LGPL-3.0"
		}
		return "LGPL-2.1"
	}
	if has("mozilla public license", "2.0") {
		return "MPL-2.0"
	}
	if has("server side public license") {
		return "SSPL-1.0"
	}
	if has("business source license") {
		return "BUSL-1.1"
	}
	if has("elastic license") {
		return "Elastic-2.0"
	}
	if has("eclipse public license") {
		if has("2.0") {
			return "EPL-2.0"
		}
		if has("1.0") {
			return "EPL-1.0"
		}
	}
	if has("gnu general public license") {
		if has("version 3") {
			return "GPL-3.0"
		}
		if has("version 2") {
			return "GPL-2.0"
		}
	}
	if has("apache license", "version 2.0") {
		return "Apache-2.0"
	}
	if has("redistribution", "neither the name") {
		return "BSD-3-Clause"
	}
	if has("redistribution") {
		return "BSD-2-Clause"
	}
	if has("this software is provided 'as-is'", "altered source versions") {
		return "Zlib"
	}
	if has("permission to use, copy, modify, and/or distribute") {
		if has("provided that the above copyright notice") {
			return "ISC"
		}
		return "0BSD"
	}
	if has("this is free and unencumbered software") {
		return "Unlicense"
	}
	if has("cc0 1.0 universal") {
		return "CC0-1.0"
	}
	if has("permission is hereby granted, free of charge") {
		return "MIT"
	}
	return ""
}

// ParseGoMod leest go.mod: alle require-regels (blok en enkelvoudig, ook "// indirect"). Geeft Dependency{Module, Version,
// Source: SourceGo} in de volgorde van het bestand, zonder licentie. Commentaar en andere directives negeren.
// Fout bij een require-regel zonder versie.
func ParseGoMod(data []byte) ([]Dependency, error) {
	var deps []Dependency
	block := ""

	spec := func(s string) error {
		f := strings.Fields(s)
		if len(f) < 2 {
			return fmt.Errorf("go.mod: require-regel zonder versie: %q", s)
		}
		deps = append(deps, Dependency{Module: f[0], Version: f[1], Source: SourceGo})
		return nil
	}

	for _, raw := range strings.Split(string(data), "\n") {
		code := strings.TrimSpace(raw)
		if i := strings.Index(code, "//"); i >= 0 {
			code = strings.TrimSpace(code[:i])
		}
		if code == "" {
			continue
		}

		if block != "" {
			if code == ")" {
				block = ""
				continue
			}
			if block == "require" {
				if err := spec(code); err != nil {
					return nil, err
				}
			}
			continue
		}

		if rest := strings.TrimPrefix(code, "require"); rest != code && (rest == "" || rest[0] == ' ' || rest[0] == '\t' || rest[0] == '(') {
			rest = strings.TrimSpace(rest)
			switch {
			case rest == "(":
				block = "require"
			case rest == "":
				// lege require-regel: negeren
			default:
				if err := spec(rest); err != nil {
					return nil, err
				}
			}
			continue
		}

		if strings.HasSuffix(code, "(") {
			block = "other"
		}
	}

	return deps, nil
}

// ParseSBOM leest een CycloneDX-JSON SBOM: per component (ook genest in "components") Module=name, Version=version,
// License = licenses[].license.id, anders licenses[].license.name, anders licenses[].expression (meerdere: samenvoegen met
// " AND "); geen licentie -> "". Source: type "container" -> SourceImage; purl die met "pkg:npm/" begint -> SourceNPM; anders
// SourceGo. Ongeldige JSON -> fout.
func ParseSBOM(data []byte) ([]Dependency, error) {
	type license struct {
		License struct {
			ID   string `json:"id"`
			Name string `json:"name"`
		} `json:"license"`
		Expression string `json:"expression"`
	}
	type component struct {
		Type       string      `json:"type"`
		Name       string      `json:"name"`
		Version    string      `json:"version"`
		Purl       string      `json:"purl"`
		Licenses   []license   `json:"licenses"`
		Components []component `json:"components"`
	}
	var doc struct {
		Components []component `json:"components"`
	}
	if err := json.Unmarshal(data, &doc); err != nil {
		return nil, err
	}

	deps := []Dependency{}
	var walk func(comps []component)
	walk = func(comps []component) {
		for _, c := range comps {
			var parts []string
			for _, l := range c.Licenses {
				v := l.License.ID
				if v == "" {
					v = l.License.Name
				}
				if v == "" {
					v = l.Expression
				}
				if v != "" {
					parts = append(parts, v)
				}
			}

			src := SourceGo
			switch {
			case c.Type == "container":
				src = SourceImage
			case strings.HasPrefix(c.Purl, "pkg:npm/"):
				src = SourceNPM
			}

			deps = append(deps, Dependency{
				Module:  c.Name,
				Version: c.Version,
				License: strings.Join(parts, " AND "),
				Source:  src,
			})
			walk(c.Components)
		}
	}
	walk(doc.Components)
	return deps, nil
}

// ParsePackageLock leest package-lock.json (lockfileVersion 2/3, sleutel "packages"): per sleutel die "node_modules/" bevat
// Module = deel na de LAATSTE "node_modules/", Version, License uit het veld "license" (string; of object {type}); Source
// SourceNPM. De root ("") overslaan. Sorteer op Module. Ongeldige JSON -> fout.
func ParsePackageLock(data []byte) ([]Dependency, error) {
	var lock struct {
		Packages map[string]struct {
			Version string          `json:"version"`
			License json.RawMessage `json:"license"`
		} `json:"packages"`
	}
	if err := json.Unmarshal(data, &lock); err != nil {
		return nil, err
	}
	const marker = "node_modules/"
	var deps []Dependency
	for key, pkg := range lock.Packages {
		idx := strings.LastIndex(key, marker)
		if idx < 0 {
			continue
		}
		module := key[idx+len(marker):]
		if module == "" {
			continue
		}
		deps = append(deps, Dependency{
			Module:  module,
			Version: pkg.Version,
			License: lockLicenseText(pkg.License),
			Source:  SourceNPM,
		})
	}
	sort.Slice(deps, func(i, j int) bool {
		if deps[i].Module != deps[j].Module {
			return deps[i].Module < deps[j].Module
		}
		return deps[i].Version < deps[j].Version
	})
	return deps, nil
}

// lockLicenseText haalt de licentietekst uit een JSON-waarde: een string, of een object met "type"; anders leeg.
func lockLicenseText(raw json.RawMessage) string {
	var s string
	if json.Unmarshal(raw, &s) == nil {
		return s
	}
	var obj struct {
		Type string `json:"type"`
	}
	if json.Unmarshal(raw, &obj) == nil {
		return obj.Type
	}
	return ""
}

// ParseConfig leest licenses.json. Lege invoer (len==0 na trim) -> lege Config. Elke uitzondering moet Module, Reason en Date
// (YYYY-MM-DD) hebben; anders fout die de module noemt ("exception for X: reason required"). Ongeldige JSON -> fout.
func ParseConfig(data []byte) (Config, error) {
	if len(bytes.TrimSpace(data)) == 0 {
		return Config{}, nil
	}

	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return Config{}, fmt.Errorf("licenses.json: ongeldige JSON: %w", err)
	}

	for i, ex := range cfg.Exceptions {
		name := strings.TrimSpace(ex.Module)
		if name == "" {
			return Config{}, fmt.Errorf("exception %d: module required", i)
		}
		if strings.TrimSpace(ex.Reason) == "" {
			return Config{}, fmt.Errorf("exception for %s: reason required", name)
		}
		if _, err := time.Parse("2006-01-02", strings.TrimSpace(ex.Date)); err != nil {
			return Config{}, fmt.Errorf("exception for %s: date must be YYYY-MM-DD", name)
		}
	}

	return cfg, nil
}

// ModCacheDir geeft de map van een module in de Go-modulecache, relatief aan de cache-root: "<escaped module>@<version>".
// Hoofdletters in het pad worden "!" + kleine letter (github.com/Azure/x -> github.com/!azure/x).
func ModCacheDir(module, version string) string {
	var b strings.Builder
	for i := 0; i < len(module); i++ {
		c := module[i]
		if c >= 'A' && c <= 'Z' {
			b.WriteByte('!')
			b.WriteByte(c + ('a' - 'A'))
		} else {
			b.WriteByte(c)
		}
	}
	return b.String() + "@" + version
}

// ResolveGoLicenses vult License voor Go-afhankelijkheden zonder licentie. fsys is de root van de modulecache (os.DirFS).
// Zoek in ModCacheDir(...) de bestanden LICENSE, LICENSE.md, LICENSE.txt, COPYING, COPYING.md, UNLICENSE (in die volgorde,
// hoofdletterongevoelig) en zet DetectLicenseText van de eerste die iets herkent. Niet gevonden: License blijft "". Andere
// bronnen en deps met al een licentie laat je ongemoeid. Geeft een nieuwe slice.
func ResolveGoLicenses(deps []Dependency, fsys fs.FS) []Dependency {
	out := make([]Dependency, len(deps))
	copy(out, deps)
	for i := range out {
		d := &out[i]
		if d.Source != SourceGo || d.License != "" {
			continue
		}
		if lic := goLicenseFromDir(fsys, ModCacheDir(d.Module, d.Version)); lic != "" {
			d.License = lic
		}
	}
	return out
}

// goLicenseFromDir zoekt in dir naar de licentiebestanden (in volgorde, hoofdletterongevoelig) en geeft de eerste herkende SPDX-id.
func goLicenseFromDir(fsys fs.FS, dir string) string {
	if fsys == nil {
		return ""
	}
	entries, err := fs.ReadDir(fsys, dir)
	if err != nil {
		return ""
	}
	for _, want := range []string{"LICENSE", "LICENSE.md", "LICENSE.txt", "COPYING", "COPYING.md", "UNLICENSE"} {
		for _, e := range entries {
			if e.IsDir() || !strings.EqualFold(e.Name(), want) {
				continue
			}
			data, err := fs.ReadFile(fsys, path.Join(dir, e.Name()))
			if err != nil {
				continue
			}
			if id := DetectLicenseText(string(data)); id != "" {
				return id
			}
		}
	}
	return ""
}

// MergeDeps voegt lijsten samen, ontdubbeld op Module+Version; bij dubbel wint de eerste mét licentie. Volgorde: eerste voorkomen.
func MergeDeps(lists ...[]Dependency) []Dependency {
	type key struct{ module, version string }
	var out []Dependency
	index := make(map[key]int)
	for _, list := range lists {
		for _, d := range list {
			k := key{d.Module, d.Version}
			i, seen := index[k]
			if !seen {
				index[k] = len(out)
				out = append(out, d)
				continue
			}
			if out[i].License == "" && d.License != "" {
				out[i] = d
			}
		}
	}
	return out
}

// Evaluate beoordeelt elke dep, in invoervolgorde. Class = ClassifyLicense(dep.License). Staat de module in cfg.Exceptions
// (exacte naam) dan Verdict VerdictException (ook als hij toegestaan is niet: dan gewoon OK) en Note "reden (datum)" — alleen
// voor klasse blocked of unknown. Anders allowed -> OK, blocked -> GEBLOKKEERD, unknown -> ONBEKEND.
func Evaluate(deps []Dependency, cfg Config) []Result {
	exc := make(map[string]Exception, len(cfg.Exceptions))
	for _, e := range cfg.Exceptions {
		if _, ok := exc[e.Module]; !ok {
			exc[e.Module] = e
		}
	}
	results := make([]Result, 0, len(deps))
	for _, d := range deps {
		r := Result{Dep: d, Class: ClassifyLicense(d.License)}
		switch r.Class {
		case ClassAllowed:
			r.Verdict = VerdictOK
		case ClassBlocked:
			r.Verdict = VerdictBlocked
		default:
			r.Verdict = VerdictUnknown
		}
		if r.Class != ClassAllowed {
			if e, ok := exc[d.Module]; ok {
				r.Verdict = VerdictException
				r.Note = e.Reason + " (" + e.Date + ")"
			}
		}
		results = append(results, r)
	}
	return results
}

// ExitCode: 1 als er een Result met VerdictBlocked is, of (strict) met VerdictUnknown; anders 0.
func ExitCode(results []Result, strict bool) int {
	for _, r := range results {
		if r.Verdict == VerdictBlocked {
			return 1
		}
		if strict && r.Verdict == VerdictUnknown {
			return 1
		}
	}
	return 0
}

// FormatTable maakt een tekstuele tabel met kop "MODULE  VERSIE  LICENTIE  UITKOMST" (kolommen uitgelijnd met spaties) en per
// result een regel; licentie leeg -> "(geen)"; bij een uitzondering staat de Note erachter. Eindigt met een regel
// "N modules: X ok, Y geblokkeerd, Z onbekend, W uitzondering".
func FormatTable(results []Result) string {
	header := []string{"MODULE", "VERSIE", "LICENTIE", "UITKOMST"}
	rows := make([][]string, 0, len(results))
	notes := make([]string, 0, len(results))
	var ok, blocked, unknown, exc int

	for _, r := range results {
		lic := r.Dep.License
		if lic == "" {
			lic = "(geen)"
		}
		switch r.Verdict {
		case VerdictOK:
			ok++
		case VerdictBlocked:
			blocked++
		case VerdictUnknown:
			unknown++
		case VerdictException:
			exc++
		}
		note := ""
		if r.Verdict == VerdictException {
			note = r.Note
		}
		rows = append(rows, []string{r.Dep.Module, r.Dep.Version, lic, r.Verdict})
		notes = append(notes, note)
	}

	widths := make([]int, len(header))
	for i, h := range header {
		widths[i] = utf8.RuneCountInString(h)
	}
	for _, row := range rows {
		for i, c := range row {
			if w := utf8.RuneCountInString(c); w > widths[i] {
				widths[i] = w
			}
		}
	}

	var b strings.Builder
	writeRow := func(cells []string, note string) {
		for i, c := range cells {
			b.WriteString(c)
			if i < len(cells)-1 {
				b.WriteString(strings.Repeat(" ", widths[i]-utf8.RuneCountInString(c)+2))
			}
		}
		if note != "" {
			b.WriteString(" " + note)
		}
		b.WriteString("\n")
	}

	writeRow(header, "")
	for i, row := range rows {
		writeRow(row, notes[i])
	}
	b.WriteString(fmt.Sprintf("%d modules: %d ok, %d geblokkeerd, %d onbekend, %d uitzondering\n",
		len(results), ok, blocked, unknown, exc))
	return b.String()
}

// FormatProblems geeft per geblokkeerde dep "FOUT: <module> heeft licentie <licentie> (niet toegestaan)", per onbekende
// "WAARSCHUWING: <module>: licentie onbekend" (met strict "FOUT:" in plaats van "WAARSCHUWING:"), per uitzondering
// "UITZONDERING: <module>: <note>". Elke regel eindigt met newline; niets te melden -> "".
func FormatProblems(results []Result, strict bool) string {
	var b strings.Builder
	for _, r := range results {
		switch r.Verdict {
		case VerdictBlocked:
			b.WriteString("FOUT: " + r.Dep.Module + " heeft licentie " + r.Dep.License + " (niet toegestaan)\n")
		case VerdictUnknown:
			prefix := "WAARSCHUWING: "
			if strict {
				prefix = "FOUT: "
			}
			b.WriteString(prefix + r.Dep.Module + ": licentie onbekend\n")
		case VerdictException:
			b.WriteString("UITZONDERING: " + r.Dep.Module + ": " + r.Note + "\n")
		}
	}
	return b.String()
}
