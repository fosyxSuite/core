package hosts

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"reflect"
	"strings"
	"testing"
)

// Nep-antwoorden van Proxmox (zelfde vorm als de echte API; overgenomen uit FosyxDBM).
const (
	tplStorageJSON = `{"data":[
		{"storage":"local","type":"dir","content":"iso,vztmpl,backup","active":1,"total":100,"used":10,"avail":90},
		{"storage":"off","type":"dir","content":"vztmpl","active":0},
		{"storage":"lvm","type":"lvmthin","content":"rootdir,images","active":1},
		{"storage":"fake","type":"dir","content":"vztmpl2,iso","active":1}]}`
	tplContentJSON = `{"data":[
		{"volid":"local:vztmpl/debian-12-standard_12.7-1_amd64.tar.zst","content":"vztmpl","format":"tzst","size":123},
		{"volid":"","content":"vztmpl"},
		{"volid":"local:iso/x.iso","content":"iso","format":"iso","size":5}]}`
	tplAplJSON = `{"data":[
		{"template":"debian-12-standard_12.7-1_amd64.tar.zst","package":"debian-12-standard","os":"debian-12","type":"lxc","version":"12.7-1","section":"system","description":"Debian 12","size":123456},
		{"package":"no-template"}]}`
)

func decodeRows[T any](t *testing.T, js string) []T {
	t.Helper()
	var env struct {
		Data []T `json:"data"`
	}
	if err := json.Unmarshal([]byte(js), &env); err != nil {
		t.Fatal(err)
	}
	return env.Data
}

func TestTemplateStorageNamesKeepsOnlyActiveVztmplStorage(t *testing.T) {
	got := TemplateStorageNames(decodeRows[StorageRow](t, tplStorageJSON))
	if !reflect.DeepEqual(got, []string{"local"}) {
		t.Fatalf("%v", got)
	}
	if empty := TemplateStorageNames(nil); empty == nil || len(empty) != 0 {
		t.Fatalf("leeg hoort een lege, niet-nil lijst te zijn: %v", empty)
	}
}

func TestTemplateVolIDsGivesFullVolumeIDsOfTemplatesOnly(t *testing.T) {
	got := TemplateVolIDs(decodeRows[ContentRow](t, tplContentJSON))
	if !reflect.DeepEqual(got, []string{"local:vztmpl/debian-12-standard_12.7-1_amd64.tar.zst"}) {
		t.Fatalf("%v", got)
	}
	if empty := TemplateVolIDs(nil); empty == nil || len(empty) != 0 {
		t.Fatalf("leeg: %v", empty)
	}
}

func TestApplianceJSONKeepsFieldsAndReadsSizeLeniently(t *testing.T) {
	rows := decodeRows[Appliance](t, tplAplJSON)
	if len(rows) != 2 {
		t.Fatalf("%+v", rows)
	}
	a := rows[0]
	if a.Template != "debian-12-standard_12.7-1_amd64.tar.zst" || a.Package != "debian-12-standard" || a.OS != "debian-12" ||
		a.Type != "lxc" || a.Version != "12.7-1" || a.Section != "system" || a.Description != "Debian 12" || a.Size != 123456 {
		t.Fatalf("%+v", a)
	}
	for in, want := range map[string]FlexInt{`42`: 42, `"42"`: 42, `null`: 0, `"x"`: 0, `-5`: 0, `12.5`: 0, `""`: 0} {
		var f FlexInt
		if err := json.Unmarshal([]byte(in), &f); err != nil || f != want {
			t.Errorf("size %s: %d %v (wil %d)", in, f, err, want)
		}
	}
}

func TestCleanAppliancesDropsEmptyAndNonLXCDedupesAndSorts(t *testing.T) {
	in := []Appliance{
		{Template: "b.tar.zst", Type: "lxc", Version: "1"},
		{Package: "zonder-template"},
		{Template: "  ", Type: "lxc"},
		{Template: "a.tar.zst", Type: ""},
		{Template: "vm.iso", Type: "qemu"},
		{Template: "b.tar.zst", Type: "lxc", Version: "2"},
	}
	orig := append([]Appliance(nil), in...)
	got := CleanAppliances(in)
	if len(got) != 2 || got[0].Template != "a.tar.zst" || got[1].Template != "b.tar.zst" || got[1].Version != "1" {
		t.Fatalf("%+v", got)
	}
	if !reflect.DeepEqual(in, orig) {
		t.Fatal("invoer is gewijzigd")
	}
	if empty := CleanAppliances(nil); empty == nil || len(empty) != 0 {
		t.Fatalf("leeg: %v", empty)
	}
}

func TestFilterTemplatesIsCaseInsensitiveOnNameAndMapsFields(t *testing.T) {
	as := []Appliance{
		{Template: "debian-12-standard_12.7-1_amd64.tar.zst", Version: "12.7-1", Description: "Debian 12", Size: 123},
		{Template: "ubuntu-24.04-standard_24.04-2_amd64.tar.zst", Version: "24.04-2", Description: "Ubuntu mét Debian-sfeer"},
	}
	got := FilterTemplates(as, "  DEBIAN ")
	want := []TemplateInfo{{Naam: as[0].Template, Versie: "12.7-1", Omschrijving: "Debian 12", Grootte: 123}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("%+v", got)
	}
	for _, q := range []string{"", "   "} {
		if all := FilterTemplates(as, q); len(all) != 2 || all[1].Naam != as[1].Template {
			t.Errorf("q %q: %+v", q, all)
		}
	}
	if none := FilterTemplates(as, "zzz"); none == nil || len(none) != 0 {
		t.Fatalf("geen treffers hoort [] te zijn: %v", none)
	}
	if nilIn := FilterTemplates(nil, ""); nilIn == nil {
		t.Fatal("nooit nil")
	}
}

func TestTemplateVolIDAndTemplatePresent(t *testing.T) {
	if got := TemplateVolID("local", "x.tar.zst"); got != "local:vztmpl/x.tar.zst" {
		t.Fatalf("%q", got)
	}
	vols := []string{"local:vztmpl/x.tar.zst", "nfs:vztmpl/y.tar.zst"}
	if !TemplatePresent(vols, "local", "x.tar.zst") || !TemplatePresent(vols, "nfs", "y.tar.zst") {
		t.Error("aanwezig template niet gevonden")
	}
	if TemplatePresent(vols, "local", "y.tar.zst") || TemplatePresent(vols, "nfs", "x.tar.zst") || TemplatePresent(nil, "local", "x.tar.zst") {
		t.Error("niet-aanwezig template als aanwezig gemeld")
	}
}

func TestValidateDownloadInput(t *testing.T) {
	good := TemplateDownloadInput{Template: "debian-12-standard_12.7-1_amd64.tar.zst", Storage: "local"}
	if got := ValidateDownloadInput(good); got == nil || len(got) != 0 {
		t.Fatalf("geldig: %v", got)
	}
	for _, in := range []TemplateDownloadInput{{}, {Template: "  ", Storage: "\t"}} {
		got := ValidateDownloadInput(in)
		if len(got) != 2 || !strings.Contains(got["template"], "verplicht") || !strings.Contains(got["storage"], "verplicht") {
			t.Errorf("leeg %+v: %v", in, got)
		}
	}
	for _, tpl := range []string{"../x.tar.zst", "local:vztmpl/x.tar.zst", "a b.tar.zst", "x;y", strings.Repeat("a", 201)} {
		got := ValidateDownloadInput(TemplateDownloadInput{Template: tpl, Storage: "local"})
		if len(got) != 1 || !strings.Contains(got["template"], "ongeldig") || strings.Contains(got["template"], "; ") {
			t.Errorf("template %q: %v", tpl, got)
		}
	}
	for _, st := range []string{"lo cal", "local:x", "a/b", strings.Repeat("a", 101)} {
		got := ValidateDownloadInput(TemplateDownloadInput{Template: good.Template, Storage: st})
		if len(got) != 1 || !strings.Contains(got["storage"], "ongeldig") {
			t.Errorf("storage %q: %v", st, got)
		}
	}
}

func TestCheckDownloadTarget(t *testing.T) {
	apps := []Appliance{{Template: "debian-12-standard_12.7-1_amd64.tar.zst"}}
	storages := []string{"local", "nfs"}
	in := TemplateDownloadInput{Template: " debian-12-standard_12.7-1_amd64.tar.zst ", Storage: " local "}
	if got := CheckDownloadTarget(in, apps, storages); got == nil || len(got) != 0 {
		t.Fatalf("geldig: %v", got)
	}
	got := CheckDownloadTarget(TemplateDownloadInput{Template: "nope.tar.zst", Storage: "nvme"}, apps, storages)
	if len(got) != 2 || !strings.Contains(got["template"], "onbekend") || !strings.Contains(got["storage"], "onbekend") {
		t.Fatalf("%v", got)
	}
	for _, msg := range got {
		if strings.Contains(msg, "; ") {
			t.Errorf("melding bevat '; ': %q", msg)
		}
	}
	if got := CheckDownloadTarget(in, nil, nil); len(got) != 2 {
		t.Fatalf("lege catalogus: %v", got)
	}
}

func TestTemplateProxmoxErrorMapsWithoutLeakingDetails(t *testing.T) {
	if TemplateProxmoxError(nil) != nil {
		t.Fatal("nil blijft nil")
	}
	cases := []struct {
		in   error
		want error
	}{
		{ErrTokenInvalid, ErrTemplateRights},
		{fmt.Errorf("%w", ErrHostUnreachable), ErrHostUnreachable},
		{context.DeadlineExceeded, ErrHostUnreachable},
		{context.Canceled, ErrHostUnreachable},
		{ErrTemplateRights, ErrTemplateRights},
		{ErrProxmoxFailed, ErrProxmoxFailed},
		{ErrNoKey, ErrNoKey},
		{errors.New("proxmox: status 500 met geheim " + secret), ErrProxmoxFailed},
	}
	for _, c := range cases {
		got := TemplateProxmoxError(c.in)
		if !errors.Is(got, c.want) || strings.Contains(got.Error(), secret) || strings.Contains(got.Error(), "500") {
			t.Errorf("%v -> %v (wil %v)", c.in, got, c.want)
		}
	}
	if !strings.Contains(ErrTemplateRights.Error(), TemplatePrivilege) {
		t.Errorf("de melding noemt het vereiste recht niet: %v", ErrTemplateRights)
	}
}

func TestAdjustStatusTurnsAlreadyPresentInto200(t *testing.T) {
	present := []byte(`{"status":"already_present","template":"x","storage":"local"}`)
	started := []byte(`{"status":"started","task_id":"UPID:x"}`)
	cases := []struct {
		status int
		body   []byte
		want   int
	}{
		{http.StatusAccepted, present, http.StatusOK},
		{http.StatusAccepted, started, http.StatusAccepted},
		{http.StatusOK, present, http.StatusOK},
		{http.StatusBadRequest, present, http.StatusBadRequest},
	}
	for _, c := range cases {
		if got := adjustStatus(c.status, c.body); got != c.want {
			t.Errorf("%d %s: %d (wil %d)", c.status, c.body, got, c.want)
		}
	}
}
