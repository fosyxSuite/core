package outbox

import (
	"context"
	"errors"
	"testing"
	"time"
)

type pub struct{ topic, id string }

type fakeBus struct {
	fail bool
	got  []pub
}

func (b *fakeBus) Publish(_ context.Context, topic, id string, _ []byte) error {
	b.got = append(b.got, pub{topic, id})
	if b.fail {
		return errors.New("bus down")
	}
	return nil
}

// crashQueue laat Update falen: het proces "sterft" na het publiceren.
type crashQueue struct{ Outbox }

func (crashQueue) Update(context.Context, Item) error { return errors.New("crash") }

func testCfg() Config {
	return Config{MaxAttempts: 3, BaseDelay: time.Second, MaxDelay: time.Minute, BatchSize: 10}
}

func seed(t *testing.T, q Outbox, ids ...string) {
	t.Helper()
	for i, id := range ids {
		it := mkItem("7", id, t0)
		it.CreatedAt = t0.Add(time.Duration(i))
		if err := q.Enqueue(context.Background(), it); err != nil {
			t.Fatal(err)
		}
	}
}

func TestFailingBusKeepsItemPendingWithGrowingDelay(t *testing.T) {
	ctx := context.Background()
	q, bus := NewMemQueue(), &fakeBus{fail: true}
	seed(t, q, "a")
	now := t0
	d := NewDispatcher(q, bus, testCfg(), func() time.Time { return now })

	if n, err := d.RunOnce(ctx); err != nil || n != 0 {
		t.Fatalf("ronde 1: %d %v", n, err)
	}
	if n, _ := d.RunOnce(ctx); n != 0 || len(bus.got) != 1 {
		t.Fatalf("binnen de wachttijd mag niet opnieuw: %d pogingen", len(bus.got))
	}
	now = t0.Add(time.Second)
	_, _ = d.RunOnce(ctx)
	if len(bus.got) != 2 {
		t.Fatalf("na 1 s verwacht 2 pogingen, kreeg %d", len(bus.got))
	}
	now = t0.Add(2 * time.Second) // tweede wachttijd is 2 s, vanaf t0+1s dus t0+3s
	_, _ = d.RunOnce(ctx)
	if len(bus.got) != 2 {
		t.Fatalf("wachttijd moet oplopen, kreeg %d pogingen", len(bus.got))
	}
	now = t0.Add(3 * time.Second)
	_, _ = d.RunOnce(ctx)
	if len(bus.got) != 3 {
		t.Fatalf("verwacht 3 pogingen, kreeg %d", len(bus.got))
	}
	for _, p := range bus.got {
		if p.id != "a" {
			t.Fatalf("id moet gelijk blijven: %v", bus.got)
		}
	}
}

func TestBusRecoversItemBecomesSent(t *testing.T) {
	ctx := context.Background()
	q, bus := NewMemQueue(), &fakeBus{fail: true}
	seed(t, q, "a")
	now := t0
	d := NewDispatcher(q, bus, testCfg(), func() time.Time { return now })
	_, _ = d.RunOnce(ctx)
	bus.fail = false
	now = t0.Add(time.Minute)
	if n, err := d.RunOnce(ctx); err != nil || n != 1 {
		t.Fatalf("herstel: %d %v", n, err)
	}
	if c, _ := q.Counts(ctx, "7"); c != (Counts{Sent: 1}) {
		t.Fatalf("tellers: %+v", c)
	}
}

func TestAlwaysFailingBusEndsInDeadLetters(t *testing.T) {
	ctx := context.Background()
	q, bus := NewMemQueue(), &fakeBus{fail: true}
	seed(t, q, "a")
	now := t0
	d := NewDispatcher(q, bus, testCfg(), func() time.Time { return now })
	for i := 0; i < 6; i++ {
		_, _ = d.RunOnce(ctx)
		now = now.Add(time.Hour)
	}
	if len(bus.got) != 3 {
		t.Fatalf("precies MaxAttempts pogingen, kreeg %d", len(bus.got))
	}
	if c, _ := q.Counts(ctx, "7"); c != (Counts{Dead: 1}) {
		t.Fatalf("tellers: %+v", c)
	}
}

func TestRestartMidBatchRepublishesAtMostOnceWithSameID(t *testing.T) {
	ctx := context.Background()
	q, bus := NewMemQueue(), &fakeBus{}
	seed(t, q, "a", "b")
	crashed := NewDispatcher(crashQueue{q}, bus, testCfg(), func() time.Time { return t0 })
	if _, err := crashed.RunOnce(ctx); err == nil {
		t.Fatal("verwacht een fout bij de crash")
	}
	if len(bus.got) != 1 || bus.got[0].id != "a" {
		t.Fatalf("voor de crash alleen a: %v", bus.got)
	}
	restarted := NewDispatcher(q, bus, testCfg(), func() time.Time { return t0 })
	if n, err := restarted.RunOnce(ctx); err != nil || n != 2 {
		t.Fatalf("herstart: %d %v", n, err)
	}
	count := map[string]int{}
	for _, p := range bus.got {
		count[p.id]++
	}
	if count["a"] != 2 || count["b"] != 1 || len(bus.got) != 3 {
		t.Fatalf("a hooguit één keer extra, zelfde id: %v", bus.got)
	}
	if c, _ := q.Counts(ctx, "7"); c != (Counts{Sent: 2}) {
		t.Fatalf("tellers: %+v", c)
	}
}

func TestRunOnceCoversEveryTenantAndStopsOnCancel(t *testing.T) {
	q, bus := NewMemQueue(), &fakeBus{}
	_ = q.Enqueue(context.Background(), mkItem("7", "a", t0))
	_ = q.Enqueue(context.Background(), mkItem("8", "b", t0))
	d := NewDispatcher(q, bus, testCfg(), func() time.Time { return t0 })
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := d.RunOnce(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("verwacht Canceled, kreeg %v", err)
	}
	if n, err := d.RunOnce(context.Background()); err != nil || n != 2 {
		t.Fatalf("beide tenants: %d %v", n, err)
	}
}
