package monitoring

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"fosyx-platform/features/events"
	"fosyx-platform/features/hosts"
	"fosyx-platform/platform"
)

var t0 = time.Date(2026, 12, 8, 10, 0, 0, 0, time.UTC)

var admin = platform.Principal{ID: 1, Username: "root", Role: "admin"}

type fakeSource struct {
	hostList []HostRef
	conts    map[int64][]hosts.Container
	contErr  map[int64]error
	mods     []ModuleRef
	hostsErr error
}

func (f *fakeSource) Hosts(context.Context) ([]HostRef, error) { return f.hostList, f.hostsErr }
func (f *fakeSource) Containers(_ context.Context, id int64) ([]hosts.Container, error) {
	if e := f.contErr[id]; e != nil {
		return nil, e
	}
	return f.conts[id], nil
}
func (f *fakeSource) Modules(context.Context) ([]ModuleRef, error) { return f.mods, nil }

type fakeProber struct{ health map[string]string }

func (f *fakeProber) Health(_ context.Context, m ModuleRef) string {
	if h, ok := f.health[m.Name]; ok {
		return h
	}
	return HealthHealthy
}

type sent struct {
	tenant, topic string
	payload       []byte
}

type fakeEmit struct {
	msgs []sent
	err  error
}

func (f *fakeEmit) Emit(_ context.Context, tenant, topic string, payload []byte) error {
	if f.err != nil {
		return f.err
	}
	f.msgs = append(f.msgs, sent{tenant, topic, payload})
	return nil
}

type scene struct {
	env Env
	ctx context.Context
	src *fakeSource
	pr  *fakeProber
	em  *fakeEmit
}

func crm(status string) hosts.Container {
	return hosts.Container{ID: 101, Name: "crm", Status: status, CPUPct: 12.5, MemUsed: 100, MemTotal: 200, DiskUsed: 1000, DiskTotal: 5000}
}

func newScene() *scene {
	s := &scene{
		src: &fakeSource{
			hostList: []HostRef{{ID: 1, Naam: "pve1"}},
			conts:    map[int64][]hosts.Container{1: {crm("running")}},
			contErr:  map[int64]error{},
			mods:     []ModuleRef{{Name: "crm", Upstream: "http://crm", Version: "v1"}},
		},
		pr: &fakeProber{health: map[string]string{}},
		em: &fakeEmit{},
	}
	s.env = NewTestEnv(t0)
	s.ctx = WithRuntime(context.Background(), Runtime{Source: s.src, Prober: s.pr, Emit: s.em})
	return s
}

func (s *scene) measure(t *testing.T) []HostMonitor {
	t.Helper()
	out, err := GetMonitoring(s.ctx, s.env, admin, GetMonitoringRequest{})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func TestMonitoringListsHostWithAppFields(t *testing.T) {
	s := newScene()
	out := s.measure(t)
	if len(out) != 1 || out[0].ID != 1 || out[0].Naam != "pve1" || out[0].Status != HostOnline || len(out[0].Applicaties) != 1 {
		t.Fatalf("%+v", out)
	}
	want := AppStatus{Naam: "crm", Containerstatus: "running", Gezondheid: "healthy", CPUProcent: 12.5,
		GeheugenGebruikt: 100, GeheugenTotaal: 200, SchijfGebruikt: 1000, SchijfTotaal: 5000, Versie: "v1"}
	if out[0].Applicaties[0] != want {
		t.Fatalf("%+v", out[0].Applicaties[0])
	}
	if len(s.em.msgs) != 0 {
		t.Fatal("event bij gezonde app")
	}
}

func TestMonitoringWithoutHostsIsEmptyNonNilList(t *testing.T) {
	s := newScene()
	s.src.hostList = nil
	out := s.measure(t)
	if out == nil || len(out) != 0 {
		t.Fatalf("%#v", out)
	}
}

func TestUnreachableHostIsListedAndOthersStayVisible(t *testing.T) {
	s := newScene()
	s.src.hostList = []HostRef{{ID: 1, Naam: "pve1"}, {ID: 2, Naam: "pve2"}}
	s.src.contErr[1] = hosts.ErrHostUnreachable
	s.src.conts[2] = []hosts.Container{crm("running")}
	out := s.measure(t)
	if len(out) != 2 || out[0].Status != HostUnreachable || out[0].Applicaties == nil || len(out[0].Applicaties) != 0 {
		t.Fatalf("%+v", out)
	}
	if out[1].Status != HostOnline || len(out[1].Applicaties) != 1 {
		t.Fatalf("%+v", out[1])
	}
	if len(s.em.msgs) != 0 {
		t.Fatal("event voor onbereikbare host")
	}
}

func TestHostListErrorIsReturned(t *testing.T) {
	s := newScene()
	s.src.hostsErr = errors.New("db weg")
	if _, err := GetMonitoring(s.ctx, s.env, admin, GetMonitoringRequest{}); err == nil {
		t.Fatal("geen fout")
	}
}

func TestUnhealthyPublishesExactlyOneEventUntilRecovery(t *testing.T) {
	s := newScene()
	s.pr.health["crm"] = HealthUnhealthy
	out := s.measure(t)
	if !out[0].Applicaties[0].NietGezond || len(s.em.msgs) != 1 {
		t.Fatalf("%+v %d", out, len(s.em.msgs))
	}
	m := s.em.msgs[0]
	topic, err := events.ParseTopic(m.topic)
	if err != nil || topic.App != "core" || topic.Entity != "monitoring" || topic.Action != "unhealthy" {
		t.Fatalf("%q %v", m.topic, err)
	}
	e, err := events.UnmarshalEvent(m.payload)
	if err != nil || !strings.Contains(string(e.Data), `"oude_status":"healthy"`) || !strings.Contains(string(e.Data), `"nieuwe_status":"unhealthy"`) {
		t.Fatalf("%s %v", e.Data, err)
	}
	s.measure(t)
	s.measure(t)
	if len(s.em.msgs) != 1 {
		t.Fatalf("nieuw event bij ongewijzigde status: %d", len(s.em.msgs))
	}
}

func TestRecoveryPublishesOneRecoveredEventAndWarningDisappears(t *testing.T) {
	s := newScene()
	s.pr.health["crm"] = HealthUnhealthy
	s.measure(t)
	s.pr.health["crm"] = HealthHealthy
	out := s.measure(t)
	if out[0].Applicaties[0].NietGezond {
		t.Fatal("waarschuwing blijft")
	}
	if len(s.em.msgs) != 2 || !strings.HasSuffix(s.em.msgs[1].topic, ".recovered") {
		t.Fatalf("%+v", s.em.msgs)
	}
	s.measure(t)
	if len(s.em.msgs) != 2 {
		t.Fatal("dubbel herstel-event")
	}
}

func TestStoppedRegisteredAppIsUnhealthyButUnregisteredIsNot(t *testing.T) {
	s := newScene()
	s.src.conts[1] = []hosts.Container{crm("stopped"), {ID: 102, Name: "tooling", Status: "stopped"}}
	out := s.measure(t)
	apps := out[0].Applicaties
	if len(apps) != 2 || !apps[0].NietGezond || apps[0].Containerstatus != ContainerStopped || apps[1].Naam != "tooling" || apps[1].NietGezond {
		t.Fatalf("%+v", apps)
	}
	if len(s.em.msgs) != 1 {
		t.Fatalf("%d events", len(s.em.msgs))
	}
}

func TestFailedPublishKeepsStateSoNextMeasurementRetries(t *testing.T) {
	s := newScene()
	s.pr.health["crm"] = HealthUnhealthy
	s.em.err = errors.New("outbox vol")
	out := s.measure(t)
	if len(out) != 1 || !out[0].Applicaties[0].NietGezond {
		t.Fatalf("%+v", out)
	}
	s.em.err = nil
	s.measure(t)
	if len(s.em.msgs) != 1 {
		t.Fatalf("%d events", len(s.em.msgs))
	}
}

func TestFirstHealthyMeasurementStoresStateWithoutEvent(t *testing.T) {
	s := newScene()
	s.measure(t)
	st, err := s.env.Store.GetAppStateByHostApp(s.ctx, 1, "crm")
	if err != nil || !st.Healthy {
		t.Fatalf("%+v %v", st, err)
	}
}
