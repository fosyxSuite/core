package huisstijl

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"regexp"
	"slices"
	"sort"
	"strings"
)

// Generate zet de JSON-bron om in een compleet stylesheet of geeft een fout.
func Generate(data []byte) ([]byte, error) {
	tokens, err := decodeTokens(data)
	if err != nil {
		return nil, err
	}
	groups := []struct {
		name     string
		values   map[string]string
		required []string
		colors   bool
	}{
		{"shared", tokens.Shared, sharedNames[:], false},
		{"light", tokens.Light, paletteNames[:], true},
		{"dark", tokens.Dark, paletteNames[:], true},
	}
	for _, group := range groups {
		if err := validateGroup(group.values, group.required, group.colors); err != nil {
			return nil, fmt.Errorf("%s: %w", group.name, err)
		}
	}
	css := cssHeader + renderTheme(lightSelector, tokens.Shared, tokens.Light) +
		"\n" + renderTheme(darkSelector, tokens.Shared, tokens.Dark)
	return []byte(css), nil
}

// decodeTokens leest precies één JSON-object in Tokens. Weiger lege invoer,
// syntaxfouten, null als geheel, onbekende velden op hoofdniveau en alle
// niet-witruimte na het object. Decodeer naar *Tokens om null te herkennen.
// Gebruik json.Decoder met DisallowUnknownFields en vereis io.EOF bij de tweede Decode.
func decodeTokens(data []byte) (Tokens, error) {
	// Controleer na het eerste object ook het einde van de invoer.
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	var tokens *Tokens
	if err := decoder.Decode(&tokens); err != nil {
		return Tokens{}, fmt.Errorf("tokenobject lezen: %w", err)
	}
	if tokens == nil {
		return Tokens{}, fmt.Errorf("verwacht een tokenobject, kreeg null")
	}
	var extra json.RawMessage
	switch err := decoder.Decode(&extra); err {
	case io.EOF:
		return *tokens, nil
	case nil:
		return Tokens{}, fmt.Errorf("extra JSON na het tokenobject")
	default:
		return Tokens{}, fmt.Errorf("ongeldige invoer na het tokenobject: %w", err)
	}
}

// validateGroup vereist exact de opgegeven sleutels en benoemt een ontbrekende,
// onbekende of ongeldige sleutel in de fout. Weiger lege en uitsluitend uit
// spaties bestaande waarden. Voor colors accepteer je alleen #RRGGBB.
// Voor gedeelde waarden accepteer je alleen ASCII-letters, cijfers, spaties,
// punten, komma's, koppeltekens, percentages en ronde haakjes. Sta haakjes
// uitsluitend toe voor rgba(...) in schaduwwaarden, met vier numerieke kanalen
// en zonder geneste haakjes. Behoud geaccepteerde waarden letterlijk.
func validateGroup(values map[string]string, required []string, colors bool) error {
	// Valideer de waarden voordat de generator ze letterlijk in CSS zet.
	names := make([]string, 0, len(values))
	for name := range values {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		if !slices.Contains(required, name) {
			return fmt.Errorf("onbekende sleutel %q", name)
		}
	}
	for _, name := range required {
		value, found := values[name]
		if !found {
			return fmt.Errorf("ontbrekende sleutel %q", name)
		}
		if colors {
			if valid, _ := regexp.MatchString(`^#[0-9A-Fa-f]{6}$`, value); !valid {
				return fmt.Errorf("ongeldige kleur voor %q, verwacht #RRGGBB", name)
			}
		} else if !validSharedValue(name, value) {
			return fmt.Errorf("ongeldige waarde voor %q", name)
		}
	}
	return nil
}

// validSharedValue controleert gewone tekens en volledige rgba-aanroepen in schaduwen.
func validSharedValue(name, value string) bool {
	if strings.TrimSpace(value) == "" {
		return false
	}
	if strings.ContainsAny(value, "()") && strings.HasPrefix(name, "shadow-") {
		const channel = `-?(?:[0-9]*\.[0-9]+|[0-9]+)`
		rgba := regexp.MustCompile(`rgba\( *(?:` + channel + ` *, *){3}` + channel + ` *\)`)
		for _, match := range rgba.FindAllStringIndex(value, -1) {
			start, end := match[0], match[1]
			if start > 0 && !strings.ContainsRune(" ,", rune(value[start-1])) {
				return false
			}
			if end < len(value) && !strings.ContainsRune(" ,", rune(value[end])) {
				return false
			}
		}
		value = rgba.ReplaceAllString(value, "")
	}
	valid, _ := regexp.MatchString(`^[a-zA-Z0-9 .,%\-]*$`, value)
	return valid
}

// renderTheme voegt de gedeelde en de themaspecifieke tokens samen zonder de
// invoer te wijzigen. Sorteer alle namen alfabetisch en schrijf selector +
// " {\n", per naam "  --fosyx-naam: waarde;\n", en afsluitend "}\n".
func renderTheme(selector string, shared, palette map[string]string) string {
	// Combine shared and palette, with palette overriding shared
	combined := make(map[string]string)
	for k, v := range shared {
		combined[k] = v
	}
	for k, v := range palette {
		combined[k] = v
	}

	// Collect and sort keys
	keys := make([]string, 0, len(combined))
	for k := range combined {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	// Build CSS block
	var sb strings.Builder
	sb.WriteString(selector)
	sb.WriteString(" {\n")
	for _, k := range keys {
		sb.WriteString("  ")
		sb.WriteString(cssPrefix)
		sb.WriteString(k)
		sb.WriteString(": ")
		sb.WriteString(combined[k])
		sb.WriteString(";\n")
	}
	sb.WriteString("}\n")
	return sb.String()
}
