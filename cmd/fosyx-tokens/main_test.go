package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestGeneratorCommand(t *testing.T) {
	dir := t.TempDir()
	binary := filepath.Join(dir, "fosyx-tokens")
	if log, err := exec.Command("go", "build", "-o", binary, ".").CombinedOutput(); err != nil {
		t.Fatalf("generator bouwen: %v\n%s", err, log)
	}
	assetDir := filepath.Join("..", "..", "features", "huisstijl")
	jsonPath := filepath.Join(assetDir, "tokens.json")
	source := string(readFile(t, jsonPath))

	t.Run("byte-identiek", func(t *testing.T) {
		target := filepath.Join(t.TempDir(), "fosyx-tokens.css")
		writeFile(t, target, []byte("/* verouderde CSS */\n"))
		if out, err := exec.Command(binary, jsonPath, target).CombinedOutput(); err != nil {
			t.Fatalf("generator: %v\n%s", err, out)
		}
		if !bytes.Equal(readFile(t, target), readFile(t, filepath.Join(assetDir, "fosyx-tokens.css"))) {
			t.Fatal("gegenereerde bytes verschillen van de ingecheckte CSS")
		}
	})

	cases := []struct {
		name, input, diagnostic string
	}{
		{"leeg", "", "tokens.json"},
		{"ongeldig JSON", `{"shared":`, "tokens.json"},
		{"extra JSON", source + `{}`, "tokens.json"},
		{"null", `null`, "tokens.json"},
		{"ontbrekend gedeeld", strings.Replace(source,
			`"font-sans": "system-ui, sans-serif",`, "", 1), "font-sans"},
		{"ontbrekend licht", strings.Replace(source,
			`"color-warning": "#805000",`, "", 1), "color-warning"},
		{"ontbrekend donker", strings.Replace(source,
			`"color-warning": "#FFCD75",`, "", 1), "color-warning"},
		{"ongeldige kleur", strings.Replace(source, `"#805000"`, `"orange"`, 1), "color-warning"},
		{"lege waarde", strings.Replace(source, `"system-ui, sans-serif"`, `" "`, 1), "font-sans"},
		{"ongeldige CSS-waarde", strings.Replace(source,
			`"system-ui, sans-serif"`, `"url(remote)"`, 1), "font-sans"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			input := filepath.Join(dir, "tokens.json")
			target := filepath.Join(dir, "fosyx-tokens.css")
			before := []byte("/* bestaand stylesheet */\n")
			writeFile(t, input, []byte(tc.input))
			writeFile(t, target, before)

			var stderr bytes.Buffer
			cmd := exec.Command(binary, input, target)
			cmd.Stderr = &stderr
			err := cmd.Run()
			exit, ok := err.(*exec.ExitError)
			if !ok || exit.ExitCode() != 1 {
				t.Fatalf("verwacht foutstatus 1 van het proces, kreeg %v", err)
			}
			if !strings.HasPrefix(stderr.String(), "fosyx-tokens: ") ||
				!strings.Contains(stderr.String(), tc.diagnostic) {
				t.Fatalf("onverwachte foutmelding: %q", stderr.String())
			}
			if !bytes.Equal(readFile(t, target), before) {
				t.Fatal("ongeldige invoer heeft het bestaande stylesheet gewijzigd")
			}
		})
	}
}

func readFile(t *testing.T, path string) []byte {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func writeFile(t *testing.T, path string, data []byte) {
	t.Helper()
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
}
