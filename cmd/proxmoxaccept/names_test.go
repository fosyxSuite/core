package main

import (
	"reflect"
	"strings"
	"testing"
)

func TestIsAcceptNameOnlyExactPrefix(t *testing.T) {
	cases := map[string]bool{
		"dt-accept-db-1":   true,
		"dt-accept-x":      true,
		"dt-accept-":       false,
		"dt-accept":        false,
		"dt-acceptx":       false,
		"prod-dt-accept-1": false,
		" dt-accept-1":     false,
		"DT-ACCEPT-1":      false,
		"":                 false,
		"web":              false,
	}
	for name, want := range cases {
		if got := IsAcceptName(name); got != want {
			t.Errorf("IsAcceptName(%q)=%v, wil %v", name, got, want)
		}
	}
}

func TestPickAcceptContainersKeepsOrderAndNeverNil(t *testing.T) {
	all := []PVECT{{VMID: 1, Name: "web"}, {VMID: 2, Name: "dt-accept-a"}, {VMID: 3, Name: "dt-acceptx"}, {VMID: 4, Name: "dt-accept-b"}}
	got := PickAcceptContainers(all)
	if !reflect.DeepEqual(got, []PVECT{{VMID: 2, Name: "dt-accept-a"}, {VMID: 4, Name: "dt-accept-b"}}) {
		t.Fatalf("got %+v", got)
	}
	if none := PickAcceptContainers([]PVECT{{VMID: 9, Name: "x"}}); none == nil || len(none) != 0 {
		t.Fatalf("verwacht lege niet-nil slice, kreeg %#v", none)
	}
}

func TestOperationVerdict(t *testing.T) {
	steps := []OpStepState{{Name: "Containers aanmaken", Status: "DONE"}, {Name: "Systeeminstellingen", Status: "failed", LastLog: "pct stuk"}}
	cases := []struct {
		name     string
		op       OpState
		done     bool
		errParts []string
	}{
		{"klaar", OpState{Status: "done"}, true, nil},
		{"bezig", OpState{Status: "RUNNING"}, false, nil},
		{"wacht", OpState{Status: "PENDING"}, false, nil},
		{"reden van operatie", OpState{Status: "FAILED", Reason: "geen ruimte", Steps: steps}, true, []string{"FAILED", "Systeeminstellingen", "geen ruimte"}},
		{"reden uit stap", OpState{Status: "failed", Steps: steps}, true, []string{"Systeeminstellingen", "pct stuk"}},
		{"niets bekend", OpState{Status: "FAILED"}, true, []string{"onbekend", "onbekende reden"}},
	}
	for _, c := range cases {
		done, err := OperationVerdict(c.op)
		if done != c.done {
			t.Errorf("%s: done=%v", c.name, done)
		}
		if c.errParts == nil && err != nil {
			t.Errorf("%s: onverwachte fout %v", c.name, err)
		}
		for _, p := range c.errParts {
			if err == nil || !strings.Contains(err.Error(), p) {
				t.Errorf("%s: fout %v mist %q", c.name, err, p)
			}
		}
	}
}

func TestRedactWriterMasksEverySecret(t *testing.T) {
	var sb strings.Builder
	sec := &Secrets{}
	sec.Add("pw-een", "", "tok-twee")
	w := &redactWriter{W: &sb, S: sec}
	n, err := w.Write([]byte("FOUT x: pw-een en tok-twee en pw-een\n"))
	if err != nil || n != len("FOUT x: pw-een en tok-twee en pw-een\n") {
		t.Fatalf("n=%d err=%v", n, err)
	}
	if strings.Contains(sb.String(), "pw-een") || strings.Contains(sb.String(), "tok-twee") || !strings.Contains(sb.String(), "***") {
		t.Fatalf("uitvoer: %q", sb.String())
	}
}
