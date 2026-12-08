package installs

import (
	"context"
	"errors"
	"strings"
	"testing"

	"fosyx-platform/features/hosts"
)

type fakeModDB struct {
	calls     []string
	ensureErr error
}

func (m *fakeModDB) EnsureDatabase(_ context.Context, module string) (string, error) {
	m.calls = append(m.calls, "ensure:"+module)
	if m.ensureErr != nil {
		return "", m.ensureErr
	}
	return "postgres://fosyx_x:geheim123@10.0.0.9:5433/fosyx_x", nil
}

func (m *fakeModDB) ConfirmDatabase(_ context.Context, module string) error {
	m.calls = append(m.calls, "confirm:"+module)
	return nil
}

func (m *fakeModDB) ReleaseDatabase(_ context.Context, module string) error {
	m.calls = append(m.calls, "release:"+module)
	return nil
}

func (m *fakeModDB) has(call string) bool {
	for _, c := range m.calls {
		if c == call {
			return true
		}
	}
	return false
}

func (f *fx) withModDB() (*fakeModDB, *[]string) {
	m := &fakeModDB{}
	var pushed []string
	f.rt.ModDB = m
	f.rt.PushEnv = func(_ context.Context, _ hosts.Conn, vmid int64, content string) error {
		pushed = append(pushed, content)
		return nil
	}
	return m, &pushed
}

func logText(inst Installation) string {
	var b strings.Builder
	for _, l := range ParseLog(inst.LogJSON) {
		b.WriteString(l.Tekst + "\n")
	}
	return b.String()
}

func TestInstallCreatesDatabaseBeforeContainerPushesDSNAndConfirms(t *testing.T) {
	f := newFx(t)
	m, pushed := f.withModDB()
	var order []string
	f.prov.OnCall = func(call string) {
		if call == "create" && !m.has("ensure:FosyxDBM") {
			t.Error("de database moet vóór de container bestaan")
		}
		if call == "start" {
			order = append(order, "start")
		}
		if call == "start" && len(*pushed) != 1 {
			t.Errorf("DB_DSN moet vóór start zijn gezet: %v", *pushed)
		}
	}
	inst := f.run()
	if inst.Status != StatusKlaar {
		t.Fatalf("%+v", inst)
	}
	if len(*pushed) != 1 || (*pushed)[0] != "DB_DSN=postgres://fosyx_x:geheim123@10.0.0.9:5433/fosyx_x\n" {
		t.Fatalf("env: %q", *pushed)
	}
	if !m.has("confirm:FosyxDBM") || m.has("release:FosyxDBM") {
		t.Fatalf("aanroepen: %v", m.calls)
	}
	if strings.Contains(logText(inst), "geheim123") {
		t.Fatal("het wachtwoord staat in het installatielog")
	}
}

func TestInstallStopsWhenDatabaseCannotBeCreated(t *testing.T) {
	f := newFx(t)
	m, pushed := f.withModDB()
	m.ensureErr = errors.New("database_beheer_mislukt")
	inst := f.run()
	if inst.Status != StatusMislukt || !hasLog(inst, LevelError, "database_beheer_mislukt") {
		t.Fatalf("%+v", inst)
	}
	if len(f.prov.Calls()) != 0 || len(*pushed) != 0 {
		t.Fatalf("er mag geen container zijn gemaakt: %v", f.prov.Calls())
	}
	if !m.has("release:FosyxDBM") || m.has("confirm:FosyxDBM") {
		t.Fatalf("aanroepen: %v", m.calls)
	}
	if f.moduleRows() != 0 {
		t.Fatal("de module mag niet als geïnstalleerd staan")
	}
}

func TestFailedHealthCheckReleasesDatabaseWithoutConfirming(t *testing.T) {
	f := newFx(t)
	m, _ := f.withModDB()
	f.prov.AddressE = errors.New("geen ip")
	inst := f.run()
	if inst.Status != StatusMislukt {
		t.Fatalf("%+v", inst)
	}
	if !m.has("release:FosyxDBM") || m.has("confirm:FosyxDBM") {
		t.Fatalf("aanroepen: %v", m.calls)
	}
	if strings.Contains(logText(inst), "geheim123") {
		t.Fatal("het wachtwoord staat in het installatielog")
	}
}

func TestStartFailureWhenEnvCannotBePushedReleasesDatabase(t *testing.T) {
	f := newFx(t)
	m, _ := f.withModDB()
	f.rt.PushEnv = nil
	inst := f.run()
	if inst.Status != StatusMislukt || !m.has("release:FosyxDBM") {
		t.Fatalf("%+v %v", inst, m.calls)
	}
	if got := strings.Join(f.prov.Calls(), ","); strings.Contains(got, "start") {
		t.Fatalf("container mag niet starten zonder env-bestand: %s", got)
	}
}
