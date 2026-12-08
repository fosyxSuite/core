package installs

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"fosyx-platform/features/hosts"
	"fosyx-platform/features/modules"
)

func (f *fx) run() Installation {
	f.t.Helper()
	id := f.startOK()
	did, err := RunOnce(context.Background(), f.env, f.rt)
	if err != nil || !did {
		f.t.Fatalf("RunOnce: %v %v", did, err)
	}
	return f.installation(id)
}

func hasLog(inst Installation, level, part string) bool {
	for _, l := range ParseLog(inst.LogJSON) {
		if l.Niveau == level && strings.Contains(l.Tekst, part) {
			return true
		}
	}
	return false
}

func (f *fx) moduleRows() int {
	n, _ := f.mods.CountInstalledModule(context.Background())
	return n
}

func TestSuccessfulInstallGoesThroughStatusesAndEndsKlaar(t *testing.T) {
	f := newFx(t)
	id := f.startOK()
	seen := map[string]Installation{}
	f.prov.OnCall = func(call string) { seen[call] = f.installation(id) }
	if did, err := RunOnce(context.Background(), f.env, f.rt); err != nil || !did {
		t.Fatalf("%v %v", did, err)
	}
	for call, step := range map[string]string{"create": StepCreate, "install": StepInstall, "start": StepStart, "address": StepHealth} {
		got := seen[call]
		if got.Status != StatusBezig || got.Step != step || got.Progress != StepProgress(step) {
			t.Errorf("tijdens %s: %+v", call, got)
		}
	}
	inst := f.installation(id)
	if inst.Status != StatusKlaar || inst.Progress != 100 || inst.Step != StepHealth || inst.VMID != 101 || !inst.RowCreated {
		t.Fatalf("%+v", inst)
	}
	if got := strings.Join(f.prov.Calls(), ","); got != "create,install,start,address" {
		t.Fatalf("aanroepen: %s", got)
	}
	if len(f.urls) != 1 || f.urls[0] != "http://10.0.0.5:8080/health" || len(f.sleeps) != 0 {
		t.Fatalf("urls %v sleeps %v", f.urls, f.sleeps)
	}
	row, err := f.mods.GetInstalledModuleByName(context.Background(), "FosyxDBM")
	if err != nil || row.Version != "1.2.0" || !row.InstalledAt.Equal(t0) {
		t.Fatalf("%+v %v", row, err)
	}
	if f.prov.Spec.Hostname != "fosyx-fosyxdbm" || len(ParseLog(inst.LogJSON)) < 5 {
		t.Fatalf("spec %+v log %d", f.prov.Spec, len(ParseLog(inst.LogJSON)))
	}
	if len(f.prov.DeletedVMIDs()) != 0 {
		t.Fatal("bij succes wordt niets verwijderd")
	}
}

func TestHealthCheckRetriesUntilModuleAnswers(t *testing.T) {
	f := newFx(t)
	f.failProbes = 3
	inst := f.run()
	if inst.Status != StatusKlaar || len(f.urls) != 4 {
		t.Fatalf("%s urls %d", inst.Status, len(f.urls))
	}
	if len(f.sleeps) != 3 || f.sleeps[0] != 3*time.Second {
		t.Fatalf("tussenpoos 3 s verwacht: %v", f.sleeps)
	}
	if !hasLog(inst, LevelInfo, "Poging 1 van 10 mislukt") {
		t.Fatalf("log: %s", inst.LogJSON)
	}
}

func TestHealthNeverAnswersRollsBackAndFails(t *testing.T) {
	f := newFx(t)
	f.failProbes = -1
	inst := f.run()
	if inst.Status != StatusMislukt || inst.Step != StepHealth {
		t.Fatalf("%+v", inst)
	}
	if len(f.urls) != 10 || len(f.sleeps) != 9 {
		t.Fatalf("pogingen %d, wachttijden %d", len(f.urls), len(f.sleeps))
	}
	if got := f.prov.DeletedVMIDs(); len(got) != 1 || got[0] != 101 || inst.VMID != 0 {
		t.Fatalf("container hoort verwijderd: %v vmid %d", got, inst.VMID)
	}
	if f.moduleRows() != 0 {
		t.Fatal("de modulestatus moet ongewijzigd zijn (niet geïnstalleerd)")
	}
	if !hasLog(inst, LevelError, "stap 'health-check' mislukt") || !hasLog(inst, LevelInfo, "Container 101 verwijderd") {
		t.Fatalf("log: %s", inst.LogJSON)
	}
}

func TestEveryFailingStepRollsBackAndNamesTheStep(t *testing.T) {
	boom := errors.New("kapot")
	cases := []struct {
		name      string
		set       func(p *FakeProvisioner)
		step      string
		wantCalls string
		deleted   int
	}{
		{"aanmaken zonder vmid", func(p *FakeProvisioner) { p.CreateE = boom }, StepCreate, "create", 0},
		{"aanmaken met toegewezen vmid", func(p *FakeProvisioner) { p.CreateE = boom; p.ErrAfterID = true }, StepCreate, "create,delete", 1},
		{"installeren", func(p *FakeProvisioner) { p.InstallE = boom }, StepInstall, "create,install,delete", 1},
		{"starten", func(p *FakeProvisioner) { p.StartE = boom }, StepStart, "create,install,start,delete", 1},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			f := newFx(t)
			c.set(f.prov)
			inst := f.run()
			if inst.Status != StatusMislukt || inst.Step != c.step {
				t.Fatalf("%+v", inst)
			}
			if got := strings.Join(f.prov.Calls(), ","); got != c.wantCalls {
				t.Fatalf("aanroepen %s, wilde %s", got, c.wantCalls)
			}
			if len(f.prov.DeletedVMIDs()) != c.deleted || f.moduleRows() != 0 {
				t.Fatalf("verwijderd %v rijen %d", f.prov.DeletedVMIDs(), f.moduleRows())
			}
			if !hasLog(inst, LevelError, "stap '"+c.step+"' mislukt") || !hasLog(inst, LevelError, "kapot") {
				t.Fatalf("log: %s", inst.LogJSON)
			}
		})
	}
}

func TestUnreachableHostFailsWithLogAndLeavesNoContainer(t *testing.T) {
	f := newFx(t)
	f.prov.CreateE = fmt.Errorf("%w", hosts.ErrHostUnreachable)
	inst := f.run()
	if inst.Status != StatusMislukt || inst.Step != StepCreate || inst.VMID != 0 {
		t.Fatalf("%+v", inst)
	}
	if !hasLog(inst, LevelError, "niet bereikbaar") {
		t.Fatalf("log: %s", inst.LogJSON)
	}
	if len(f.prov.DeletedVMIDs()) != 0 || f.moduleRows() != 0 {
		t.Fatal("er is niets aangemaakt, dus niets op te ruimen")
	}
}

func TestHostRemovedBeforeRunFailsWithoutTouchingProxmox(t *testing.T) {
	f := newFx(t)
	id := f.startOK()
	if err := f.hs.DeleteHost(context.Background(), f.hostID); err != nil {
		t.Fatal(err)
	}
	if _, err := RunOnce(context.Background(), f.env, f.rt); err != nil {
		t.Fatal(err)
	}
	inst := f.installation(id)
	if inst.Status != StatusMislukt || inst.Step != StepCreate || len(f.prov.Calls()) != 0 {
		t.Fatalf("%+v calls %v", inst, f.prov.Calls())
	}
}

func TestExistingModuleRowIsKeptOnFailureAndNotDuplicatedOnSuccess(t *testing.T) {
	f := newFx(t)
	_ = f.mods.CreateInstalledModule(context.Background(), &modules.InstalledModule{Name: "FosyxDBM", Version: "1.0.0", InstalledAt: t0})
	f.prov.StartE = errors.New("kapot")
	inst := f.run()
	row, err := f.mods.GetInstalledModuleByName(context.Background(), "FosyxDBM")
	if inst.Status != StatusMislukt || err != nil || row.Version != "1.0.0" || inst.RowCreated {
		t.Fatalf("rij hoort ongemoeid te blijven: %+v %+v %v", inst, row, err)
	}

	f2 := newFx(t)
	_ = f2.mods.CreateInstalledModule(context.Background(), &modules.InstalledModule{Name: "FosyxDBM", Version: "1.0.0", InstalledAt: t0})
	inst = f2.run()
	if inst.Status != StatusKlaar || f2.moduleRows() != 1 || inst.RowCreated {
		t.Fatalf("%+v rijen %d", inst, f2.moduleRows())
	}
}

func TestRollbackRemovesContainerAndCreatedModuleRow(t *testing.T) {
	f := newFx(t)
	ctx := context.Background()
	inst := Installation{Module: "FosyxDBM", Version: "1.2.0", HostID: f.hostID, Status: StatusBezig, Step: StepHealth, VMID: 101, RowCreated: true}
	if err := f.env.Store.CreateInstallation(ctx, &inst); err != nil {
		t.Fatal(err)
	}
	_ = f.mods.CreateInstalledModule(ctx, &modules.InstalledModule{Name: "FosyxDBM", Version: "1.2.0", InstalledAt: t0})
	rollback(ctx, f.env, f.rt, &inst, hosts.Conn{}, true)
	if inst.VMID != 0 || inst.RowCreated || f.moduleRows() != 0 {
		t.Fatalf("%+v rijen %d", inst, f.moduleRows())
	}
	if got := f.prov.DeletedVMIDs(); len(got) != 1 || got[0] != 101 {
		t.Fatalf("%v", got)
	}
	if !hasLog(inst, LevelInfo, "Modulestatus hersteld") {
		t.Fatalf("log: %s", inst.LogJSON)
	}
}

func TestRollbackWithoutConnectionDoesNotTouchContainers(t *testing.T) {
	f := newFx(t)
	inst := Installation{Module: "FosyxDBM", VMID: 101}
	_ = f.env.Store.CreateInstallation(context.Background(), &inst)
	rollback(context.Background(), f.env, f.rt, &inst, hosts.Conn{}, false)
	if len(f.prov.Calls()) != 0 {
		t.Fatalf("%v", f.prov.Calls())
	}
}

func TestFailedContainerDeleteIsLoggedAndInstallStillFails(t *testing.T) {
	f := newFx(t)
	f.failProbes = -1
	f.prov.DeleteE = errors.New("boom")
	inst := f.run()
	if inst.Status != StatusMislukt || inst.VMID != 101 {
		t.Fatalf("%+v", inst)
	}
	if !hasLog(inst, LevelError, "verwijderen mislukt") || !hasLog(inst, LevelError, "boom") || !hasLog(inst, LevelError, "container 101 staat nog") {
		t.Fatalf("log: %s", inst.LogJSON)
	}
}

func TestProcessSkipsInstallationsThatAreNotWaiting(t *testing.T) {
	f := newFx(t)
	id := f.startOK()
	inst := f.installation(id)
	inst.Status = StatusKlaar
	_ = f.env.Store.UpdateInstallation(context.Background(), &inst)
	if err := Process(context.Background(), f.env, f.rt, id); err != nil {
		t.Fatal(err)
	}
	if len(f.prov.Calls()) != 0 || f.installation(id).Status != StatusKlaar {
		t.Fatal("een verwerkte installatie wordt niet opnieuw uitgevoerd")
	}
}

func TestProcessUnknownIdIsAnError(t *testing.T) {
	f := newFx(t)
	if err := Process(context.Background(), f.env, f.rt, 999); err == nil {
		t.Fatal("onbekend id hoort een fout te geven")
	}
}

func TestRunOnceOnEmptyQueueDoesNothing(t *testing.T) {
	f := newFx(t)
	did, err := RunOnce(context.Background(), f.env, f.rt)
	if did || err != nil {
		t.Fatalf("%v %v", did, err)
	}
	f.rt.Queue = brokenQueue{}
	if did, err := RunOnce(context.Background(), f.env, f.rt); did || err == nil {
		t.Fatalf("fout van de wachtrij hoort teruggegeven te worden: %v %v", did, err)
	}
}

func TestRunWorkerProcessesQueueUntilContextEnds(t *testing.T) {
	f := newFx(t)
	f.rt.Sleep = func(ctx context.Context, d time.Duration) error { return SleepCtx(ctx, time.Millisecond) }
	id := f.startOK()
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { Run(ctx, f.env, f.rt); close(done) }()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if f.installation(id).Status == StatusKlaar {
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	cancel()
	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("Run stopt niet na annuleren")
	}
	if f.installation(id).Status != StatusKlaar {
		t.Fatalf("%+v", f.installation(id))
	}
}

func TestReinstallAfterFailureCompletesWithNewInstallation(t *testing.T) {
	f := newFx(t)
	f.prov.StartE = errors.New("kapot")
	failed := f.run()
	if failed.Status != StatusMislukt {
		t.Fatalf("%+v", failed)
	}
	f.prov.StartE = nil
	res, err := f.start("FosyxDBM", f.body())
	if err != nil || res.ID == failed.ID || res.Bestaand {
		t.Fatalf("%+v %v", res, err)
	}
	if did, err := RunOnce(context.Background(), f.env, f.rt); err != nil || !did {
		t.Fatalf("%v %v", did, err)
	}
	if got := f.installation(res.ID); got.Status != StatusKlaar || f.installation(failed.ID).Status != StatusMislukt {
		t.Fatalf("%+v", got)
	}
}
