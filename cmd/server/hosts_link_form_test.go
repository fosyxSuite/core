package main

import (
	"strings"
	"testing"
)

const hostsWeb = "../../web/src/features/hosts/"

// Het wachtwoordveld is new-password; het beheerdersveld is nooit autocomplete="username"; het token-geheim is een password-veld.
func TestLinkFormAutocompleteAttributes(t *testing.T) {
	src := readText(t, hostsWeb+"link_view.ts")
	for _, want := range []string{
		`mkField("link_wachtwoord", "Wachtwoord", "password", "new-password"`,
		`input.setAttribute("autocomplete", "off")`,
		`form.setAttribute("autocomplete", "off")`,
		`bv. proxmox.mijndomein.nl of IP-adres`,
		`submit.textContent = on ? "Koppelen…" : "Koppelen"`,
	} {
		if !strings.Contains(src, want) {
			t.Errorf("link_view.ts mist %q", want)
		}
	}
	if strings.Contains(src, `autocomplete", "username"`) {
		t.Error("beheerdersveld mag geen autocomplete=username hebben")
	}
	if !strings.Contains(src, "box.append(form, adv)") {
		t.Error("de beheerdersnaam moet buiten het wachtwoordformulier staan")
	}
	manual := readText(t, hostsWeb+"manual_form_view.ts")
	if !strings.Contains(manual, `{ name: "token_secret", label: "Token-geheim", type: "password" }`) ||
		!strings.Contains(manual, `{ name: "token_id", label: "Token-ID", type: "text" }`) {
		t.Error("manual_form_view.ts: Token-ID moet text en Token-geheim password zijn")
	}
}

// De namen naam en adres horen alleen bij het handmatige formulier; het koppelformulier gebruikt link_*-namen.
func TestLinkFormFieldNamesDoNotClashWithManualForm(t *testing.T) {
	src := readText(t, hostsWeb+"link_view.ts")
	for _, want := range []string{`mkField("link_adres"`, `mkField("link_naam"`, `mkField("link_wachtwoord"`} {
		if !strings.Contains(src, want) {
			t.Errorf("link_view.ts mist %q", want)
		}
	}
	for _, bad := range []string{`mkField("adres"`, `mkField("naam"`, `mkField("wachtwoord"`} {
		if strings.Contains(src, bad) {
			t.Errorf("link_view.ts mag %q niet gebruiken (botst met het handmatige formulier)", bad)
		}
	}
	manual := readText(t, hostsWeb+"manual_form_view.ts")
	for _, want := range []string{`{ name: "naam", label: "Titel (handmatig)", type: "text" }`, `{ name: "adres", label: "Server-URL (handmatig)", type: "text" }`} {
		if !strings.Contains(manual, want) {
			t.Errorf("manual_form_view.ts mist %q", want)
		}
	}
}

// fx-field zet het autocomplete-attribuut door naar het echte <input> in de gerenderde DOM.
func TestFxFieldForwardsAutocompleteToInput(t *testing.T) {
	src := readText(t, "../../web/src/features/huisstijl/lib/components.ts")
	if !strings.Contains(src, `autocomplete: this.getAttribute("autocomplete")`) {
		t.Error("fx-field geeft autocomplete niet door aan het input-element")
	}
}

// Token-ID en -geheim staan alleen in het dichtgeklapte 'Geavanceerd', buiten het koppelformulier.
func TestLinkFormHidesTokenFields(t *testing.T) {
	src := readText(t, hostsWeb+"link_view.ts")
	if !strings.Contains(src, `node("details", "token-panel")`) || strings.Contains(src, `.open = true`) {
		t.Error("Geavanceerd moet een dichtgeklapt details zijn")
	}
	if !strings.Contains(src, `node("summary", "", "Geavanceerd")`) || !strings.Contains(src, "Handmatig met Token-ID en Token-geheim") || !strings.Contains(src, "buildManualForm(") {
		t.Error("formulier mist Geavanceerd of het handmatige onderdeel")
	}
	if strings.Contains(src, `btn("Annuleren"`) {
		t.Error("formulier mag geen 'Annuleren' hebben")
	}
	if !strings.Contains(src, "form.append(adres, wachtwoord, naam, slot, status, actions)") {
		t.Error("het koppelformulier bevat alleen adres, wachtwoord, naam en de knoppen")
	}
	if !strings.Contains(src, "box.append(form, adv)") {
		t.Error("Geavanceerd staat buiten het wachtwoordformulier")
	}
	if strings.Contains(src, `mkField("token_`) {
		t.Error("tokenvelden horen alleen in het handmatige formulier")
	}
	view := readText(t, hostsWeb+"hosts_view.ts")
	if strings.Contains(view, "mountTokenPanel") || strings.Contains(view, "buildManualForm") || strings.Contains(view, "Handmatig met Token-ID") {
		t.Error("hosts_view mag geen tweede handmatig formulier tonen")
	}
	if !strings.Contains(view, `"Host toevoegen"`) || !strings.Contains(view, "closeForm") {
		t.Error("hosts_view moet een knop 'Host toevoegen' met sluitbaar formulier hebben")
	}
	detail := readText(t, hostsWeb+"host_detail_view.ts")
	for _, want := range []string{"Opnieuw testen", "Verwijderen", "hosts-detail-card"} {
		if !strings.Contains(detail, want) {
			t.Errorf("host_detail_view.ts mist %q", want)
		}
	}
	for _, bad := range []string{"token_secret", "Token-geheim", "tokennaam"} {
		if strings.Contains(detail, bad) || strings.Contains(view, bad) {
			t.Errorf("lijst of detail toont %q", bad)
		}
	}
}

// Het vakje 'Zelfondertekend certificaat accepteren' wordt niet bij het bouwen aan het formulier toegevoegd.
func TestSelfSignedBoxOnlyAfterCertError(t *testing.T) {
	src := readText(t, hostsWeb+"manual_form_view.ts")
	if strings.Contains(src, "form.append(certWrap") || strings.Contains(src, "certWrap.hidden") {
		t.Error("het vakje mag pas na certificaat_onbetrouwbaar in de DOM komen")
	}
	if !strings.Contains(src, "alert.before(certWrap)") || !strings.Contains(src, "certWrap.remove()") {
		t.Error("het vakje moet bij een certificaatfout verschijnen en bij een andere fout verdwijnen")
	}
}

// pages.ts mag het koppelformulier nooit vervangen door het oude handmatige formulier.
func TestPagesDoesNotReplaceLinkForm(t *testing.T) {
	pages := readText(t, hostsWeb+"pages.ts")
	for _, bad := range []string{"mountManual", "buildManualForm", "manual_form_view"} {
		if strings.Contains(pages, bad) {
			t.Errorf("pages.ts mag %q niet bevatten", bad)
		}
	}
	for _, want := range []string{"renderHosts", "renderHostDetail", "attachSetupHelp", `roles: ["admin"]`, `path: "/hosts/:id"`} {
		if !strings.Contains(pages, want) {
			t.Errorf("pages.ts mist %q", want)
		}
	}
}

// De lege meldingsbalk is onzichtbaar; de kop heeft een ondertitel; de lege staat is één kaart met de knop erin.
func TestHostsCSSHidesEmptyNotice(t *testing.T) {
	css := readText(t, hostsWeb+"overview.css")
	for _, want := range []string{".fx-notice:empty", "[hidden] { display: none; }", "repeat(2, 1fr)"} {
		if !strings.Contains(css, want) {
			t.Errorf("overview.css mist %q", want)
		}
	}
}

func TestHostsViewHasHeaderAndSingleForm(t *testing.T) {
	view := readText(t, hostsWeb+"hosts_view.ts")
	for _, want := range []string{"Beheer je Proxmox-hosts en bekijk de beschikbare capaciteit", "hosts-empty", `"–"`, "buildLinkForm", "Geen hosts gevonden"} {
		if !strings.Contains(view, want) {
			t.Errorf("hosts_view.ts mist %q", want)
		}
	}
	if strings.Count(view, "buildLinkForm(") != 1 {
		t.Error("er mag maar één koppelformulier gebouwd worden")
	}
}
