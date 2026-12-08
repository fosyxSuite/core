package monitoring

import (
	"encoding/json"
	"math"
	"testing"
	"time"

	"fosyx-platform/features/events"
	"fosyx-platform/features/hosts"
)

func TestContainerState(t *testing.T) {
	cases := map[string]string{
		"running": ContainerRunning, " Running ": ContainerRunning, "stopped": ContainerStopped,
		"paused": ContainerStopped, "": ContainerUnknown, "boem": ContainerUnknown,
	}
	for in, want := range cases {
		if got := ContainerState(in); got != want {
			t.Errorf("%q: %q, wil %q", in, got, want)
		}
	}
}

func TestHealthState(t *testing.T) {
	cases := map[string]string{
		"healthy": HealthHealthy, "UNHEALTHY": HealthUnhealthy, " healthy ": HealthHealthy, "": HealthUnknown, "ok": HealthUnknown,
	}
	for in, want := range cases {
		if got := HealthState(in); got != want {
			t.Errorf("%q: %q, wil %q", in, got, want)
		}
	}
}

func TestClampPercent(t *testing.T) {
	cases := []struct{ in, want float64 }{{-5, 0}, {0, 0}, {12.34, 12.3}, {99.96, 100}, {250, 100}, {math.NaN(), 0}}
	for _, c := range cases {
		if got := ClampPercent(c.in); got != c.want {
			t.Errorf("%v: %v, wil %v", c.in, got, c.want)
		}
	}
}

func TestFindModuleIgnoresCase(t *testing.T) {
	mods := []ModuleRef{{Name: "crm", Version: "v1"}, {Name: "erp"}}
	if m, ok := FindModule(mods, " CRM "); !ok || m.Version != "v1" {
		t.Fatalf("%+v %v", m, ok)
	}
	if _, ok := FindModule(mods, "log"); ok {
		t.Fatal("log gevonden")
	}
}

func TestIsUnhealthy(t *testing.T) {
	cases := []struct {
		cont, health string
		run, want    bool
	}{
		{ContainerRunning, HealthHealthy, true, false},
		{ContainerRunning, HealthUnhealthy, true, true},
		{ContainerRunning, HealthUnhealthy, false, true},
		{ContainerStopped, HealthUnknown, true, true},
		{ContainerUnknown, HealthUnknown, true, true},
		{ContainerStopped, HealthUnknown, false, false},
		{ContainerRunning, HealthUnknown, true, false},
	}
	for _, c := range cases {
		if got := IsUnhealthy(c.cont, c.health, c.run); got != c.want {
			t.Errorf("%+v: %v", c, got)
		}
	}
}

func TestBuildAppStatusRegisteredAndNot(t *testing.T) {
	c := hosts.Container{ID: 1, Name: "crm", Status: "running", CPUPct: 250, MemUsed: 1, MemTotal: 2, DiskUsed: 3, DiskTotal: 4}
	m := ModuleRef{Name: "crm", Version: "v2"}
	got := BuildAppStatus(c, &m, "unhealthy")
	want := AppStatus{Naam: "crm", Containerstatus: "running", Gezondheid: "unhealthy", CPUProcent: 100,
		GeheugenGebruikt: 1, GeheugenTotaal: 2, SchijfGebruikt: 3, SchijfTotaal: 4, Versie: "v2", NietGezond: true}
	if got != want {
		t.Fatalf("%+v", got)
	}
	c.Status = "stopped"
	got = BuildAppStatus(c, nil, "healthy")
	if got.Gezondheid != HealthUnknown || got.Versie != "" || got.NietGezond || got.Containerstatus != ContainerStopped {
		t.Fatalf("%+v", got)
	}
}

func TestTransition(t *testing.T) {
	cases := []struct {
		had, prev, now bool
		want           string
	}{
		{true, true, true, ActionUnhealthy},
		{false, false, true, ActionUnhealthy},
		{true, false, true, ""},
		{true, false, false, ActionRecovered},
		{true, true, false, ""},
		{false, false, false, ""},
	}
	for _, c := range cases {
		if got := Transition(c.had, c.prev, c.now); got != c.want {
			t.Errorf("%+v: %q", c, got)
		}
	}
}

func TestBuildChangeMessageHasTopicAndData(t *testing.T) {
	at := time.Date(2026, 12, 8, 10, 0, 0, 0, time.UTC)
	ch := StatusChange{Tenant: "acme", Host: HostRef{ID: 7, Naam: "pve1"}, App: "crm", Versie: "v1",
		Old: HealthHealthy, New: HealthUnhealthy, At: at}
	topic, payload, err := BuildChangeMessage(ch, "abc123")
	if err != nil || topic != "fosyx.acme.core.monitoring.unhealthy" {
		t.Fatalf("%q %v", topic, err)
	}
	e, err := events.UnmarshalEvent(payload)
	if err != nil || e.ID != "abc123" || e.TenantID != "acme" || e.Type != "com.fosyx.core.monitoring.unhealthy" || e.Subject != "crm" {
		t.Fatalf("%+v %v", e, err)
	}
	var d ChangeData
	if err := json.Unmarshal(e.Data, &d); err != nil {
		t.Fatal(err)
	}
	if d.Host.ID != 7 || d.Host.Naam != "pve1" || d.Applicatie != "crm" || d.Tenant != "acme" ||
		d.OudeStatus != "healthy" || d.NieuweStatus != "unhealthy" || !d.Tijdstip.Equal(at) {
		t.Fatalf("%+v", d)
	}
}

func TestBuildChangeMessageRecoveryAndDefaultTenant(t *testing.T) {
	ch := StatusChange{Tenant: "Ongeldig Ding", Host: HostRef{ID: 1, Naam: "h"}, App: "crm",
		Old: HealthUnhealthy, New: HealthHealthy, At: time.Date(2026, 12, 8, 10, 0, 0, 0, time.UTC)}
	topic, _, err := BuildChangeMessage(ch, "id1")
	if err != nil || topic != "fosyx.default.core.monitoring.recovered" {
		t.Fatalf("%q %v", topic, err)
	}
}
