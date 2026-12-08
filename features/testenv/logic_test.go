package testenv

import (
	"errors"
	"strings"
	"testing"
)

func envOf(m map[string]string) func(string) string {
	return func(k string) string { return m[k] }
}

func TestParseEnvFileKeepsSpecialCharsLiterally(t *testing.T) {
	got := ParseEnvFile("TEST_PROXMOX_PASSWORD=a!b$c&d;e f=g\n")
	if got["TEST_PROXMOX_PASSWORD"] != "a!b$c&d;e f=g" {
		t.Fatalf("waarde verminkt: %q", got["TEST_PROXMOX_PASSWORD"])
	}
}

func TestParseEnvFileDoesNotStripQuotesAndSkipsComments(t *testing.T) {
	got := ParseEnvFile("# opmerking\r\n\r\nA=\"x y\"\r\nB='z'\n")
	if got["A"] != `"x y"` || got["B"] != "'z'" || len(got) != 2 {
		t.Fatalf("onverwacht: %#v", got)
	}
}

func TestLoadFallsBackToAppEnvWithSpecialPassword(t *testing.T) {
	file := "TEST_PROXMOX_URL=https://p:443\nTEST_PROXMOX_ADMIN=root@pam\nTEST_PROXMOX_PASSWORD=a!b$c&d;e f=g\n"
	c, err := Load(envOf(nil), file)
	if err != nil {
		t.Fatal(err)
	}
	if c.URL != "https://p:443" || c.Admin != "root@pam" || c.Password != "a!b$c&d;e f=g" {
		t.Fatalf("onverwacht: %+v", c)
	}
}

func TestLoadPrefersProcessEnvironmentPerVariable(t *testing.T) {
	file := "TEST_PROXMOX_URL=file\nTEST_PROXMOX_ADMIN=fileadmin\nTEST_PROXMOX_PASSWORD=filepw\n"
	c, err := Load(envOf(map[string]string{"TEST_PROXMOX_URL": "env"}), file)
	if err != nil || c.URL != "env" || c.Admin != "fileadmin" || c.Password != "filepw" {
		t.Fatalf("onverwacht: %+v %v", c, err)
	}
}

func TestLoadMissingVariablesIsNotConfigured(t *testing.T) {
	_, err := Load(envOf(nil), "PORT=8080\nJWT_SECRET=x\n")
	if !errors.Is(err, ErrNotConfigured) || err.Error() != "testomgeving niet ingericht" {
		t.Fatalf("verwacht ErrNotConfigured, kreeg %v", err)
	}
}

func TestLoadEmptyPasswordIsNotConfigured(t *testing.T) {
	file := "TEST_PROXMOX_URL=u\nTEST_PROXMOX_ADMIN=a\nTEST_PROXMOX_PASSWORD=\n"
	if _, err := Load(envOf(nil), file); !errors.Is(err, ErrNotConfigured) {
		t.Fatalf("verwacht ErrNotConfigured, kreeg %v", err)
	}
}

func TestConfigStringHidesPassword(t *testing.T) {
	s := Config{URL: "u", Admin: "a", Password: "geheim!"}.String()
	if strings.Contains(s, "geheim") {
		t.Fatalf("wachtwoord zichtbaar: %s", s)
	}
}
