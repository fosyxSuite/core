package installs

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	"fosyx-platform/features/hosts"
)

func TestValidateInstallInput(t *testing.T) {
	cases := []struct {
		name string
		in   InstallInput
		want map[string]string
	}{
		{"alles ingevuld", InstallInput{Host: "pve1", Versie: "1.2.0"}, map[string]string{}},
		{"host ontbreekt", InstallInput{Versie: "1.2.0"}, map[string]string{"host": "is verplicht"}},
		{"versie ontbreekt", InstallInput{Host: "1"}, map[string]string{"versie": "is verplicht"}},
		{"alleen spaties", InstallInput{Host: "  ", Versie: " "}, map[string]string{"host": "is verplicht", "versie": "is verplicht"}},
		{"leeg", InstallInput{}, map[string]string{"host": "is verplicht", "versie": "is verplicht"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := ValidateInstallInput(c.in)
			if len(got) == 0 && len(c.want) == 0 {
				return
			}
			if !reflect.DeepEqual(got, c.want) {
				t.Fatalf("got %v, want %v", got, c.want)
			}
		})
	}
}

func TestResolveHost(t *testing.T) {
	hs := []hosts.Host{{ID: 2, Name: "pve1"}, {ID: 7, Name: "Backup"}}
	cases := []struct {
		ref    string
		wantID int64
		ok     bool
	}{
		{"2", 2, true}, {" 7 ", 7, true}, {"pve1", 2, true}, {"PVE1", 2, true}, {"backup", 7, true},
		{"9", 0, false}, {"", 0, false}, {"  ", 0, false}, {"onbekend", 0, false}, {"0", 0, false},
	}
	for _, c := range cases {
		h, ok := ResolveHost(hs, c.ref)
		if ok != c.ok || h.ID != c.wantID {
			t.Errorf("ref %q: kreeg id %d ok %v, wilde id %d ok %v", c.ref, h.ID, ok, c.wantID, c.ok)
		}
	}
	if _, ok := ResolveHost(nil, "1"); ok {
		t.Error("zonder hosts niets gevonden verwacht")
	}
}

func TestFindActive(t *testing.T) {
	list := []Installation{
		{ID: 1, HostID: 5, Status: StatusMislukt},
		{ID: 2, HostID: 6, Status: StatusBezig},
		{ID: 3, HostID: 5, Status: StatusKlaar},
		{ID: 4, HostID: 5, Status: StatusMislukt},
	}
	if got, ok := FindActive(list, 5); !ok || got.ID != 3 {
		t.Fatalf("klaar op host 5 hoort gevonden te worden: %+v %v", got, ok)
	}
	for _, st := range []string{StatusWacht, StatusBezig, StatusKlaar} {
		if _, ok := FindActive([]Installation{{ID: 1, HostID: 5, Status: st}}, 5); !ok {
			t.Errorf("status %s telt als actief", st)
		}
	}
	if _, ok := FindActive([]Installation{{ID: 1, HostID: 5, Status: StatusMislukt}}, 5); ok {
		t.Error("mislukt telt niet als actief")
	}
	if _, ok := FindActive(list, 9); ok {
		t.Error("andere host telt niet")
	}
	two := []Installation{{ID: 1, HostID: 5, Status: StatusWacht}, {ID: 8, HostID: 5, Status: StatusBezig}}
	if got, _ := FindActive(two, 5); got.ID != 8 {
		t.Errorf("hoogste id verwacht, kreeg %d", got.ID)
	}
}

func TestLatestInstallation(t *testing.T) {
	list := []Installation{{ID: 4}, {ID: 9}, {ID: 6}}
	if got, ok := LatestInstallation(list, 0); !ok || got.ID != 9 {
		t.Errorf("nieuwste: %+v %v", got, ok)
	}
	if got, ok := LatestInstallation(list, 6); !ok || got.ID != 6 {
		t.Errorf("id 6: %+v %v", got, ok)
	}
	if _, ok := LatestInstallation(list, 5); ok {
		t.Error("id 5 bestaat niet")
	}
	if _, ok := LatestInstallation(nil, 0); ok {
		t.Error("lege lijst")
	}
}

func TestWaitHealthyStopsAtFirstSuccess(t *testing.T) {
	calls := 0
	var sleeps []time.Duration
	var failed []int
	check := func(context.Context) error {
		calls++
		if calls < 3 {
			return errors.New("nog niet")
		}
		return nil
	}
	sleep := func(_ context.Context, d time.Duration) error { sleeps = append(sleeps, d); return nil }
	err := WaitHealthy(context.Background(), 10, 3*time.Second, check, sleep, func(n int, _ error) { failed = append(failed, n) })
	if err != nil || calls != 3 {
		t.Fatalf("err %v calls %d", err, calls)
	}
	if !reflect.DeepEqual(sleeps, []time.Duration{3 * time.Second, 3 * time.Second}) || !reflect.DeepEqual(failed, []int{1, 2}) {
		t.Fatalf("sleeps %v failed %v", sleeps, failed)
	}
}

func TestWaitHealthyFirstTryDoesNotSleep(t *testing.T) {
	slept := false
	err := WaitHealthy(context.Background(), 10, time.Second, func(context.Context) error { return nil },
		func(context.Context, time.Duration) error { slept = true; return nil }, nil)
	if err != nil || slept {
		t.Fatalf("err %v slept %v", err, slept)
	}
}

func TestWaitHealthyGivesUpAfterAllAttempts(t *testing.T) {
	calls, sleeps := 0, 0
	err := WaitHealthy(context.Background(), 10, 3*time.Second,
		func(context.Context) error { calls++; return errors.New("status 503") },
		func(context.Context, time.Duration) error { sleeps++; return nil }, nil)
	if err == nil || calls != 10 || sleeps != 9 {
		t.Fatalf("err %v calls %d sleeps %d", err, calls, sleeps)
	}
	if !strings.Contains(err.Error(), "10 pogingen") || !strings.Contains(err.Error(), "status 503") {
		t.Fatalf("melding noemt aantal en laatste fout niet: %v", err)
	}
}

func TestWaitHealthyAttemptsBelowOneIsOne(t *testing.T) {
	calls := 0
	err := WaitHealthy(context.Background(), 0, time.Second,
		func(context.Context) error { calls++; return errors.New("x") },
		func(context.Context, time.Duration) error { return nil }, nil)
	if err == nil || calls != 1 {
		t.Fatalf("err %v calls %d", err, calls)
	}
}

func TestWaitHealthyStopsWhenContextEnds(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	calls := 0
	err := WaitHealthy(ctx, 10, time.Second, func(context.Context) error { calls++; return nil },
		func(context.Context, time.Duration) error { return nil }, nil)
	if !errors.Is(err, context.Canceled) || calls != 0 {
		t.Fatalf("err %v calls %d", err, calls)
	}
	sleepErr := errors.New("onderbroken")
	err = WaitHealthy(context.Background(), 10, time.Second, func(context.Context) error { return errors.New("x") },
		func(context.Context, time.Duration) error { return sleepErr }, nil)
	if !errors.Is(err, sleepErr) {
		t.Fatalf("fout van sleep verwacht: %v", err)
	}
}

func TestBuildSpec(t *testing.T) {
	d := SpecDefaults{TemplateStorage: "tpl", RootfsStorage: "ssd", Bridge: "vmbr1"}
	s := BuildSpec("FosyxDBM", "1.2.0", d)
	want := ProvisionSpec{
		Hostname: "fosyx-fosyxdbm", Template: "tpl:vztmpl/fosyx-fosyxdbm-1.2.0.tar.zst", Storage: "ssd", Bridge: "vmbr1",
		Cores: DefaultCores, MemoryMB: DefaultMemoryMB, DiskGB: DefaultDiskGB,
		Description: "Fosyx module FosyxDBM 1.2.0 (beheerd door Fosyx Core)",
	}
	if s != want {
		t.Fatalf("got %+v\nwant %+v", s, want)
	}
}

func TestBuildSpecDefaultsAndSlug(t *testing.T) {
	s := BuildSpec("Fosyx ERP!!", "2.0.0-rc.1", SpecDefaults{})
	if s.Hostname != "fosyx-fosyx-erp" || s.Storage != "local-lvm" || s.Bridge != "vmbr0" {
		t.Fatalf("%+v", s)
	}
	if s.Template != "local:vztmpl/fosyx-fosyx-erp-2.0.0-rc.1.tar.zst" {
		t.Fatalf("template %q", s.Template)
	}
	if got := BuildSpec("!!!", "1.0.0", SpecDefaults{}).Hostname; got != "fosyx-module" {
		t.Errorf("lege slug: %q", got)
	}
	long := BuildSpec(strings.Repeat("a", 100), "1.0.0", SpecDefaults{}).Hostname
	if len(long) != 63 || strings.HasSuffix(long, "-") {
		t.Errorf("hostnaam te lang of eindigt op '-': %d %q", len(long), long)
	}
}

func TestStepProgressGrowsPerStep(t *testing.T) {
	prev := 0
	for _, s := range []string{StepCreate, StepInstall, StepStart, StepHealth} {
		p := StepProgress(s)
		if p <= prev || p >= 100 {
			t.Errorf("stap %s: %d na %d", s, p, prev)
		}
		prev = p
	}
	if StepProgress("onbekend") != 0 {
		t.Error("onbekende stap is 0")
	}
}

func TestHealthURL(t *testing.T) {
	if got := HealthURL("http://10.0.0.5:8080/"); got != "http://10.0.0.5:8080/health" {
		t.Errorf("%q", got)
	}
	if got := HealthURL("http://10.0.0.5:8080"); got != "http://10.0.0.5:8080/health" {
		t.Errorf("%q", got)
	}
}

func TestLogAppendAndParse(t *testing.T) {
	if got := ParseLog(""); got == nil || len(got) != 0 {
		t.Errorf("leeg log: %#v", got)
	}
	if got := ParseLog("geen json"); got == nil || len(got) != 0 {
		t.Errorf("onleesbaar log: %#v", got)
	}
	l1 := LogLine{Tijd: time.Date(2026, 12, 8, 10, 0, 0, 0, time.UTC), Stap: StepCreate, Niveau: LevelInfo, Tekst: "een"}
	l2 := LogLine{Tijd: l1.Tijd.Add(time.Second), Stap: StepStart, Niveau: LevelError, Tekst: "twee"}
	got := ParseLog(AppendLog(AppendLog("", l1), l2))
	if len(got) != 2 || got[0].Tekst != "een" || got[1].Niveau != LevelError || !got[1].Tijd.Equal(l2.Tijd) {
		t.Fatalf("%+v", got)
	}
}

func TestToViewClampsProgressAndKeepsLogNonNil(t *testing.T) {
	v := ToView(Installation{ID: 3, Module: "FosyxDBM", Version: "1.2.0", HostID: 2, Status: StatusBezig, Step: StepStart, Progress: 150})
	if v.Voortgang != 100 || v.Log == nil || v.Stap != StepStart || v.Host != 2 || v.Versie != "1.2.0" {
		t.Fatalf("%+v", v)
	}
	if ToView(Installation{Progress: -4}).Voortgang != 0 {
		t.Error("negatieve voortgang wordt 0")
	}
	b, _ := json.Marshal(v)
	for _, k := range []string{`"status"`, `"voortgang"`, `"stap"`, `"log"`} {
		if !strings.Contains(string(b), k) {
			t.Errorf("veld %s ontbreekt: %s", k, b)
		}
	}
}

func TestHostRefAcceptsNumberOrText(t *testing.T) {
	cases := []struct{ in, want string }{
		{`{"host":3,"versie":"1"}`, "3"}, {`{"host":"pve1"}`, "pve1"}, {`{"host":" pve1 "}`, "pve1"}, {`{"host":null}`, ""}, {`{}`, ""},
	}
	for _, c := range cases {
		var in InstallInput
		if err := json.Unmarshal([]byte(c.in), &in); err != nil || string(in.Host) != c.want {
			t.Errorf("%s: %q %v", c.in, in.Host, err)
		}
	}
	for _, bad := range []string{`{"host":true}`, `{"host":[1]}`, `{"host":{"a":1}}`} {
		var in InstallInput
		if err := json.Unmarshal([]byte(bad), &in); err == nil {
			t.Errorf("%s hoort een fout te geven", bad)
		}
	}
}
