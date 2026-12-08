package huisstijl

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"
)

func TestCSSContainsEveryTokenInBothThemes(t *testing.T) {
	source, tokens := readTokens(t)
	css, err := Generate(source)
	if err != nil {
		t.Fatal(err)
	}

	names := strings.Fields(`
		color-background color-surface color-surface-raised color-text color-text-muted
		color-primary color-secondary color-accent color-success color-warning color-error color-info color-on-fill
		focus-color focus-width focus-offset font-sans font-mono
		font-size-sm font-size-md font-size-lg font-size-xl font-size-2xl
		line-height-tight line-height-normal space-1 space-2 space-3 space-4 space-6 space-8 space-12
		radius-sm radius-md radius-lg radius-pill shadow-sm shadow-md
	`)
	slices.Sort(names)

	style := string(css)
	lightStart := ":root,\n[data-fosyx-theme=\"light\"] {\n"
	darkStart := "[data-fosyx-theme=\"dark\"] {\n"
	_, blocks, found := strings.Cut(style, lightStart)
	if !found {
		t.Fatal("standaard lichtthema ontbreekt")
	}
	light, dark, found := strings.Cut(blocks, "\n"+darkStart)
	if !found {
		t.Fatal("donker thema ontbreekt")
	}

	for _, theme := range []struct {
		name, block string
		palette     map[string]string
	}{
		{"licht", light, tokens.Light},
		{"donker", dark, tokens.Dark},
	} {
		t.Run(theme.name, func(t *testing.T) {
			var expected strings.Builder
			for _, name := range names {
				value := theme.palette[name]
				if value == "" {
					value = tokens.Shared[name]
				}
				if value == "" {
					t.Fatalf("vereiste waarde ontbreekt: %s", name)
				}
				fmt.Fprintf(&expected, "  --fosyx-%s: %s;\n", name, value)
			}
			expected.WriteString("}\n")
			if theme.block != expected.String() {
				t.Errorf("onverwacht themablok:\n%s", theme.block)
			}
		})
	}
}

func TestHuisstijlgidsEnContrast(t *testing.T) {
	_, tokens := readTokens(t)
	data, err := os.ReadFile("huisstijl.md")
	if err != nil {
		t.Fatal(err)
	}
	guide := string(data)

	for _, name := range paletteNames {
		requireDocValues(t, guide, name, tokens.Light[name], tokens.Dark[name])
	}
	for name, value := range tokens.Shared {
		requireDocValues(t, guide, name, value)
	}
	for _, instruction := range []string{
		`go run ./cmd/fosyx-tokens features/huisstijl/tokens.json features/huisstijl/fosyx-tokens.css`,
		`<link rel="stylesheet" href="/assets/fosyx-tokens.css">`,
		`<html lang="nl" data-fosyx-theme="dark">`,
		`outline-offset: var(--fosyx-focus-offset)`,
	} {
		if !strings.Contains(guide, instruction) {
			t.Errorf("instructie ontbreekt: %s", instruction)
		}
	}

	neutral := []string{"color-background", "color-surface", "color-surface-raised"}
	fills := []string{"color-primary", "color-secondary", "color-accent",
		"color-success", "color-warning", "color-error", "color-info"}
	for _, group := range []struct {
		foregrounds, backgrounds []string
		minimum                  float64
	}{
		{[]string{"color-text", "color-text-muted", "color-primary"}, neutral, 4.5},
		{[]string{"color-on-fill"}, fills, 4.5},
		{[]string{"focus-color"}, neutral, 3},
	} {
		minimum := strings.ReplaceAll(fmt.Sprintf("%g", group.minimum), ".", ",")
		row := fmt.Sprintf("| %s | %s | %s:1 |",
			docNames(group.foregrounds, ", "), docNames(group.backgrounds, ", "), minimum)
		if !strings.Contains(guide, row) {
			t.Errorf("verwachte kleurcombinaties ontbreken in gids: %s", row)
		}
		for _, theme := range []struct {
			name   string
			colors map[string]string
		}{{"licht", tokens.Light}, {"donker", tokens.Dark}} {
			for _, fg := range group.foregrounds {
				for _, bg := range group.backgrounds {
					ratio := contrast(t, theme.colors[fg], theme.colors[bg])
					if ratio < group.minimum {
						t.Errorf("%s %s op %s: %.3f:1, vereist %.1f:1",
							theme.name, fg, bg, ratio, group.minimum)
					}
				}
			}
		}
	}
}

func TestLettertypenZijnGeneriekeBrowserfamilies(t *testing.T) {
	_, tokens := readTokens(t)
	for name, expected := range map[string]string{
		"font-sans": "system-ui, sans-serif",
		"font-mono": "ui-monospace, monospace",
	} {
		if got := tokens.Shared[name]; got != expected {
			t.Errorf("%s = %q, verwacht %q", name, got, expected)
		}
	}
}

func readTokens(t *testing.T) ([]byte, Tokens) {
	t.Helper()
	source, err := os.ReadFile("tokens.json")
	if err != nil {
		t.Fatal(err)
	}
	var tokens Tokens
	if err := json.Unmarshal(source, &tokens); err != nil {
		t.Fatal(err)
	}
	return source, tokens
}

func requireDocValues(t *testing.T, guide, name string, values ...string) {
	t.Helper()
	prefix := "| `" + name + "` | " + docNames(values, " | ") + " |"
	if !strings.Contains(guide, prefix) {
		t.Errorf("gids mist %s met waarden %v", name, values)
	}
}

func docNames(names []string, separator string) string {
	return "`" + strings.Join(names, "`"+separator+"`") + "`"
}

func contrast(t *testing.T, a, b string) float64 {
	t.Helper()
	first, second := luminance(t, a), luminance(t, b)
	return (math.Max(first, second) + 0.05) / (math.Min(first, second) + 0.05)
}

func luminance(t *testing.T, color string) float64 {
	t.Helper()
	if len(color) != 7 || color[0] != '#' {
		t.Fatalf("verwacht #RRGGBB, kreeg %q", color)
	}
	var luminance float64
	for index, weight := range []float64{0.2126, 0.7152, 0.0722} {
		start := 1 + index*2
		channel, err := strconv.ParseUint(color[start:start+2], 16, 8)
		if err != nil {
			t.Fatal(err)
		}
		srgb := float64(channel) / 255
		linear := srgb / 12.92
		if srgb > 0.04045 {
			linear = math.Pow((srgb+0.055)/1.055, 2.4)
		}
		luminance += weight * linear
	}
	return luminance
}
