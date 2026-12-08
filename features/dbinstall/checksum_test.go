package dbinstall

import (
	"crypto/sha1"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"fosyx-platform/features/ybcatalog"
)

func sha1Hex(b []byte) string   { s := sha1.Sum(b); return hex.EncodeToString(s[:]) }
func sha256Hex(b []byte) string { s := sha256.Sum256(b); return hex.EncodeToString(s[:]) }

func TestDefaultVersionIsNewestInCatalog(t *testing.T) {
	if DefaultVersion != ybcatalog.Default() {
		t.Fatalf("%s != %s", DefaultVersion, ybcatalog.Default())
	}
}

func TestParseChecksumPicksAlgorithmByLength(t *testing.T) {
	h1 := strings.Repeat("ab", 20)
	h256 := strings.Repeat("0f", 32)
	cases := []struct{ name, in, algo, sum string }{
		{"sha1", h1, "sha1", h1},
		{"sha1 met bestandsnaam", h1 + "  yugabyte.tar.gz\n", "sha1", h1},
		{"sha1 hoofdletters", strings.ToUpper(h1) + "\n", "sha1", h1},
		{"sha256", h256, "sha256", h256},
		{"sha256 met naam en spaties", "  " + strings.ToUpper(h256) + " *yb.tar.gz \r\n", "sha256", h256},
	}
	for _, c := range cases {
		algo, sum, err := ParseChecksum(c.in)
		if err != nil || algo != c.algo || sum != c.sum {
			t.Errorf("%s: %q %q %v", c.name, algo, sum, err)
		}
	}
}

func TestParseChecksumRejectsInvalid(t *testing.T) {
	for _, in := range []string{"", "  \n", "geen hash", strings.Repeat("a", 39), strings.Repeat("a", 41), strings.Repeat("a", 63),
		strings.Repeat("g", 40), strings.Repeat("a", 65), "<html>404</html>"} {
		if _, _, err := ParseChecksum(in); err == nil || !strings.Contains(err.Error(), "checksum klopt niet") {
			t.Errorf("%q: %v", in, err)
		}
	}
}

func writeTemp(t *testing.T, data []byte) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "f.tar.gz")
	if err := os.WriteFile(p, data, 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestHashFileBothAlgorithms(t *testing.T) {
	data := []byte("inhoud van de tarball")
	p := writeTemp(t, data)
	if got, err := HashFile(p, "sha1"); err != nil || got != sha1Hex(data) {
		t.Fatalf("sha1 %s %v", got, err)
	}
	if got, err := HashFile(p, "sha256"); err != nil || got != sha256Hex(data) {
		t.Fatalf("sha256 %s %v", got, err)
	}
	if _, err := HashFile(p, "md5"); err == nil {
		t.Fatal("onbekend algoritme moet falen")
	}
	if _, err := HashFile(p+".weg", "sha1"); err == nil {
		t.Fatal("ontbrekend bestand moet falen")
	}
}

func TestVerifyTarballAcceptsSha1AndSha256AndReturnsSha256(t *testing.T) {
	data := []byte("tarball")
	p := writeTemp(t, data)
	for name, text := range map[string]string{
		"sha1":         sha1Hex(data) + "  yb.tar.gz\n",
		"sha1 upper":   strings.ToUpper(sha1Hex(data)),
		"sha256":       sha256Hex(data),
		"sha256 upper": strings.ToUpper(sha256Hex(data)) + " yb.tar.gz",
	} {
		got, err := VerifyTarball(p, text)
		if err != nil || got != sha256Hex(data) {
			t.Errorf("%s: %s %v", name, got, err)
		}
	}
}

func TestVerifyTarballMismatchOrInvalidKeepsFile(t *testing.T) {
	p := writeTemp(t, []byte("tarball"))
	for _, text := range []string{sha1Hex([]byte("anders")), sha256Hex([]byte("anders")), "onzin", ""} {
		if _, err := VerifyTarball(p, text); err == nil || !strings.Contains(err.Error(), "checksum klopt niet") {
			t.Errorf("%q: %v", text, err)
		}
	}
	if _, err := os.Stat(p); err != nil {
		t.Fatal("VerifyTarball mag het bestand niet verwijderen")
	}
}

func TestVersionProblemListsAvailableVersions(t *testing.T) {
	sup := []string{"2025.1.2.0-b110", "2025.1.0.0-b168"}
	if VersionProblem("2025.1.0.0-b168", sup) != "" {
		t.Fatal("bekende versie is geen probleem")
	}
	msg := VersionProblem("2025.1", sup)
	for _, want := range []string{"2025.1", "2025.1.2.0-b110", "2025.1.0.0-b168"} {
		if !strings.Contains(msg, want) {
			t.Errorf("%q mist %q", msg, want)
		}
	}
	if m := VersionProblem("x", nil); m == "" || !strings.Contains(m, "geen") {
		t.Errorf("%q", m)
	}
}
