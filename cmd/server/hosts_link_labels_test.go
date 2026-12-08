package main

import (
	"strings"
	"testing"
)

// Het koppelformulier heet Adres/Wachtwoord/Naam; het handmatige formulier gebruikt andere labels, zodat
// een tester op label nooit het verkeerde veld vult.
func TestLinkFormLabelsDoNotClashWithManualForm(t *testing.T) {
	src := readText(t, hostsWeb+"link_view.ts")
	for _, bad := range []string{`"Proxmox-server"`, `"Weergave (optioneel)"`, `btn("Annuleren"`} {
		if strings.Contains(src, bad) {
			t.Errorf("link_view.ts gebruikt nog %q", bad)
		}
	}
	for _, want := range []string{`"link_adres", "Adres"`, `"link_naam", "Naam"`, `"link_wachtwoord", "Wachtwoord"`} {
		if !strings.Contains(src, want) {
			t.Errorf("link_view.ts mist %q", want)
		}
	}
	manual := readText(t, hostsWeb+"manual_form_view.ts")
	for _, bad := range []string{`label: "Naam"`, `label: "Adres"`} {
		if strings.Contains(manual, bad) {
			t.Errorf("manual_form_view.ts botst met het koppelformulier: %q", bad)
		}
	}
}
