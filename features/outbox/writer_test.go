package outbox

import (
	"bytes"
	"context"
	"errors"
	"testing"
)

func TestAddCreatesPendingItemWithUUIDv7(t *testing.T) {
	ctx := context.Background()
	q := NewMemQueue()
	w := NewWriter(q, func() time2 { return t0 })
	it, err := w.Add(ctx, "7", "app.t.created", []byte("{}"))
	if err != nil {
		t.Fatal(err)
	}
	if !IsUUIDv7(it.ID) || it.Status != StatusPending || it.TenantID != "7" {
		t.Fatalf("item: %+v", it)
	}
	if c, _ := q.Counts(ctx, "7"); c.Pending != 1 {
		t.Fatalf("teller: %+v", c)
	}
	if got, _ := q.Due(ctx, "7", t0, 5); len(got) != 1 || got[0].ID != it.ID {
		t.Fatalf("item moet direct aan de beurt zijn: %v", got)
	}
}

func TestAddUsesInjectedRandomness(t *testing.T) {
	w := NewWriter(NewMemQueue(), func() time2 { return t0 })
	w.Rand = bytes.NewReader(make([]byte, 10))
	a, err := w.Add(context.Background(), "7", "x", nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := w.Add(context.Background(), "7", "x", nil); err == nil {
		t.Fatal("lege willekeurbron moet een fout geven")
	}
	if a.ID[14] != '7' {
		t.Fatalf("versie 7 verwacht: %s", a.ID)
	}
}

func TestAddInvalidInputIsErrInvalid(t *testing.T) {
	w := NewWriter(NewMemQueue(), func() time2 { return t0 })
	if _, err := w.Add(context.Background(), "", "x", nil); !errors.Is(err, ErrInvalid) {
		t.Fatalf("verwacht ErrInvalid, kreeg %v", err)
	}
	if _, err := w.Add(context.Background(), "7", "", nil); !errors.Is(err, ErrInvalid) {
		t.Fatalf("verwacht ErrInvalid, kreeg %v", err)
	}
}
