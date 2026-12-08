package licensecheck

import (
	"strings"
	"testing"
	"testing/fstest"
)

func TestNormalizeLicense(t *testing.T) {
	cases := map[string]string{
		"MIT": "MIT", " mit ": "MIT", "Apache 2.0": "Apache-2.0", "Apache-2": "Apache-2.0", "BSD": "BSD-3-Clause",
		"Simplified BSD": "BSD-2-Clause", "Expat": "MIT", "CC0": "CC0-1.0", "BSL-1.1": "BUSL-1.1", "Weird-1": "Weird-1",
	}
	for in, want := range cases {
		if got := NormalizeLicense(in); got != want {
			t.Errorf("NormalizeLicense(%q)=%q, want %q", in, got, want)
		}
	}
}

func TestClassifyLicense(t *testing.T) {
	cases := []struct {
		in   string
		want Class
	}{
		{"MIT", ClassAllowed}, {"BSD-3-Clause", ClassAllowed}, {"Apache-2.0", ClassAllowed}, {"ISC", ClassAllowed},
		{"0BSD", ClassAllowed}, {"Zlib", ClassAllowed}, {"PostgreSQL", ClassAllowed}, {"Unlicense", ClassAllowed}, {"CC0-1.0", ClassAllowed},
		{"AGPL-3.0", ClassBlocked}, {"AGPL-3.0-only", ClassBlocked}, {"GPL-2.0-or-later", ClassBlocked}, {"LGPL-2.1", ClassBlocked},
		{"MPL-2.0", ClassBlocked}, {"EPL-2.0", ClassBlocked}, {"CDDL-1.0", ClassBlocked}, {"EUPL-1.2", ClassBlocked},
		{"SSPL-1.0", ClassBlocked}, {"BUSL-1.1", ClassBlocked}, {"Elastic-2.0", ClassBlocked},
		{"", ClassUnknown}, {"NOASSERTION", ClassUnknown}, {"Custom-Thing", ClassUnknown},
		{"MIT OR GPL-3.0", ClassAllowed}, {"GPL-3.0 OR MIT", ClassAllowed}, {"MIT AND GPL-3.0", ClassBlocked},
		{"(MIT AND Apache-2.0)", ClassAllowed}, {"MIT AND Custom-Thing", ClassUnknown}, {"GPL-2.0 OR Custom-Thing", ClassUnknown},
	}
	for _, c := range cases {
		if got := ClassifyLicense(c.in); got != c.want {
			t.Errorf("ClassifyLicense(%q)=%q, want %q", c.in, got, c.want)
		}
	}
}

func TestDetectLicenseText(t *testing.T) {
	cases := map[string]string{
		"MIT License\n\nPermission is hereby granted, free of charge, to any person obtaining a copy":                         "MIT",
		"Apache License\n Version 2.0, January 2004":                                                                          "Apache-2.0",
		"GNU AFFERO GENERAL PUBLIC LICENSE\nVersion 3, 19 November 2007":                                                      "AGPL-3.0",
		"Mozilla Public License Version 2.0":                                                                                  "MPL-2.0",
		"Server Side Public License\nVersion 1":                                                                               "SSPL-1.0",
		"Business Source License 1.1":                                                                                         "BUSL-1.1",
		"This is free and unencumbered software released into the public domain.":                                             "Unlicense",
		"Redistribution and use in source and binary forms, with or without modification, are permitted. Neither the name of": "BSD-3-Clause",
		"Dit is een eigen tekst":                                                                                              "",
	}
	for in, want := range cases {
		if got := DetectLicenseText(in); got != want {
			t.Errorf("DetectLicenseText(%.30q)=%q, want %q", in, got, want)
		}
	}
}

func TestParseGoModIncludesIndirect(t *testing.T) {
	src := "module x\n\ngo 1.22\n\nrequire (\n\tgithub.com/a/b v1.2.3\n\tgithub.com/c/d v0.1.0 // indirect\n)\n\nrequire github.com/e/f v2.0.0+incompatible\n"
	deps, err := ParseGoMod([]byte(src))
	if err != nil || len(deps) != 3 {
		t.Fatalf("deps=%v err=%v", deps, err)
	}
	if deps[1].Module != "github.com/c/d" || deps[1].Version != "v0.1.0" || deps[1].Source != SourceGo {
		t.Errorf("indirect: %+v", deps[1])
	}
}

func TestParseSBOM(t *testing.T) {
	src := `{"components":[
	 {"type":"library","name":"a","version":"1","licenses":[{"license":{"id":"MIT"}}]},
	 {"type":"library","name":"b","version":"2","purl":"pkg:npm/b@2","licenses":[{"expression":"MIT OR GPL-3.0"}]},
	 {"type":"container","name":"img","version":"3"}]}`
	deps, err := ParseSBOM([]byte(src))
	if err != nil || len(deps) != 3 {
		t.Fatalf("deps=%v err=%v", deps, err)
	}
	if deps[0].License != "MIT" || deps[1].Source != SourceNPM || deps[1].License != "MIT OR GPL-3.0" || deps[2].Source != SourceImage || deps[2].License != "" {
		t.Errorf("deps=%+v", deps)
	}
	if _, err := ParseSBOM([]byte("{")); err == nil {
		t.Error("ongeldige JSON moet een fout geven")
	}
}

func TestParsePackageLock(t *testing.T) {
	src := `{"lockfileVersion":3,"packages":{"":{"name":"root"},"node_modules/zed":{"version":"1.0.0","license":"MIT"},"node_modules/a/node_modules/b":{"version":"2.0.0"}}}`
	deps, err := ParsePackageLock([]byte(src))
	if err != nil || len(deps) != 2 {
		t.Fatalf("deps=%v err=%v", deps, err)
	}
	if deps[0].Module != "b" || deps[0].License != "" || deps[1].Module != "zed" || deps[1].License != "MIT" || deps[1].Source != SourceNPM {
		t.Errorf("deps=%+v", deps)
	}
}

func TestParseConfigRequiresReasonAndDate(t *testing.T) {
	cfg, err := ParseConfig([]byte(`{"exceptions":[{"module":"m","reason":"r","date":"2026-12-08"}]}`))
	if err != nil || len(cfg.Exceptions) != 1 {
		t.Fatalf("cfg=%v err=%v", cfg, err)
	}
	_, err = ParseConfig([]byte(`{"exceptions":[{"module":"zonder-reden","date":"2026-12-08"}]}`))
	if err == nil || !strings.Contains(err.Error(), "zonder-reden") {
		t.Errorf("fout moet module noemen: %v", err)
	}
	if c, err := ParseConfig(nil); err != nil || len(c.Exceptions) != 0 {
		t.Errorf("leeg: %v %v", c, err)
	}
}

func TestModCacheDirEscapesCapitals(t *testing.T) {
	if got := ModCacheDir("github.com/Azure/x", "v1.0.0"); got != "github.com/!azure/x@v1.0.0" {
		t.Errorf("got %q", got)
	}
}

func TestResolveGoLicensesReadsLicenseFiles(t *testing.T) {
	fsys := fstest.MapFS{
		"github.com/a/b@v1.0.0/LICENSE": {Data: []byte("Permission is hereby granted, free of charge, to any person")},
		"github.com/c/d@v1.0.0/COPYING": {Data: []byte("GNU AFFERO GENERAL PUBLIC LICENSE Version 3")},
	}
	in := []Dependency{
		{Module: "github.com/a/b", Version: "v1.0.0", Source: SourceGo},
		{Module: "github.com/c/d", Version: "v1.0.0", Source: SourceGo},
		{Module: "github.com/e/f", Version: "v1.0.0", Source: SourceGo},
		{Module: "n", Version: "1", License: "ISC", Source: SourceNPM},
	}
	out := ResolveGoLicenses(in, fsys)
	if out[0].License != "MIT" || out[1].License != "AGPL-3.0" || out[2].License != "" || out[3].License != "ISC" {
		t.Errorf("out=%+v", out)
	}
}

func TestMergeDepsPrefersEntryWithLicense(t *testing.T) {
	a := []Dependency{{Module: "m", Version: "1"}}
	b := []Dependency{{Module: "m", Version: "1", License: "MIT"}, {Module: "n", Version: "1"}}
	out := MergeDeps(a, b)
	if len(out) != 2 || out[0].License != "MIT" || out[1].Module != "n" {
		t.Errorf("out=%+v", out)
	}
}

func TestEvaluateAndExitCode(t *testing.T) {
	deps := []Dependency{
		{Module: "ok", License: "MIT"}, {Module: "bad", License: "AGPL-3.0"},
		{Module: "unk", License: ""}, {Module: "lgpl", License: "LGPL-3.0"}, {Module: "fine", License: "MIT"},
	}
	cfg := Config{Exceptions: []Exception{{Module: "lgpl", Reason: "dynamisch gelinkt", Date: "2026-12-08"}, {Module: "fine", Reason: "x", Date: "2026-12-08"}}}
	res := Evaluate(deps, cfg)
	want := []string{VerdictOK, VerdictBlocked, VerdictUnknown, VerdictException, VerdictOK}
	for i, w := range want {
		if res[i].Verdict != w {
			t.Errorf("%s: verdict %q, want %q", deps[i].Module, res[i].Verdict, w)
		}
	}
	if !strings.Contains(res[3].Note, "dynamisch gelinkt") {
		t.Errorf("note=%q", res[3].Note)
	}
	if ExitCode(res, false) != 1 {
		t.Error("geblokkeerd moet exit 1 geven")
	}
	if ExitCode(res[2:3], false) != 0 || ExitCode(res[2:3], true) != 1 {
		t.Error("onbekend: 0 zonder, 1 met strict")
	}
	if ExitCode(res[3:4], true) != 0 {
		t.Error("uitzondering mag niet blokkeren")
	}
}

func TestFormatTableAndProblems(t *testing.T) {
	res := Evaluate([]Dependency{{Module: "bad/mod", Version: "v1", License: "SSPL-1.0"}, {Module: "u/mod", Version: "v1"}}, Config{})
	tbl := FormatTable(res)
	for _, s := range []string{"MODULE", "LICENTIE", "UITKOMST", "bad/mod", "SSPL-1.0", "GEBLOKKEERD", "(geen)", "2 modules"} {
		if !strings.Contains(tbl, s) {
			t.Errorf("tabel mist %q:\n%s", s, tbl)
		}
	}
	p := FormatProblems(res, false)
	if !strings.Contains(p, "FOUT: bad/mod heeft licentie SSPL-1.0") || !strings.Contains(p, "WAARSCHUWING: u/mod") {
		t.Errorf("problems=%q", p)
	}
	if !strings.Contains(FormatProblems(res, true), "FOUT: u/mod") {
		t.Error("strict maakt onbekend een fout")
	}
	if FormatProblems(nil, false) != "" {
		t.Error("niets te melden moet leeg zijn")
	}
}
