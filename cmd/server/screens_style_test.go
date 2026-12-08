package main

import (
	"path/filepath"
	"regexp"
	"testing"
)

// Scherm-CSS die al volledig op huisstijl-tokens staat: geen hex/rgb-kleuren en geen vaste lettertypen.
// Voeg hier elk scherm-CSS-bestand toe zodra het is omgezet.
var tokenOnlyCSS = []string{"hosts/hosts.css", "huisstijl/shell.css", "databases/databases.css"}

func TestScreenCSSUsesTokensOnly(t *testing.T) {
	bad := regexp.MustCompile(`#[0-9a-fA-F]{3,8}\b|rgba?\(|Georgia|font-family:\s*(ui-monospace|"?Roboto|system-ui|Arial)`)
	for _, f := range tokenOnlyCSS {
		css := readText(t, filepath.Join("../../web/src/features", f))
		if m := bad.FindString(css); m != "" {
			t.Errorf("%s bevat hardgecodeerde waarde %q; gebruik var(--fosyx-...)", f, m)
		}
	}
}
