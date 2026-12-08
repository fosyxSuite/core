package outbox

import (
	"context"
	"errors"
	"testing"
	"time"
)

var t0 = time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)

func mkItem(tenant, id string, next time.Time) Item {
	return Item{ID: id, TenantID: tenant, Topic: "t", Payload: []byte("p"), Status: StatusPending, NextAt: next, CreatedAt: t0}
}

func TestCountersFollowStatusPerTenant(t *testing.T) {
	ctx := context.Background()
	q := NewMemQueue()
	_ = q.Enqueue(ctx, mkItem("7", "a", t0))
	_ = q.Enqueue(ctx, mkItem("7", "b", t0))
	_ = q.Enqueue(ctx, mkItem("8", "c", t0))
	a := mkItem("7", "a", t0)
	a.Status = StatusSent
	if err := q.Update(ctx, a); err != nil {
		t.Fatal(err)
	}
	b := mkItem("7", "b", t0)
	b.Status = StatusDead
	_ = q.Update(ctx, b)
	c7, _ := q.Counts(ctx, "7")
	if c7 != (Counts{Pending: 0, Sent: 1, Dead: 1}) {
		t.Fatalf("tenant 7: %+v", c7)
	}
	c8, _ := q.Counts(ctx, "8")
	if c8 != (Counts{Pending: 1}) {
		t.Fatalf("tenant 8: %+v", c8)
	}
	c9, err := q.Counts(ctx, "9")
	if err != nil || c9 != (Counts{}) {
		t.Fatalf("onbekende tenant: %+v %v", c9, err)
	}
	ts, _ := q.Tenants(ctx)
	if len(ts) != 2 || ts[0] != "7" || ts[1] != "8" {
		t.Fatalf("tenants: %v", ts)
	}
}

func TestEnqueueDuplicateIsRejectedPerTenant(t *testing.T) {
	ctx := context.Background()
	q := NewMemQueue()
	if err := q.Enqueue(ctx, mkItem("7", "a", t0)); err != nil {
		t.Fatal(err)
	}
	if err := q.Enqueue(ctx, mkItem("7", "a", t0)); !errors.Is(err, ErrDuplicate) {
		t.Fatalf("verwacht ErrDuplicate, kreeg %v", err)
	}
	if err := q.Enqueue(ctx, mkItem("8", "a", t0)); err != nil {
		t.Fatalf("zelfde id in andere tenant mag: %v", err)
	}
	c, _ := q.Counts(ctx, "7")
	if c.Pending != 1 {
		t.Fatalf("dubbel item mag niet tellen: %+v", c)
	}
}

func TestUpdateUnknownIsNotFound(t *testing.T) {
	q := NewMemQueue()
	if err := q.Update(context.Background(), mkItem("7", "x", t0)); !errors.Is(err, ErrNotFound) {
		t.Fatalf("verwacht ErrNotFound, kreeg %v", err)
	}
}

func TestDueIsTenantScopedOrderedAndLimited(t *testing.T) {
	ctx := context.Background()
	q := NewMemQueue()
	_ = q.Enqueue(ctx, mkItem("7", "c", t0.Add(-time.Second)))
	_ = q.Enqueue(ctx, mkItem("7", "b", t0))
	_ = q.Enqueue(ctx, mkItem("7", "a", t0))
	_ = q.Enqueue(ctx, mkItem("7", "later", t0.Add(time.Hour)))
	_ = q.Enqueue(ctx, mkItem("8", "other", t0))
	got, err := q.Due(ctx, "7", t0, 10)
	if err != nil {
		t.Fatal(err)
	}
	ids := ""
	for _, it := range got {
		ids += it.ID
	}
	if ids != "cab" {
		t.Fatalf("volgorde NextAt dan id, kreeg %q", ids)
	}
	if two, _ := q.Due(ctx, "7", t0, 2); len(two) != 2 {
		t.Fatalf("limiet 2, kreeg %d", len(two))
	}
	if none, err := q.Due(ctx, "7", t0, 0); err != nil || none == nil || len(none) != 0 {
		t.Fatalf("limiet 0 geeft lege niet-nil lijst: %v %v", none, err)
	}
}
