package installs

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"fosyx-platform/features/hosts"
	"fosyx-platform/features/modules"
	"fosyx-platform/platform"
)

var t0 = time.Date(2026, 12, 8, 10, 0, 0, 0, time.UTC)
var admin = platform.Principal{ID: 1, Username: "admin", Role: "admin"}

// fx is de testopstelling: een geheugenopslag, een geregistreerde host "pve1", een nep-Proxmox en een geheugen-wachtrij.
type fx struct {
	t          *testing.T
	ctx        context.Context
	env        Env
	rt         Runtime
	prov       *FakeProvisioner
	mods       *modules.MemStore
	hs         *hosts.MemStore
	kv         *platform.MemoryKV
	hostID     int64
	failProbes int // de eerste N health-aanroepen falen; -1 = alle
	urls       []string
	sleeps     []time.Duration
}

func newFx(t *testing.T) *fx {
	t.Helper()
	t.Cleanup(modules.SetCatalog([]modules.CatalogEntry{
		{Naam: "FosyxDBM", Versie: "1.2.0", Edities: []string{"CE"}, Afhankelijkheden: []string{}, MVPKlaar: true},
		{Naam: "FosyxLog", Versie: "0.9.0", Edities: []string{"CE"}, Afhankelijkheden: []string{"FosyxDBM"}, MVPKlaar: true},
	}))
	ctx := context.Background()
	env := NewTestEnv(t0)
	kv := platform.NewMemoryKV(env.Now)
	key := bytes.Repeat([]byte{7}, 32)
	enc, err := hosts.EncryptSecret(key, "geheim", bytes.Repeat([]byte{1}, 12))
	if err != nil {
		t.Fatal(err)
	}
	hs := hosts.NewMemStore()
	h := hosts.Host{Name: "pve1", Address: "https://pve1:8006", TokenID: "root@pam!core", TokenSecretEnc: enc,
		Status: hosts.StatusOnline, LastSeenAt: t0, CreatedAt: t0}
	if err := hs.CreateHost(ctx, &h); err != nil {
		t.Fatal(err)
	}
	f := &fx{t: t, env: env, hs: hs, kv: kv, hostID: h.ID, mods: modules.NewMemStore(),
		prov: &FakeProvisioner{VMID: 101, Addr: "http://10.0.0.5:8080"}}
	f.rt = Runtime{
		Hosts: hs, HostsRT: hosts.Runtime{Key: key}, Modules: f.mods, Prov: f.prov, Queue: KVQueue{KV: kv},
		Probe: func(_ context.Context, target string) error {
			f.urls = append(f.urls, target)
			if f.failProbes < 0 || len(f.urls) <= f.failProbes {
				return errors.New("status 503")
			}
			return nil
		},
		Sleep: func(_ context.Context, d time.Duration) error { f.sleeps = append(f.sleeps, d); return nil },
	}
	f.ctx = WithRuntime(ctx, f.rt)
	return f
}

func (f *fx) body() InstallInput { return InstallInput{Host: "pve1", Versie: "1.2.0"} }

func (f *fx) start(naam string, in InstallInput) (InstallStarted, error) {
	return StartInstall(f.ctx, f.env, admin, StartInstallRequest{Naam: naam, Body: in})
}

func (f *fx) startOK() int64 {
	f.t.Helper()
	res, err := f.start("FosyxDBM", f.body())
	if err != nil {
		f.t.Fatal(err)
	}
	return res.ID
}

func (f *fx) installation(id int64) Installation {
	f.t.Helper()
	inst, err := f.env.Store.GetInstallation(context.Background(), id)
	if err != nil {
		f.t.Fatal(err)
	}
	return inst
}

func (f *fx) nothingCreated() {
	f.t.Helper()
	list, err := f.env.Store.ListInstallationsByModule(context.Background(), "FosyxDBM")
	if err != nil || len(list) != 0 {
		f.t.Fatalf("er mag niets zijn aangemaakt: %+v %v", list, err)
	}
	if n, _ := f.kv.LLen(context.Background(), QueueKey); n != 0 {
		f.t.Fatalf("wachtrij hoort leeg te zijn: %d", n)
	}
}

func TestStartInstallQueuesAndReturnsId(t *testing.T) {
	f := newFx(t)
	res, err := f.start("fosyxdbm", f.body())
	if err != nil || res.ID <= 0 || res.Status != StatusWacht || res.Bestaand {
		t.Fatalf("%+v %v", res, err)
	}
	inst := f.installation(res.ID)
	if inst.Module != "FosyxDBM" || inst.Version != "1.2.0" || inst.HostID != f.hostID || inst.Status != StatusWacht || inst.Progress != 0 {
		t.Fatalf("%+v", inst)
	}
	if n, _ := f.kv.LLen(context.Background(), QueueKey); n != 1 {
		t.Fatalf("wachtrij: %d", n)
	}
	if id, ok, _ := f.rt.Queue.Pop(context.Background()); !ok || id != res.ID {
		t.Fatalf("wachtrij bevat id %d ok %v", id, ok)
	}
	if len(f.prov.Calls()) != 0 {
		t.Fatalf("de actie zelf mag niets op Proxmox doen: %v", f.prov.Calls())
	}
}

func TestStartInstallAcceptsHostIdAndName(t *testing.T) {
	f := newFx(t)
	if _, err := f.start("FosyxDBM", InstallInput{Host: "PVE1", Versie: "1.2.0"}); err != nil {
		t.Fatalf("hostnaam: %v", err)
	}
	f2 := newFx(t)
	if _, err := f2.start("FosyxDBM", InstallInput{Host: HostRef("1"), Versie: " 1.2.0 "}); err != nil {
		t.Fatalf("host-id: %v", err)
	}
}

func TestStartInstallMissingFieldsIs400AndCreatesNothing(t *testing.T) {
	f := newFx(t)
	_, err := f.start("FosyxDBM", InstallInput{})
	var fe FieldError
	if !errors.Is(err, ErrValidation) || !errors.As(err, &fe) || fe.Fields["host"] == "" || fe.Fields["versie"] == "" {
		t.Fatalf("%v", err)
	}
	f.nothingCreated()
}

func TestStartInstallUnknownThingsIs404AndCreatesNothing(t *testing.T) {
	cases := []struct {
		name string
		naam string
		in   InstallInput
		want error
	}{
		{"onbekende module", "Nope", InstallInput{Host: "pve1", Versie: "1.2.0"}, ErrModuleUnknown},
		{"onbekende versie", "FosyxDBM", InstallInput{Host: "pve1", Versie: "9.9.9"}, ErrVersionUnknown},
		{"onbekende host", "FosyxDBM", InstallInput{Host: "bestaat-niet", Versie: "1.2.0"}, ErrHostUnknown},
		{"onbekend host-id", "FosyxDBM", InstallInput{Host: "99", Versie: "1.2.0"}, ErrHostUnknown},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			f := newFx(t)
			if _, err := f.start(c.naam, c.in); !errors.Is(err, c.want) {
				t.Fatalf("kreeg %v, wilde %v", err, c.want)
			}
			f.nothingCreated()
		})
	}
}

func TestStartInstallWithoutRuntimeIsInternalError(t *testing.T) {
	env := NewTestEnv(t0)
	_, err := StartInstall(context.Background(), env, admin, StartInstallRequest{Naam: "x", Body: InstallInput{Host: "1", Versie: "1"}})
	if err == nil || errors.Is(err, ErrValidation) {
		t.Fatalf("%v", err)
	}
}

func TestSecondStartForSameModuleAndHostReturnsExistingId(t *testing.T) {
	for _, status := range []string{StatusWacht, StatusBezig, StatusKlaar} {
		t.Run(status, func(t *testing.T) {
			f := newFx(t)
			first := f.startOK()
			inst := f.installation(first)
			inst.Status = status
			if err := f.env.Store.UpdateInstallation(context.Background(), &inst); err != nil {
				t.Fatal(err)
			}
			again, err := f.start("FosyxDBM", f.body())
			if err != nil || again.ID != first || !again.Bestaand || again.Status != status {
				t.Fatalf("%+v %v", again, err)
			}
			list, _ := f.env.Store.ListInstallationsByModule(context.Background(), "FosyxDBM")
			if len(list) != 1 {
				t.Fatalf("geen tweede installatie verwacht: %d", len(list))
			}
			if n, _ := f.kv.LLen(context.Background(), QueueKey); n != 1 {
				t.Fatalf("geen tweede wachtrij-item verwacht: %d", n)
			}
		})
	}
}

func TestStartAfterFailedInstallStartsNewOne(t *testing.T) {
	f := newFx(t)
	first := f.startOK()
	inst := f.installation(first)
	inst.Status = StatusMislukt
	if err := f.env.Store.UpdateInstallation(context.Background(), &inst); err != nil {
		t.Fatal(err)
	}
	again, err := f.start("FosyxDBM", f.body())
	if err != nil || again.ID == first || again.Bestaand || again.Status != StatusWacht {
		t.Fatalf("%+v %v", again, err)
	}
	if n, _ := f.kv.LLen(context.Background(), QueueKey); n != 2 {
		t.Fatalf("wachtrij: %d", n)
	}
}

func TestStartOnOtherHostIsNewInstallation(t *testing.T) {
	f := newFx(t)
	first := f.startOK()
	other := hosts.Host{Name: "pve2", Address: "https://pve2:8006", TokenID: "x", TokenSecretEnc: "y", Status: hosts.StatusOnline}
	if err := f.hs.CreateHost(context.Background(), &other); err != nil {
		t.Fatal(err)
	}
	res, err := f.start("FosyxDBM", InstallInput{Host: "pve2", Versie: "1.2.0"})
	if err != nil || res.ID == first || res.Bestaand {
		t.Fatalf("%+v %v", res, err)
	}
}

type brokenQueue struct{}

func (brokenQueue) Push(context.Context, int64) error { return errors.New("redis weg") }
func (brokenQueue) Pop(context.Context) (int64, bool, error) {
	return 0, false, errors.New("redis weg")
}

func TestStartInstallQueueDownMarksFailedAndReturns503Error(t *testing.T) {
	f := newFx(t)
	f.rt.Queue = brokenQueue{}
	f.ctx = WithRuntime(context.Background(), f.rt)
	_, err := f.start("FosyxDBM", f.body())
	if !errors.Is(err, ErrQueueDown) {
		t.Fatalf("%v", err)
	}
	list, _ := f.env.Store.ListInstallationsByModule(context.Background(), "FosyxDBM")
	if len(list) != 1 || list[0].Status != StatusMislukt || !strings.Contains(list[0].LogJSON, "Wachtrij niet beschikbaar") {
		t.Fatalf("%+v", list)
	}
	if _, ok := FindActive(list, f.hostID); ok {
		t.Fatal("een mislukte installatie blokkeert een nieuwe poging niet")
	}
}

func TestGetInstallReturnsStatusProgressStepAndLog(t *testing.T) {
	f := newFx(t)
	id := f.startOK()
	v, err := GetInstall(f.ctx, f.env, admin, GetInstallRequest{Naam: "fosyxdbm"})
	if err != nil || v == nil {
		t.Fatalf("%+v %v", v, err)
	}
	if v.ID != id || v.Status != StatusWacht || v.Voortgang != 0 || v.Module != "FosyxDBM" || len(v.Log) != 1 {
		t.Fatalf("%+v", v)
	}
	inst := f.installation(id)
	inst.Status, inst.Step, inst.Progress = StatusBezig, StepStart, StepProgress(StepStart)
	if err := f.env.Store.UpdateInstallation(context.Background(), &inst); err != nil {
		t.Fatal(err)
	}
	v, _ = GetInstall(f.ctx, f.env, admin, GetInstallRequest{Naam: "FosyxDBM"})
	if v.Status != StatusBezig || v.Stap != StepStart || v.Voortgang != 60 {
		t.Fatalf("%+v", v)
	}
}

func TestGetInstallWithoutInstallationIsNilWithoutError(t *testing.T) {
	f := newFx(t)
	v, err := GetInstall(f.ctx, f.env, admin, GetInstallRequest{Naam: "FosyxDBM"})
	if v != nil || err != nil {
		t.Fatalf("%+v %v", v, err)
	}
}

func TestGetInstallUnknownModuleAndUnknownIdAreNotFound(t *testing.T) {
	f := newFx(t)
	f.startOK()
	if _, err := GetInstall(f.ctx, f.env, admin, GetInstallRequest{Naam: "Nope"}); !errors.Is(err, ErrModuleUnknown) {
		t.Fatalf("%v", err)
	}
	if _, err := GetInstall(f.ctx, f.env, admin, GetInstallRequest{Naam: "FosyxDBM", ID: 999}); !errors.Is(err, ErrNotFound) {
		t.Fatalf("%v", err)
	}
	// een id van een andere module hoort niet bij deze module
	if _, err := GetInstall(f.ctx, f.env, admin, GetInstallRequest{Naam: "FosyxLog", ID: 1}); !errors.Is(err, ErrNotFound) {
		t.Fatalf("%v", err)
	}
}

func TestGetInstallByIdReturnsThatInstallation(t *testing.T) {
	f := newFx(t)
	first := f.startOK()
	inst := f.installation(first)
	inst.Status = StatusMislukt
	_ = f.env.Store.UpdateInstallation(context.Background(), &inst)
	second, _ := f.start("FosyxDBM", f.body())
	v, err := GetInstall(f.ctx, f.env, admin, GetInstallRequest{Naam: "FosyxDBM", ID: int(first)})
	if err != nil || v.ID != first || v.Status != StatusMislukt {
		t.Fatalf("%+v %v", v, err)
	}
	if v, _ := GetInstall(f.ctx, f.env, admin, GetInstallRequest{Naam: "FosyxDBM"}); v.ID != second.ID {
		t.Fatalf("zonder id de nieuwste: %+v", v)
	}
}
