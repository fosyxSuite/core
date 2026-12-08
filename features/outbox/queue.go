package outbox

import (
	"context"
	"sort"
	"sync"
	"time"
)

// MemQueue is de geheugenopslag van de outbox. Veilig voor gelijktijdig gebruik.
// items: QueueKey(tenant, id) -> Item. counters: tenant -> tellers, bijgehouden door bump.
type MemQueue struct {
	mu       sync.Mutex
	items    map[string]Item
	counters map[string]*Counts
}

// NewMemQueue maakt een lege MemQueue.
func NewMemQueue() *MemQueue {
	return &MemQueue{items: map[string]Item{}, counters: map[string]*Counts{}}
}

// bump past de teller van tenant aan: from (indien niet leeg) -1, to (indien niet leeg) +1.
// De aanroeper houdt q.mu vast.
func (q *MemQueue) bump(tenant string, from, to Status) {
	c := q.counters[tenant]
	if c == nil {
		c = &Counts{}
		q.counters[tenant] = c
	}
	add := func(s Status, d int64) {
		switch s {
		case StatusPending:
			c.Pending += d
		case StatusSent:
			c.Sent += d
		case StatusDead:
			c.Dead += d
		}
	}
	add(from, -1)
	add(to, 1)
}

// Enqueue bewaart it onder QueueKey(it.TenantID, it.ID). Bestaat die sleutel al: ErrDuplicate en niets wijzigen.
// Het bewaarde item krijgt altijd Status pending.
func (q *MemQueue) Enqueue(ctx context.Context, it Item) error {
	q.mu.Lock()
	defer q.mu.Unlock()
	key := QueueKey(it.TenantID, it.ID)
	if _, ok := q.items[key]; ok {
		return ErrDuplicate
	}
	it.Status = StatusPending
	q.items[key] = it
	q.bump(it.TenantID, "", StatusPending)
	return nil
}

// Due geeft maximaal limit items van tenant die aan de beurt zijn, op NextAt en dan ID.
func (q *MemQueue) Due(ctx context.Context, tenant string, now time.Time, limit int) ([]Item, error) {
	q.mu.Lock()
	defer q.mu.Unlock()
	out := []Item{}
	if limit <= 0 {
		return out, nil
	}
	for _, it := range q.items {
		if it.TenantID == tenant && IsDue(it, now) {
			out = append(out, it)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if !out[i].NextAt.Equal(out[j].NextAt) {
			return out[i].NextAt.Before(out[j].NextAt)
		}
		return out[i].ID < out[j].ID
	})
	if len(out) > limit {
		out = out[:limit]
	}
	return out, nil
}

// Update vervangt het bewaarde item; ontbreekt het: ErrNotFound.
func (q *MemQueue) Update(ctx context.Context, it Item) error {
	q.mu.Lock()
	defer q.mu.Unlock()
	key := QueueKey(it.TenantID, it.ID)
	old, ok := q.items[key]
	if !ok {
		return ErrNotFound
	}
	q.items[key] = it
	if old.Status != it.Status {
		q.bump(it.TenantID, old.Status, it.Status)
	}
	return nil
}

// Counts geeft een kopie van de tellers van tenant.
func (q *MemQueue) Counts(ctx context.Context, tenant string) (Counts, error) {
	q.mu.Lock()
	defer q.mu.Unlock()
	if c := q.counters[tenant]; c != nil {
		return *c, nil
	}
	return Counts{}, nil
}

// Tenants geeft de gesorteerde tenants waarvoor tellers bestaan.
func (q *MemQueue) Tenants(ctx context.Context) ([]string, error) {
	q.mu.Lock()
	defer q.mu.Unlock()
	out := make([]string, 0, len(q.counters))
	for t := range q.counters {
		out = append(out, t)
	}
	sort.Strings(out)
	return out, nil
}
