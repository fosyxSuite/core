package main

import (
	"encoding/json"
	"fmt"
	"io"
	"sort"
	"strings"
	"text/tabwriter"
)

// Herstel: alle stubs zijn nu uitgewerkt (de test paniekte op "TODO: IsAllowed").

var spdxAliases = map[string]string{
	"apache 2.0": "Apache-2.0", "apache license 2.0": "Apache-2.0", "apache-2": "Apache-2.0",
	"bsd": "BSD-3-Clause", "bsd-2": "BSD-2-Clause", "bsd-3": "BSD-3-Clause",
	"cc0": "CC0-1.0", "expat": "MIT",
}

// NormalizeSPDX maakt van een licentietekst een canonieke SPDX-id (zie Allowlist en aliassen); onbekende
// waarden ("NOASSERTION", "UNKNOWN", "NONE", "LicenseRef-...") geven "". Andere ids blijven ongewijzigd (getrimd).
func NormalizeSPDX(s string) string {
	s = strings.TrimSpace(s)
	low := strings.ToLower(s)
	switch low {
	case "noassertion", "unknown", "none", "":
		return ""
	}
	if strings.HasPrefix(low, "licenseref-") {
		return ""
	}
	if a, ok := spdxAliases[low]; ok {
		return a
	}
	for _, id := range Allowlist {
		if strings.ToLower(id) == low {
			return id
		}
	}
	return s
}

func splitFold(s, sep string) []string {
	var parts []string
	low := strings.ToLower(s)
	for {
		i := strings.Index(low, sep)
		if i < 0 {
			break
		}
		parts = append(parts, s[:i])
		s, low = s[i+len(sep):], low[i+len(sep):]
	}
	return append(parts, s)
}

func inAllowlist(id string) bool {
	n := NormalizeSPDX(id)
	if n == "" {
		return false
	}
	for _, a := range Allowlist {
		if a == n {
			return true
		}
	}
	return false
}

// IsAllowed zegt of een licentie(-expressie) volledig is toegestaan (OR: één kant volstaat, AND: alle delen).
func IsAllowed(expr string) bool {
	expr = strings.NewReplacer("(", " ", ")", " ").Replace(expr)
	if strings.TrimSpace(expr) == "" {
		return false
	}
	for _, or := range splitFold(expr, " or ") {
		ok := true
		for _, and := range splitFold(or, " and ") {
			if !inAllowlist(and) {
				ok = false
				break
			}
		}
		if ok {
			return true
		}
	}
	return false
}

type sbomDoc struct {
	Components []struct {
		Name     string `json:"name"`
		Version  string `json:"version"`
		Purl     string `json:"purl"`
		Type     string `json:"type"`
		Licenses []struct {
			License *struct {
				ID   string `json:"id"`
				Name string `json:"name"`
			} `json:"license"`
			Expression string `json:"expression"`
		} `json:"licenses"`
	} `json:"components"`
}

func ecosystemOf(purl, typ string) string {
	switch {
	case strings.HasPrefix(purl, "pkg:npm/"):
		return "npm"
	case strings.HasPrefix(purl, "pkg:golang/"):
		return "go"
	case strings.HasPrefix(purl, "pkg:oci/"), typ == "container":
		return "container"
	}
	return ""
}

// ParseSBOM leest een CycloneDX-JSON en geeft de componenten als Dep.
func ParseSBOM(data []byte) ([]Dep, error) {
	var doc sbomDoc
	if err := json.Unmarshal(data, &doc); err != nil {
		return nil, fmt.Errorf("ongeldige SBOM (CycloneDX-JSON verwacht): %w", err)
	}
	var deps []Dep
	for _, c := range doc.Components {
		if c.Name == "" {
			continue
		}
		lic := ""
		if len(c.Licenses) > 0 {
			l := c.Licenses[0]
			if l.License != nil && l.License.ID != "" {
				lic = l.License.ID
			} else if l.License != nil && l.License.Name != "" {
				lic = l.License.Name
			} else {
				lic = l.Expression
			}
		}
		deps = append(deps, Dep{Name: c.Name, Version: c.Version, Ecosystem: ecosystemOf(c.Purl, c.Type), License: lic})
	}
	return deps, nil
}

// ParseGoMod geeft elke required module (ook indirect) als Dep met Ecosystem "go".
func ParseGoMod(data []byte) []Dep {
	var deps []Dep
	inReq, inOther := false, false
	for _, line := range strings.Split(string(data), "\n") {
		if i := strings.Index(line, "//"); i >= 0 {
			line = line[:i]
		}
		f := strings.Fields(line)
		if len(f) == 0 {
			continue
		}
		switch {
		case inReq || inOther:
			if f[0] == ")" {
				inReq, inOther = false, false
			} else if inReq && len(f) >= 2 {
				deps = append(deps, Dep{Name: f[0], Version: f[1], Ecosystem: "go"})
			}
		case len(f) >= 2 && f[1] == "(":
			inReq = f[0] == "require"
			inOther = !inReq
		case f[0] == "require" && len(f) >= 3:
			deps = append(deps, Dep{Name: f[1], Version: f[2], Ecosystem: "go"})
		}
	}
	return deps
}

type licenseRule struct {
	license string
	match   func(t string) bool
}

func has(t string, subs ...string) bool {
	for _, s := range subs {
		if !strings.Contains(t, s) {
			return false
		}
	}
	return true
}

var licenseRules = []licenseRule{
	{"SSPL-1.0", func(t string) bool { return has(t, "server side public license") }},
	{"AGPL-3.0", func(t string) bool { return has(t, "gnu affero") }},
	{"LGPL-3.0", func(t string) bool { return has(t, "gnu lesser general public") }},
	{"GPL-3.0", func(t string) bool { return has(t, "gnu general public") }},
	{"BUSL-1.1", func(t string) bool { return has(t, "business source license") }},
	{"MPL-2.0", func(t string) bool { return has(t, "mozilla public license") }},
	{"EPL-2.0", func(t string) bool { return has(t, "eclipse public license") }},
	{"Apache-2.0", func(t string) bool { return has(t, "apache license", "version 2.0") }},
	{"MIT", func(t string) bool { return has(t, "permission is hereby granted, free of charge") }},
	{"ISC", func(t string) bool { return has(t, "permission to use, copy, modify, and/or distribute") }},
	{"Unlicense", func(t string) bool { return has(t, "this is free and unencumbered software") }},
	{"BSD-3-Clause", func(t string) bool {
		return has(t, "redistribution and use in source and binary forms", "neither the name")
	}},
	{"BSD-2-Clause", func(t string) bool { return has(t, "redistribution and use in source and binary forms") }},
	{"Zlib", func(t string) bool { return has(t, "zlib license") || has(t, "this software is provided 'as-is'") }},
	{"CC0-1.0", func(t string) bool { return has(t, "creative commons", "cc0") }},
	{"PostgreSQL", func(t string) bool { return has(t, "postgresql license") }},
}

// DetectLicense herkent de licentie uit de tekst van een LICENSE-bestand en geeft een SPDX-id of "".
func DetectLicense(text string) string {
	t := strings.ToLower(text)
	for _, r := range licenseRules {
		if r.match(t) {
			return r.license
		}
	}
	return ""
}

// ModCachePath geeft de map van een module in de Go-module-cache (hoofdletters als "!" + kleine letter).
func ModCachePath(cache, module, version string) string {
	var b strings.Builder
	for _, r := range module {
		if r >= 'A' && r <= 'Z' {
			b.WriteByte('!')
			b.WriteRune(r + ('a' - 'A'))
		} else {
			b.WriteRune(r)
		}
	}
	return cache + "/" + b.String() + "@" + version
}

var licenseFileNames = []string{"LICENSE", "LICENSE.md", "LICENSE.txt", "COPYING", "LICENCE"}

// ResolveGoLicenses vult de licentie van Go-deps zonder licentie uit de module-cache; geeft een nieuwe slice.
func ResolveGoLicenses(deps []Dep, cache string, readFile func(string) ([]byte, error)) []Dep {
	out := make([]Dep, len(deps))
	copy(out, deps)
	for i, d := range out {
		if d.Ecosystem != "go" || d.License != "" {
			continue
		}
		dir := ModCachePath(cache, d.Name, d.Version)
		for _, name := range licenseFileNames {
			data, err := readFile(dir + "/" + name)
			if err != nil {
				continue
			}
			if lic := DetectLicense(string(data)); lic != "" {
				out[i].License = lic
				break
			}
		}
	}
	return out
}

func unquote(v string) string {
	v = strings.TrimSpace(v)
	if len(v) >= 2 && (v[0] == '"' || v[0] == '\'') && v[len(v)-1] == v[0] {
		return v[1 : len(v)-1]
	}
	return v
}

func setExceptionField(e *Exception, key, val string) {
	switch key {
	case "module":
		e.Module = val
	case "reason":
		e.Reason = val
	case "date":
		e.Date = val
	}
}

func checkException(i int, e Exception) error {
	name := e.Module
	if name == "" {
		name = fmt.Sprintf("#%d", i+1)
	}
	for _, f := range []struct{ n, v string }{{"module", e.Module}, {"reason", e.Reason}, {"date", e.Date}} {
		if f.v == "" {
			return fmt.Errorf("uitzondering %s: veld %q ontbreekt", name, f.n)
		}
	}
	return nil
}

// ParseConfig leest config/licenses.yaml (vast formaat, eigen regelparser).
func ParseConfig(data []byte) (Config, error) {
	var cfg Config
	started := false
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(strings.TrimSuffix(line, "\r"))
		if line == "" || strings.HasPrefix(line, "#") || line == "exceptions:" {
			continue
		}
		if strings.HasPrefix(line, "-") {
			cfg.Exceptions = append(cfg.Exceptions, Exception{})
			started = true
			line = strings.TrimSpace(line[1:])
		}
		i := strings.Index(line, ":")
		if i < 0 || !started {
			continue
		}
		setExceptionField(&cfg.Exceptions[len(cfg.Exceptions)-1], strings.TrimSpace(line[:i]), unquote(line[i+1:]))
	}
	for i, e := range cfg.Exceptions {
		if err := checkException(i, e); err != nil {
			return Config{}, err
		}
	}
	return cfg, nil
}

// Classify bepaalt het Result van één Dep (uitzondering, onbekend, toegestaan, geblokkeerd).
func Classify(d Dep, cfg Config) Result {
	for _, e := range cfg.Exceptions {
		if e.Module == d.Name {
			return Result{Dep: d, Status: StatusException, Note: e.Reason + " (" + e.Date + ")"}
		}
	}
	if NormalizeSPDX(d.License) == "" {
		return Result{Dep: d, Status: StatusUnknown}
	}
	if IsAllowed(d.License) {
		return Result{Dep: d, Status: StatusAllowed}
	}
	return Result{Dep: d, Status: StatusBlocked}
}

// RenderTable maakt de uitlijnde tabel met samenvattingsregel.
func RenderTable(rs []Result) string {
	sorted := make([]Result, len(rs))
	copy(sorted, rs)
	sort.SliceStable(sorted, func(i, j int) bool { return sorted[i].Dep.Name < sorted[j].Dep.Name })
	var b strings.Builder
	w := tabwriter.NewWriter(&b, 0, 4, 2, ' ', 0)
	fmt.Fprintln(w, "MODULE\tVERSIE\tLICENTIE\tUITKOMST")
	counts := map[string]int{}
	for _, r := range sorted {
		lic := r.Dep.License
		if lic == "" {
			lic = "-"
		}
		status := r.Status
		if r.Note != "" {
			status += " " + r.Note
		}
		fmt.Fprintf(w, "%s\t%s\t%s\t%s\n", r.Dep.Name, r.Dep.Version, lic, status)
		counts[r.Status]++
	}
	w.Flush()
	fmt.Fprintf(&b, "%d toegestaan, %d uitzonderingen, %d onbekend, %d geblokkeerd\n",
		counts[StatusAllowed], counts[StatusException], counts[StatusUnknown], counts[StatusBlocked])
	return b.String()
}

// Problems geeft de meldingen voor geblokkeerde en onbekende resultaten, in de volgorde van rs.
func Problems(rs []Result) []string {
	var out []string
	for _, r := range rs {
		switch r.Status {
		case StatusBlocked:
			out = append(out, fmt.Sprintf("geblokkeerd: %s %s heeft licentie %s (niet op de allowlist)", r.Dep.Name, r.Dep.Version, r.Dep.License))
		case StatusUnknown:
			out = append(out, fmt.Sprintf("waarschuwing: %s %s heeft geen herkenbare licentie", r.Dep.Name, r.Dep.Version))
		}
	}
	return out
}

// ExitCode: 1 bij geblokkeerd (of onbekend met strict), anders 0.
func ExitCode(rs []Result, strict bool) int {
	for _, r := range rs {
		if r.Status == StatusBlocked || (strict && r.Status == StatusUnknown) {
			return 1
		}
	}
	return 0
}

type options struct {
	sbom, gomod, modcache, config string
	strict                        bool
}

func parseArgs(args []string) (options, error) {
	var o options
	targets := map[string]*string{"--sbom": &o.sbom, "--gomod": &o.gomod, "--modcache": &o.modcache, "--config": &o.config}
	for i := 0; i < len(args); i++ {
		a := args[i]
		if a == "--strict" {
			o.strict = true
			continue
		}
		p, ok := targets[a]
		if !ok {
			return o, fmt.Errorf("onbekende vlag %q", a)
		}
		if i+1 >= len(args) {
			return o, fmt.Errorf("vlag %s heeft een waarde nodig", a)
		}
		i++
		*p = args[i]
	}
	if o.sbom == "" && o.gomod == "" {
		return o, fmt.Errorf("geef minstens --sbom of --gomod op")
	}
	return o, nil
}

const usageText = "gebruik: licensecheck --sbom <bestand> --gomod <bestand> [--modcache <map>] [--config <bestand>] [--strict]"

func loadConfig(path string, readFile func(string) ([]byte, error)) (Config, error) {
	if path == "" {
		return Config{}, nil
	}
	data, err := readFile(path)
	if err != nil {
		return Config{}, nil
	}
	return ParseConfig(data)
}

func collectDeps(o options, readFile func(string) ([]byte, error)) ([]Dep, error) {
	var deps []Dep
	if o.sbom != "" {
		data, err := readFile(o.sbom)
		if err != nil {
			return nil, fmt.Errorf("kan SBOM niet lezen: %w", err)
		}
		d, err := ParseSBOM(data)
		if err != nil {
			return nil, err
		}
		deps = append(deps, d...)
	}
	if o.gomod != "" {
		data, err := readFile(o.gomod)
		if err != nil {
			return nil, fmt.Errorf("kan go.mod niet lezen: %w", err)
		}
		d := ParseGoMod(data)
		if o.modcache != "" {
			d = ResolveGoLicenses(d, o.modcache, readFile)
		}
		deps = append(deps, d...)
	}
	return dedupe(deps), nil
}

func dedupe(deps []Dep) []Dep {
	idx := map[string]int{}
	var out []Dep
	for _, d := range deps {
		k := d.Ecosystem + "\x00" + d.Name + "\x00" + d.Version
		if i, ok := idx[k]; ok {
			if out[i].License == "" {
				out[i].License = d.License
			}
			continue
		}
		idx[k] = len(out)
		out = append(out, d)
	}
	return out
}

// Run voert de tool uit en geeft de exit-code (0 ok, 1 geblokkeerd/strict, 2 gebruiks- of leesfout).
func Run(args []string, stdout, stderr io.Writer, readFile func(string) ([]byte, error)) int {
	o, err := parseArgs(args)
	if err != nil {
		fmt.Fprintln(stderr, err)
		fmt.Fprintln(stderr, usageText)
		return 2
	}
	cfg, err := loadConfig(o.config, readFile)
	if err != nil {
		fmt.Fprintln(stderr, "ongeldige config:", err)
		return 2
	}
	deps, err := collectDeps(o, readFile)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}
	results := make([]Result, 0, len(deps))
	for _, d := range deps {
		results = append(results, Classify(d, cfg))
	}
	fmt.Fprint(stdout, RenderTable(results))
	for _, p := range Problems(results) {
		fmt.Fprintln(stderr, p)
	}
	return ExitCode(results, o.strict)
}
