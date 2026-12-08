package edition

import (
	"context"
	"slices"
	"testing"
	"time"

	"fosyx-platform/platform"
)

func TestRedisMembershipRenewsExpiresAndLeaves(t *testing.T) {
	ctx := context.Background()
	clock := &clock{t0}
	kv := platform.NewMemoryKV(clock.now)
	members := NewRedisMembership(kv, NodeTTL)
	assertActive := func(want ...string) {
		t.Helper()
		got, err := members.Active(ctx)
		if err != nil || got == nil || !slices.Equal(got, want) {
			t.Fatalf("Active() = %v, %v; verwacht %v", got, err, want)
		}
	}
	register := func(id string) {
		t.Helper()
		if err := members.Register(ctx, id); err != nil {
			t.Fatalf("Register(%q): %v", id, err)
		}
	}

	assertActive()
	register("b")
	register("a")
	assertActive("a", "b")

	clock.t = t0.Add(NodeTTL / 2)
	register("b")
	index, err := kv.LRange(ctx, redisNodesList, 0, -1)
	if err != nil || !slices.Equal(index, []string{"b", "a"}) {
		t.Fatalf("index na heartbeat = %v, %v", index, err)
	}

	clock.t = t0.Add(NodeTTL + time.Second)
	assertActive("b")
	for range 2 {
		if err := members.Leave(ctx, "b"); err != nil {
			t.Fatal(err)
		}
	}
	assertActive()
	register("b")
	assertActive("b")
}

func TestRedisMembershipCountsDuplicateIndexEntriesOnce(t *testing.T) {
	ctx := context.Background()
	env := NewTestEnv(t0)
	kv := platform.NewMemoryKV(env.Now)
	members := NewRedisMembership(kv, NodeTTL)
	if err := members.Register(ctx, "a"); err != nil {
		t.Fatal(err)
	}
	if _, err := kv.RPush(ctx, redisNodesList, "a"); err != nil {
		t.Fatal(err)
	}
	got, err := members.Active(ctx)
	if err != nil || !slices.Equal(got, []string{"a"}) {
		t.Fatalf("Active() = %v, %v; verwacht [a]", got, err)
	}
}
