package licensecheck

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func write(t *testing.T, dir, name, content string) string {
	t.Helper()
	p := filepath.Join(dir, name)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func sbom(license, name string) string {
	return `{"components":[{"type":"library","name":"` + name + `","version":"1.0.0","licenses":[{"license":{"id":"` + license + `"}}]}]}`
}

func runArgs(args ...string) (int, string, string) {
	var out, errb bytes.Buffer
	code := Run(args, &out, &errb)
	return code, out.String(), errb.String()
}

func TestRunAllowedSBOMShowsTableExit0(t *testing.T) {
	dir := t.TempDir()
	s := write(t, dir, "sbom.json", sbom("MIT", "good/mod"))
	code, out, errs := runArgs("--gomod=", "--config="+filepath.Join(dir, "none.json"), "--sbom", s)
	if code != 0 || !strings.Contains(out, "good/mod") || !strings.Contains(out, "OK") {
		t.Errorf("code=%d out=%q err=%q", code, out, errs)
	}
}

func TestRunBlocksAGPLSSPLAndBUSLWithModuleName(t *testing.T) {
	for _, lic := range []string{"AGPL-3.0", "SSPL-1.0", "BUSL-1.1"} {
		dir := t.TempDir()
		s := write(t, dir, "sbom.json", sbom(lic, "evil/mod"))
		code, _, errs := runArgs("--gomod=", "--config="+filepath.Join(dir, "none.json"), "--sbom", s)
		if code != 1 || !strings.Contains(errs, "evil/mod") {
			t.Errorf("%s: code=%d err=%q", lic, code, errs)
		}
	}
}

func TestRunUnknownWarnsAndStrictFails(t *testing.T) {
	dir := t.TempDir()
	s := write(t, dir, "sbom.json", `{"components":[{"type":"library","name":"mystery/mod","version":"1"}]}`)
	base := []string{"--gomod=", "--config=" + filepath.Join(dir, "none.json"), "--sbom", s}
	code, _, errs := runArgs(base...)
	if code != 0 || !strings.Contains(errs, "WAARSCHUWING") || !strings.Contains(errs, "mystery/mod") {
		t.Errorf("zonder strict: code=%d err=%q", code, errs)
	}
	if code, _, _ := runArgs(append(base, "--strict")...); code != 1 {
		t.Errorf("strict: code=%d", code)
	}
}

func TestRunExceptionIsNotBlockedButReported(t *testing.T) {
	dir := t.TempDir()
	s := write(t, dir, "sbom.json", sbom("LGPL-3.0", "lgpl/mod"))
	c := write(t, dir, "licenses.json", `{"exceptions":[{"module":"lgpl/mod","reason":"alleen dynamisch gelinkt","date":"2026-12-08"}]}`)
	code, out, errs := runArgs("--gomod=", "--config", c, "--sbom", s, "--strict")
	if code != 0 || !strings.Contains(out, "UITZONDERING") || !strings.Contains(errs, "alleen dynamisch gelinkt") {
		t.Errorf("code=%d out=%q err=%q", code, out, errs)
	}
}

func TestRunGoModUsesLicenseFilesFromModuleCache(t *testing.T) {
	dir := t.TempDir()
	gm := write(t, dir, "go.mod", "module x\n\nrequire (\n\tgithub.com/bad/mod v1.0.0\n\tgithub.com/ok/mod v1.0.0 // indirect\n)\n")
	cache := filepath.Join(dir, "cache")
	write(t, cache, "github.com/bad/mod@v1.0.0/LICENSE", "GNU AFFERO GENERAL PUBLIC LICENSE\nVersion 3, 19 November 2007")
	write(t, cache, "github.com/ok/mod@v1.0.0/LICENSE", "Permission is hereby granted, free of charge, to any person obtaining a copy")
	code, out, errs := runArgs("--gomod", gm, "--modcache", cache, "--config="+filepath.Join(dir, "none.json"))
	if code != 1 || !strings.Contains(errs, "github.com/bad/mod") || !strings.Contains(out, "github.com/ok/mod") {
		t.Errorf("code=%d out=%q err=%q", code, out, errs)
	}
}

func TestRunInvalidInputIsExit2(t *testing.T) {
	dir := t.TempDir()
	s := write(t, dir, "sbom.json", "{kapot")
	code, _, errs := runArgs("--gomod=", "--sbom", s)
	if code != 2 || !strings.Contains(errs, "sbom.json") {
		t.Errorf("code=%d err=%q", code, errs)
	}
}

// TestProjectDependenciesAreAllowed draait de controle op dit project zelf: een geblokkeerde afhankelijkheid laat `go test`
// (en dus make ci en de pijplijn) falen. Zonder modulecache wordt de test overgeslagen.
func TestProjectDependenciesAreAllowed(t *testing.T) {
	out, err := exec.Command("go", "env", "GOMODCACHE").Output()
	cache := strings.TrimSpace(string(out))
	if err != nil || cache == "" {
		t.Skip("geen modulecache")
	}
	if _, err := os.Stat(cache); err != nil {
		t.Skip("geen modulecache")
	}
	root := filepath.Join("..", "..")
	code, tbl, errs := runArgs("--gomod", filepath.Join(root, "go.mod"), "--modcache", cache,
		"--config", filepath.Join(root, "cmd", "licensecheck", "licenses.json"))
	if code != 0 {
		t.Fatalf("geblokkeerde afhankelijkheid (exit %d):\n%s\n%s", code, tbl, errs)
	}
}
