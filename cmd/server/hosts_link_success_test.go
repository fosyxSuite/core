package main

import (
	"strings"
	"testing"
)

// Bij een geslaagde koppeling ververst de lijst, sluit het formulier en komt daarna de melding 'Host gekoppeld.'.
func TestLinkSuccessClosesFormThenShowsNotice(t *testing.T) {
	link := readText(t, hostsWeb+"link_view.ts")
	iOK := strings.Index(link, "if (r.ok) {")
	iWait := strings.Index(link, "await onLinked();")
	iMsg := strings.Index(link, `notice.show("success", "Host gekoppeld.")`)
	iErr := strings.Index(link, "if (r.cancelled)")
	if iOK < 0 || iWait < iOK || iMsg < iWait || iErr < iMsg {
		t.Fatalf("volgorde in link_view.ts klopt niet: ok=%d onLinked=%d melding=%d fout=%d", iOK, iWait, iMsg, iErr)
	}
	view := readText(t, hostsWeb+"hosts_view.ts")
	if !strings.Contains(view, "await refresh(ctx); closeForm();") {
		t.Error("onLinked moet eerst verversen en dan het formulier sluiten")
	}
	if !strings.Contains(view, `slot.replaceChildren(); delete page.dataset.formOpen`) {
		t.Error("closeForm moet het formulier uit de DOM halen")
	}
}

// Bij een mislukte koppeling blijft het formulier open (geen onLinked) en komt de fout in de melding.
func TestLinkFailureKeepsFormOpen(t *testing.T) {
	link := readText(t, hostsWeb+"link_view.ts")
	i := strings.Index(link, "if (r.cancelled)")
	if i < 0 {
		t.Fatal("foutafhandeling ontbreekt")
	}
	rest := link[i:]
	if strings.Contains(rest, "onLinked()") || strings.Contains(rest, "form.reset()") {
		t.Error("na een fout mag het formulier niet worden gewist of gesloten")
	}
	if !strings.Contains(rest, `notice.show("error", r.message)`) {
		t.Error("de foutmelding moet in de melding komen")
	}
}

// Het formulier heeft geen 'Annuleren'; opnieuw op 'Host toevoegen' klikken sluit het.
func TestFormClosesByTogglingAddButton(t *testing.T) {
	link := readText(t, hostsWeb+"link_view.ts")
	if strings.Contains(link, "Annuleren") || strings.Contains(link, "onCancel") {
		t.Error("koppelformulier mag geen Annuleren hebben")
	}
	view := readText(t, hostsWeb+"hosts_view.ts")
	if !strings.Contains(view, "if (page.dataset.formOpen) { closeForm(); return; }") {
		t.Error("'Host toevoegen' moet het open formulier sluiten")
	}
}

// Een user ziet geen hostbeheer: rol komt van de sessie.
func TestHostsPageChecksRoleFromSession(t *testing.T) {
	view := readText(t, hostsWeb+"hosts_view.ts")
	for _, want := range []string{"operationsApi.me()", `me.role !== "admin"`, "denied(content)"} {
		if !strings.Contains(view, want) {
			t.Errorf("hosts_view.ts mist %q", want)
		}
	}
}

// De meldingsbalk is verborgen tot er een melding in staat.
func TestNoticeHiddenUntilShown(t *testing.T) {
	view := readText(t, hostsWeb+"hosts_view.ts")
	for _, want := range []string{`notice.style.display = "none"`, `notice.style.display = ""`} {
		if !strings.Contains(view, want) {
			t.Errorf("hosts_view.ts mist %q", want)
		}
	}
}
