package edition

import (
	"context"
	"testing"
	"time"

	"fosyx-platform/features/license"
)

type clock struct{ t time.Time }

func (c *clock) now() time.Time { return c.t }

func payload(max int, expires time.Time) license.Payload {
	return license.Payload{Customer: "Acme", IssuedAt: t0, ExpiresAt: expires, MaxNodes: max, KeyID: "k"}
}

func cluster(n int, c *clock) []*Manager {
	mem := NewMemMembership(c.now, NodeTTL)
	out := make([]*Manager, n)
	for i := range out {
		out[i] = NewManager(string(rune('a'+i)), mem, c.now)
	}
	return out
}

func TestFourthNodeIsRefusedAndRunsStandalone(t *testing.T) {
	ctx := context.Background()
	c := &clock{t0}
	nodes := cluster(4, c)
	for _, n := range nodes {
		if err := n.Activate(ctx, payload(3, t0.Add(24*time.Hour))); err != nil {
			t.Fatal(err)
		}
	}
	for i := 0; i < 3; i++ {
		if !nodes[i].State().ClusterMode {
			t.Fatalf("node %d hoort in het cluster", i)
		}
	}
	st := nodes[3].State()
	if st.ClusterMode || st.Payload == nil {
		t.Fatalf("vierde node moet standalone EE zijn: %+v", st)
	}
	if v := ToEditionView(st); v.Edition != "EE" || v.ClusterMode {
		t.Fatalf("view %+v", v)
	}
}

func TestStandaloneNodeJoinsWhenSlotFreesAfterTTL(t *testing.T) {
	ctx := context.Background()
	c := &clock{t0}
	nodes := cluster(4, c)
	for _, n := range nodes {
		_ = n.Activate(ctx, payload(3, t0.Add(48*time.Hour)))
	}
	c.t = t0.Add(20 * time.Second)
	for _, n := range nodes[:3] {
		_ = n.Tick(ctx)
	}
	c.t = t0.Add(40 * time.Second) // aanmeldingen van 20 s geleden zijn nog geldig
	_ = nodes[3].Tick(ctx)
	if nodes[3].State().ClusterMode {
		t.Fatal("cluster is nog vol, vierde node blijft standalone")
	}
	c.t = t0.Add(80 * time.Second) // niemand heeft zich vernieuwd
	_ = nodes[3].Tick(ctx)
	if !nodes[3].State().ClusterMode {
		t.Fatal("na de TTL moet de vierde node een plek krijgen")
	}
}

func TestExpiredKeyDowngradesToCEAndLeavesCluster(t *testing.T) {
	ctx := context.Background()
	c := &clock{t0}
	mem := NewMemMembership(c.now, NodeTTL)
	m := NewManager("a", mem, c.now)
	if err := m.Activate(ctx, payload(3, t0.Add(time.Hour))); err != nil {
		t.Fatal(err)
	}
	c.t = t0.Add(2 * time.Hour)
	if err := m.Tick(ctx); err != nil {
		t.Fatal(err)
	}
	if v := ToEditionView(m.State()); v.Edition != "CE" || v.ClusterMode {
		t.Fatalf("view %+v", v)
	}
	if active, _ := mem.Active(ctx); len(active) != 0 {
		t.Fatalf("node moet het cluster verlaten hebben: %v", active)
	}
}

func TestTickWithoutKeyDoesNothing(t *testing.T) {
	c := &clock{t0}
	mem := NewMemMembership(c.now, NodeTTL)
	m := NewManager("a", mem, c.now)
	if err := m.Tick(context.Background()); err != nil {
		t.Fatal(err)
	}
	if active, _ := mem.Active(context.Background()); len(active) != 0 {
		t.Fatalf("active %v", active)
	}
}
