package main

import (
	"bytes"
	"errors"
	"strings"
	"testing"
)

func fakeFS(files map[string]string) func(string) ([]byte, error) {
	return func(p string) ([]byte, error) {
		if s, ok := files[p]; ok {
			return []byte(s), nil
		}
		return nil, errors.New("niet gevonden: " + p)
	}
}

func sbom(comps ...string) string {
	return `{"components":[` + strings.Join(comps, ",") + `]}`
}

func comp(name, lic string) string {
	if lic == "" {
		return `{"name":"` + name + `","version":"1.0.0"}`
	}
	return `{"name":"` + name + `","version":"1.0.0","licenses":[{"license":{"id":"` + lic + `"}}]}`
}

func run(files map[string]string, args ...string) (int, string, string) {
	var out, errb bytes.Buffer
	code := Run(args, &out, &errb, fakeFS(files))
	return code, out.String(), errb.String()
}

func TestIsAllowed(t *testing.T) {
	cases := map[string]bool{
		"MIT": true, "mit": true, "Apache-2.0": true, "BSD-3-Clause": true, "BSD-2-Clause": true, "ISC": true,
		"0BSD": true, "Zlib": true, "PostgreSQL": true, "Unlicense": true, "CC0-1.0": true,
		"MPL-2.0": false, "LGPL-3.0-only": false, "GPL-3.0": false, "AGPL-3.0": false, "SSPL-1.0": false,
		"BUSL-1.1": false, "EPL-2.0": false, "Elastic-2.0": false, "": false,
		"MIT OR GPL-3.0": true, "MIT AND GPL-3.0": false, "(MIT AND Apache-2.0)": true, "NOASSERTION": false,
	}
	for in, want := range cases {
		if got := IsAllowed(in); got != want {
			t.Errorf("IsAllowed(%q)=%v, wil %v", in, got, want)
		}
	}
}

func TestNormalizeSPDX(t *testing.T) {
	cases := map[string]string{"Apache 2.0": "Apache-2.0", "expat": "MIT", "CC0": "CC0-1.0", "UNKNOWN": "", "LicenseRef-x": "", " AGPL-3.0-only ": "AGPL-3.0-only"}
	for in, want := range cases {
		if got := NormalizeSPDX(in); got != want {
			t.Errorf("NormalizeSPDX(%q)=%q, wil %q", in, got, want)
		}
	}
}

func TestDetectLicense(t *testing.T) {
	cases := map[string]string{
		"Permission is hereby granted, free of charge, to any person":               "MIT",
		"Apache License\nVersion 2.0, January 2004":                                 "Apache-2.0",
		"Mozilla Public License Version 2.0":                                        "MPL-2.0",
		"GNU AFFERO GENERAL PUBLIC LICENSE":                                         "AGPL-3.0",
		"Redistribution and use in source and binary forms ... Neither the name of": "BSD-3-Clause",
		"Redistribution and use in source and binary forms, with or without":        "BSD-2-Clause",
		"Server Side Public License":                                                "SSPL-1.0",
		"Business Source License 1.1":                                               "BUSL-1.1",
		"zzz niets herkenbaars":                                                     "",
	}
	for in, want := range cases {
		if got := DetectLicense(in); got != want {
			t.Errorf("DetectLicense(%q)=%q, wil %q", in, got, want)
		}
	}
}

func TestParseGoModIncludesIndirect(t *testing.T) {
	src := "module x\n\ngo 1.26.0\n\nrequire (\n\tgithub.com/a/b v1.2.3\n\tgopkg.in/yaml.v3 v3.0.1 // indirect\n)\n\nrequire github.com/c/d v0.1.0\n"
	deps := ParseGoMod([]byte(src))
	if len(deps) != 3 || deps[1].Name != "gopkg.in/yaml.v3" || deps[1].Version != "v3.0.1" || deps[2].Name != "github.com/c/d" {
		t.Fatalf("onverwacht: %+v", deps)
	}
}

func TestModCachePathEscapesUppercase(t *testing.T) {
	if got := ModCachePath("/c", "github.com/Azure/x", "v1.0.0"); got != "/c/github.com/!azure/x@v1.0.0" {
		t.Fatal(got)
	}
}

func TestResolveGoLicensesReadsCache(t *testing.T) {
	deps := []Dep{{Name: "github.com/a/b", Version: "v1", Ecosystem: "go"}, {Name: "n", Ecosystem: "npm"}}
	fs := fakeFS(map[string]string{"/c/github.com/a/b@v1/LICENSE": "Permission is hereby granted, free of charge"})
	got := ResolveGoLicenses(deps, "/c", fs)
	if got[0].License != "MIT" || got[1].License != "" || deps[0].License != "" {
		t.Fatalf("onverwacht: %+v", got)
	}
}

func TestParseSBOMTakesLicenseAndEcosystem(t *testing.T) {
	data := `{"components":[{"name":"left-pad","version":"1.0.0","purl":"pkg:npm/left-pad@1.0.0","licenses":[{"license":{"id":"MIT"}}]},
	{"name":"x","version":"2","licenses":[{"expression":"MIT OR Apache-2.0"}]},{"name":""}]}`
	deps, err := ParseSBOM([]byte(data))
	if err != nil || len(deps) != 2 || deps[0].Ecosystem != "npm" || deps[0].License != "MIT" || deps[1].License != "MIT OR Apache-2.0" {
		t.Fatalf("onverwacht: %+v %v", deps, err)
	}
	if _, err := ParseSBOM([]byte("{kapot")); err == nil {
		t.Fatal("fout verwacht")
	}
}

func TestParseConfigAndMissingFields(t *testing.T) {
	cfg, err := ParseConfig([]byte("# c\nexceptions:\n  - module: github.com/x/y\n    reason: \"alleen testtool\"\n    date: 2026-12-08\n"))
	if err != nil || len(cfg.Exceptions) != 1 || cfg.Exceptions[0].Reason != "alleen testtool" || cfg.Exceptions[0].Date != "2026-12-08" {
		t.Fatalf("onverwacht: %+v %v", cfg, err)
	}
	_, err = ParseConfig([]byte("exceptions:\n  - module: github.com/x/y\n    date: 2026-12-08\n"))
	if err == nil || !strings.Contains(err.Error(), "github.com/x/y") {
		t.Fatalf("fout met modulenaam verwacht: %v", err)
	}
}

func TestClassifyPrecedence(t *testing.T) {
	cfg := Config{Exceptions: []Exception{{Module: "ex", Reason: "r", Date: "2026-12-08"}}}
	cases := []struct{ dep, want string }{{"a|MIT", StatusAllowed}, {"b|LGPL-3.0-only", StatusBlocked}, {"c|", StatusUnknown}, {"ex|AGPL-3.0", StatusException}, {"d|NOASSERTION", StatusUnknown}}
	for _, c := range cases {
		p := strings.SplitN(c.dep, "|", 2)
		if got := Classify(Dep{Name: p[0], License: p[1]}, cfg).Status; got != c.want {
			t.Errorf("%s: %s, wil %s", c.dep, got, c.want)
		}
	}
}

// Acceptatie: schoon project -> tabel en exit 0.
func TestRunCleanProjectPrintsTableExit0(t *testing.T) {
	files := map[string]string{"s.json": sbom(comp("lib-a", "MIT"), comp("lib-b", "Apache-2.0"))}
	code, out, _ := run(files, "--sbom", "s.json", "--strict")
	if code != 0 || !strings.Contains(out, "MODULE") || !strings.Contains(out, "lib-a") || !strings.Contains(out, StatusAllowed) {
		t.Fatalf("code=%d out=%s", code, out)
	}
}

// Acceptatie: AGPL -> exit 1 met modulenaam in de melding.
func TestRunAGPLBlockedNamesModule(t *testing.T) {
	files := map[string]string{"s.json": sbom(comp("evil-lib", "AGPL-3.0"))}
	code, _, errs := run(files, "--sbom", "s.json")
	if code != 1 || !strings.Contains(errs, "evil-lib") || !strings.Contains(errs, "AGPL-3.0") {
		t.Fatalf("code=%d err=%s", code, errs)
	}
}

// Acceptatie: SSPL, BUSL en (allowlist) MPL en LGPL geblokkeerd.
func TestRunSourceAvailableAndWeakCopyleftBlocked(t *testing.T) {
	for _, lic := range []string{"SSPL-1.0", "BUSL-1.1", "MPL-2.0", "LGPL-2.1-only", "EPL-2.0", "Elastic-2.0"} {
		files := map[string]string{"s.json": sbom(comp("m", lic))}
		if code, _, _ := run(files, "--sbom", "s.json"); code != 1 {
			t.Errorf("%s: exit %d, wil 1", lic, code)
		}
	}
}

// Acceptatie: onbekend = waarschuwing; met --strict exit 1.
func TestRunUnknownWarnsAndStrictFails(t *testing.T) {
	files := map[string]string{"s.json": sbom(comp("mystery", ""))}
	code, _, errs := run(files, "--sbom", "s.json")
	if code != 0 || !strings.Contains(errs, "mystery") {
		t.Fatalf("zonder strict: code=%d err=%s", code, errs)
	}
	if code, _, _ := run(files, "--sbom", "s.json", "--strict"); code != 1 {
		t.Fatalf("met strict: exit %d", code)
	}
}

// Acceptatie: uitzondering met reden -> niet geblokkeerd, wel gerapporteerd.
func TestRunExceptionIsReportedNotBlocked(t *testing.T) {
	files := map[string]string{
		"s.json": sbom(comp("github.com/x/y", "MPL-2.0")),
		"c.yaml": "exceptions:\n  - module: github.com/x/y\n    reason: \"alleen testtool\"\n    date: 2026-12-08\n",
	}
	code, out, _ := run(files, "--sbom", "s.json", "--config", "c.yaml", "--strict")
	if code != 0 || !strings.Contains(out, StatusException) || !strings.Contains(out, "alleen testtool") {
		t.Fatalf("code=%d out=%s", code, out)
	}
}

func TestRunGoModUsesModCache(t *testing.T) {
	files := map[string]string{
		"go.mod": "module x\n\ngo 1.26.0\n\nrequire github.com/go-sql-driver/mysql v1.8.0\n",
		"/mc/github.com/go-sql-driver/mysql@v1.8.0/LICENSE": "Mozilla Public License Version 2.0",
	}
	code, _, errs := run(files, "--gomod", "go.mod", "--modcache", "/mc")
	if code != 1 || !strings.Contains(errs, "github.com/go-sql-driver/mysql") {
		t.Fatalf("code=%d err=%s", code, errs)
	}
}

func TestRunUsageErrorsExit2(t *testing.T) {
	if code, _, _ := run(nil); code != 2 {
		t.Fatalf("zonder invoer: %d", code)
	}
	if code, _, _ := run(nil, "--sbom", "bestaat-niet.json"); code != 2 {
		t.Fatalf("leesfout: %d", code)
	}
}
