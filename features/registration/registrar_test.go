package registration

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"fosyx-platform/features/gateway"
	"fosyx-platform/platform"
)

var (
	admin = platform.Principal{Username: "root", Role: "admin"}
	mod   = Module{Name: "fosyxdbm", Upstream: "http://fosyxdbm:8080", Version: "v1"}
)

type auditRec struct{ lines []string }

func (a *auditRec) Log(ctx context.Context, action, entity, id string) error {
	who, _ := platform.PrincipalFrom(ctx)
	a.lines = append(a.lines, who.Username+"|"+action+"|"+entity+"|"+id)
	return nil
}

type failGateway struct {
	GatewayPort
	err error
}

func (f failGateway) Ensure(context.Context, gateway.App) (bool, error) { return false, f.err }

type rig struct {
	r    *Registrar
	kv   platform.KeyValueStore
	id   *MemIdentity
	bus  *MemBus
	mon  *MemMonitor
	aud  *auditRec
	base GatewayPort
}

func newRig() *rig {
	kv := platform.NewMemoryKV(time.Now)
	g := GatewayKV{KV: kv}
	x := &rig{kv: kv, id: NewMemIdentity(), bus: NewMemBus(), mon: NewMemMonitor(), aud: &auditRec{}, base: g}
	x.r = &Registrar{Gateway: g, Identity: x.id, Bus: x.bus, Monitor: x.mon, Audit: x.aud}
	return x
}

func (x *rig) apps(t *testing.T) []gateway.App {
	apps, err := gateway.LoadApps(context.Background(), x.kv)
	if err != nil {
		t.Fatal(err)
	}
	return apps
}

func (x *rig) empty(t *testing.T) bool {
	return len(x.apps(t)) == 0 && len(x.id.Clients) == 0 && len(x.bus.Topics) == 0 && len(x.mon.Targets) == 0
}

func TestRegisterCreatesAllCouplingsAndAudit(t *testing.T) {
	x := newRig()
	if err := x.r.Register(context.Background(), admin, mod); err != nil {
		t.Fatal(err)
	}
	apps := x.apps(t)
	if len(apps) != 1 || apps[0].Name != "fosyxdbm" || apps[0].Upstream != mod.Upstream || apps[0].Version != "v1" {
		t.Fatalf("apps=%+v", apps)
	}
	cfg, err := gateway.GenerateConfig(apps, gateway.ConfigOptions{})
	if err != nil || !strings.Contains(cfg, "/fosyxdbm/v1/*") || !strings.Contains(cfg, "jwt-auth") || !strings.Contains(cfg, "fosyxdbm:8080") {
		t.Errorf("config must route /fosyxdbm/v1 with token check: %v\n%s", err, cfg)
	}
	c := x.id.Clients["fosyxdbm"]
	if len(c.Roles) < 2 || c.Roles[0] != "admin" || c.Roles[1] != "user" {
		t.Errorf("client=%+v", c)
	}
	if !x.bus.Topics["fosyx.default.fosyxdbm.module.started"] || len(x.bus.Topics) != 3 {
		t.Errorf("topics=%v", x.bus.Topics)
	}
	if _, ok := x.mon.Targets["fosyxdbm"]; !ok {
		t.Error("monitoring target missing")
	}
	if len(x.aud.lines) != 1 || x.aud.lines[0] != "root|module.register|module|fosyxdbm" {
		t.Errorf("audit=%v", x.aud.lines)
	}
}

func TestRegisterTwiceIsIdempotent(t *testing.T) {
	x := newRig()
	for i := 0; i < 2; i++ {
		if err := x.r.Register(context.Background(), admin, mod); err != nil {
			t.Fatal(err)
		}
	}
	if len(x.apps(t)) != 1 || len(x.id.Clients) != 1 || len(x.bus.Topics) != 3 || len(x.mon.Targets) != 1 {
		t.Errorf("duplicates: apps=%d clients=%d topics=%d targets=%d", len(x.apps(t)), len(x.id.Clients), len(x.bus.Topics), len(x.mon.Targets))
	}
}

func TestFailingCouplingRollsBackAndNamesIt(t *testing.T) {
	boom := errors.New("boom")
	cases := map[string]func(x *rig){
		StepGateway:    func(x *rig) { x.r.Gateway = failGateway{GatewayPort: x.base, err: boom} },
		StepIdentity:   func(x *rig) { x.id.FailEnsure = boom },
		StepBus:        func(x *rig) { x.bus.FailEnsure = boom },
		StepMonitoring: func(x *rig) { x.mon.FailEnsure = boom },
	}
	for name, setup := range cases {
		x := newRig()
		setup(x)
		err := x.r.Register(context.Background(), admin, mod)
		var sf *StepFailure
		if !errors.As(err, &sf) || sf.Step != name || !strings.Contains(err.Error(), name) {
			t.Errorf("%s: err=%v", name, err)
		}
		if !x.empty(t) || len(x.aud.lines) != 0 {
			t.Errorf("%s: not rolled back: apps=%v clients=%v topics=%v targets=%v audit=%v", name, x.apps(t), x.id.Clients, x.bus.Topics, x.mon.Targets, x.aud.lines)
		}
	}
}

func TestFailedSecondRegisterKeepsExistingRegistration(t *testing.T) {
	x := newRig()
	if err := x.r.Register(context.Background(), admin, mod); err != nil {
		t.Fatal(err)
	}
	x.mon.FailEnsure = errors.New("boom")
	if err := x.r.Register(context.Background(), admin, mod); err == nil {
		t.Fatal("want error")
	}
	if len(x.apps(t)) != 1 || len(x.id.Clients) != 1 || len(x.bus.Topics) != 3 {
		t.Error("existing registration was removed by rollback")
	}
}

func TestDeregisterRemovesEverythingAndRouteIsGone(t *testing.T) {
	x := newRig()
	_ = x.r.Register(context.Background(), admin, mod)
	if err := x.r.Deregister(context.Background(), admin, mod); err != nil {
		t.Fatal(err)
	}
	if !x.empty(t) {
		t.Error("leftovers after deregister")
	}
	cfg, _ := gateway.GenerateConfig(x.apps(t), gateway.ConfigOptions{})
	if strings.Contains(cfg, "/fosyxdbm/v1") {
		t.Errorf("route still configured:\n%s", cfg)
	}
	if n := len(x.aud.lines); n != 2 || x.aud.lines[1] != "root|module.deregister|module|fosyxdbm" {
		t.Errorf("audit=%v", x.aud.lines)
	}
}

func TestDeregisterWithMissingPartsContinuesWithoutError(t *testing.T) {
	x := newRig()
	_ = x.r.Register(context.Background(), admin, mod)
	_ = x.r.Gateway.Remove(context.Background(), mod.Name) // route ontbreekt al
	delete(x.id.Clients, "fosyxdbm")                       // client ook
	if err := x.r.Deregister(context.Background(), admin, mod); err != nil {
		t.Fatalf("err=%v", err)
	}
	if len(x.bus.Topics) != 0 || len(x.mon.Targets) != 0 {
		t.Error("remaining parts must still be cleaned up")
	}
	if err := x.r.Deregister(context.Background(), admin, mod); err != nil {
		t.Errorf("never registered module: %v", err)
	}
}

func TestOnlyAdminMayRegisterOrDeregister(t *testing.T) {
	x := newRig()
	_ = x.r.Register(context.Background(), admin, mod)
	before := len(x.aud.lines)
	cases := []struct {
		who  platform.Principal
		want error
	}{{platform.Principal{}, ErrUnauthorized}, {platform.Principal{Username: "u", Role: "user"}, ErrForbidden}}
	for _, c := range cases {
		if err := x.r.Deregister(context.Background(), c.who, mod); !errors.Is(err, c.want) {
			t.Errorf("deregister %v: %v", c.who, err)
		}
	}
	if len(x.apps(t)) != 1 || len(x.id.Clients) != 1 || len(x.aud.lines) != before {
		t.Error("deregister by non-admin changed something")
	}
	y := newRig()
	for _, c := range cases {
		if err := y.r.Register(context.Background(), c.who, mod); !errors.Is(err, c.want) {
			t.Errorf("register %v: %v", c.who, err)
		}
	}
	if !y.empty(t) || len(y.aud.lines) != 0 {
		t.Error("register by non-admin changed something")
	}
}

func TestGatewayKVEnsureAndRemove(t *testing.T) {
	g := GatewayKV{KV: platform.NewMemoryKV(time.Now)}
	ctx := context.Background()
	app := gateway.App{Name: "erp", Upstream: "http://erp:1", Version: "v1"}
	if created, err := g.Ensure(ctx, app); !created || err != nil {
		t.Fatalf("first: %v %v", created, err)
	}
	if created, err := g.Ensure(ctx, app); created || err != nil {
		t.Fatalf("second: %v %v", created, err)
	}
	if err := g.Remove(ctx, "erp"); err != nil {
		t.Fatal(err)
	}
	if err := g.Remove(ctx, "erp"); !errors.Is(err, ErrNotFound) {
		t.Errorf("want ErrNotFound, got %v", err)
	}
}
