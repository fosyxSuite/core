package hosts

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

func named(name string) HostInput {
	in := goodInput()
	in.Naam = name
	return in
}

func TestSecondAndThirdHostAreAllowed(t *testing.T) {
	ctx, env, _ := setup()
	for _, n := range []string{"pve1", "pve2", "pve3"} {
		if _, err := create(ctx, env, named(n)); err != nil {
			t.Fatalf("%s: %v", n, err)
		}
	}
	if l, _ := ListHosts(ctx, env, admin, ListHostsRequest{}); len(l) != 3 || l[0].Capaciteit.CPU.Totaal != 8 {
		t.Fatalf("%+v", l)
	}
}

func TestCreateHostRejectsDuplicateNameAndLongLabel(t *testing.T) {
	ctx, env, fake := setup()
	create(ctx, env, named("Pve1"))
	calls := fake.Calls
	_, err := create(ctx, env, named("PVE1"))
	var fe FieldError
	if !errors.As(err, &fe) || fe.Fields["naam"] == "" {
		t.Fatalf("%v", err)
	}
	in := named("andere")
	in.Label = strings.Repeat("l", 51)
	if _, err = create(ctx, env, in); !errors.As(err, &fe) || fe.Fields["label"] == "" {
		t.Fatalf("%v", err)
	}
	if fake.Calls != calls {
		t.Fatal("adapter mag niet worden aangeroepen bij validatiefouten")
	}
	if n, _ := env.Store.CountHost(ctx); n != 1 {
		t.Fatalf("aantal %d", n)
	}
}

func TestCreateHostNodeDefaultsToFirstAndUnknownIs400(t *testing.T) {
	ctx, env, fake := setup()
	v, err := create(ctx, env, named("a"))
	if err != nil || v.Node != "pve1" {
		t.Fatalf("%+v %v", v, err)
	}
	in := named("b")
	in.Node = "bestaatniet"
	var fe FieldError
	if _, err = create(ctx, env, in); !errors.As(err, &fe) || fe.Fields["node"] == "" {
		t.Fatalf("%v", err)
	}
	if n, _ := env.Store.CountHost(ctx); n != 1 {
		t.Fatal("niets opslaan bij onbekende node")
	}
	in.Node = "pve2"
	in.Label = "productie"
	v, err = create(ctx, env, in)
	if err != nil || v.Node != "pve2" || v.Label != "productie" {
		t.Fatalf("%+v %v", v, err)
	}
	if _, err = ListContainers(ctx, env, admin, ListContainersRequest{ID: v.ID}); err != nil || fake.LastCon.Node != "pve2" {
		t.Fatalf("node niet doorgegeven: %v %v", fake.LastCon, err)
	}
	GetHost(ctx, env, admin, GetHostRequest{ID: v.ID})
	if fake.LastCon.Node != "pve2" {
		t.Fatalf("GetHost node %q", fake.LastCon.Node)
	}
}

func TestCheckHostConnectionStoresNothing(t *testing.T) {
	ctx, env, fake := setup()
	r, err := CheckHostConnection(ctx, env, admin, CheckHostConnectionRequest{Body: goodInput()})
	if err != nil || r.Status != "ok" || r.Node != "pve1" || len(r.Nodes) != 2 {
		t.Fatalf("%+v %v", r, err)
	}
	if n, _ := env.Store.CountHost(ctx); n != 0 {
		t.Fatal("niets opslaan")
	}
	fake.CheckE = ErrTokenInvalid
	if _, err = CheckHostConnection(ctx, env, admin, CheckHostConnectionRequest{Body: goodInput()}); !errors.Is(err, ErrTokenInvalid) {
		t.Fatalf("%v", err)
	}
	fake.CheckE = ErrHostUnreachable
	if _, err = CheckHostConnection(ctx, env, admin, CheckHostConnectionRequest{Body: goodInput()}); !errors.Is(err, ErrHostUnreachable) {
		t.Fatalf("%v", err)
	}
}

func TestDeleteHostInUseIsRefusedWithAppList(t *testing.T) {
	fake := &FakeAdapter{Snap: SampleSnapshot()}
	var apps []string
	rt := Runtime{Adapter: fake, Key: testKey, InUse: func(context.Context, int64) ([]string, error) { return apps, nil }}
	ctx := WithRuntime(context.Background(), rt)
	env := NewTestEnv(t0)
	v, _ := create(ctx, env, goodInput())
	apps = []string{"module fosyx-log", "databasecluster main"}
	err := DeleteHost(ctx, env, admin, DeleteHostRequest{ID: v.ID})
	if !errors.Is(err, ErrHostInUse) || !strings.Contains(err.Error(), "module fosyx-log") || !strings.Contains(err.Error(), "databasecluster main") {
		t.Fatalf("%v", err)
	}
	if _, err = env.Store.GetHost(ctx, v.ID); err != nil {
		t.Fatal("host moet blijven bestaan")
	}
	apps = nil
	if err = DeleteHost(ctx, env, admin, DeleteHostRequest{ID: v.ID}); err != nil {
		t.Fatal(err)
	}
	if err = DeleteHost(ctx, env, admin, DeleteHostRequest{ID: v.ID}); !errors.Is(err, ErrNotFound) {
		t.Fatalf("%v", err)
	}
}

func TestOverviewOfflineHostKeepsLastKnownDataAndIsNotCounted(t *testing.T) {
	ctx, env, fake := setup()
	create(ctx, env, goodInput())
	o, err := GetHostOverview(ctx, env, admin, GetHostOverviewRequest{})
	if err != nil || o.Online != 1 || o.Totalen.CPU.Totaal != 8 {
		t.Fatalf("%+v %v", o, err)
	}
	fake.CapE = ErrHostUnreachable
	env.Now = func() time.Time { return t0.Add(time.Hour) }
	o, err = GetHostOverview(ctx, env, admin, GetHostOverviewRequest{})
	if err != nil || o.Offline != 1 || o.Online != 0 || o.Totalen.CPU.Totaal != 0 {
		t.Fatalf("%+v %v", o, err)
	}
	h := o.Hosts[0]
	if h.Status != "offline" || h.LaatstGezien == nil || !h.LaatstGezien.Equal(t0) || h.Capaciteit.CPU.Totaal != 8 {
		t.Fatalf("%+v", h)
	}
	if e, _ := GetHostOverview(WithRuntime(context.Background(), Runtime{Adapter: fake, Key: testKey}), NewTestEnv(t0), admin, GetHostOverviewRequest{}); e.Hosts == nil {
		t.Fatal("Hosts nooit nil")
	}
}

func TestHostHistoryOnlineAndOffline(t *testing.T) {
	ctx, env, fake := setup()
	v, _ := create(ctx, env, goodInput())
	h, err := GetHostHistory(ctx, env, admin, GetHostHistoryRequest{ID: v.ID})
	if err != nil || h.Status != "online" || len(h.Punten) != 3 {
		t.Fatalf("%+v %v", h, err)
	}
	fake.CapE = ErrHostUnreachable
	h, err = GetHostHistory(ctx, env, admin, GetHostHistoryRequest{ID: v.ID})
	if err != nil || h.Status != "offline" || h.Punten == nil || len(h.Punten) != 0 {
		t.Fatalf("%+v %v", h, err)
	}
	if got, _ := env.Store.GetHost(ctx, v.ID); got.Status != "offline" {
		t.Fatal(got.Status)
	}
	if _, err = GetHostHistory(ctx, env, admin, GetHostHistoryRequest{ID: 99}); !errors.Is(err, ErrNotFound) {
		t.Fatalf("%v", err)
	}
}
