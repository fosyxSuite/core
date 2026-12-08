package hosts

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func envOf(v string) func(string) string {
	return func(k string) string {
		if k == KeyEnv {
			return v
		}
		return ""
	}
}

func TestResolveKeyCreatesFileWith0600(t *testing.T) {
	dir := t.TempDir()
	key := ResolveKey(envOf(""), dir)
	if len(key) != 32 {
		t.Fatalf("sleutellengte %d", len(key))
	}
	st, err := os.Stat(filepath.Join(dir, KeyFileName))
	if err != nil {
		t.Fatal(err)
	}
	if st.Mode().Perm() != 0o600 {
		t.Errorf("rechten %v", st.Mode().Perm())
	}
}

func TestResolveKeyReusesStoredKeyAfterRestart(t *testing.T) {
	dir := t.TempDir()
	a := ResolveKey(envOf(""), dir)
	b := ResolveKey(envOf(""), dir)
	if !bytes.Equal(a, b) || len(a) != 32 {
		t.Error("sleutel niet hergebruikt")
	}
}

func TestResolveKeyEnvWinsAndCreatesNoFile(t *testing.T) {
	dir := t.TempDir()
	raw := strings.Repeat("ab", 32)
	key := ResolveKey(envOf(raw), dir)
	want, _ := ParseKey(raw)
	if !bytes.Equal(key, want) {
		t.Error("env-sleutel niet gebruikt")
	}
	if _, err := os.Stat(filepath.Join(dir, KeyFileName)); !os.IsNotExist(err) {
		t.Error("er mag geen sleutelbestand komen")
	}
}

func TestResolveKeyEnvIgnoresExistingFile(t *testing.T) {
	dir := t.TempDir()
	_ = ResolveKey(envOf(""), dir)
	raw := strings.Repeat("cd", 32)
	want, _ := ParseKey(raw)
	if !bytes.Equal(ResolveKey(envOf(raw), dir), want) {
		t.Error("env moet voorgaan")
	}
}

func TestResolveKeyWithoutDataDirIsNil(t *testing.T) {
	if ResolveKey(envOf(""), "") != nil {
		t.Error("zonder DATA_DIR geen sleutel")
	}
}
