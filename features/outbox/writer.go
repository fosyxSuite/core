package outbox

import (
	"context"
	"crypto/rand"
	"fmt"
	"io"
	"sort"
	"strings"
	"sync"
	"time"
)

// Writer zet nieuwe events in de outbox.
type Writer struct {
	Queue Outbox
	Now   func() time.Time
	Rand  io.Reader
}

// NewWriter maakt een Writer met crypto/rand als willekeurbron.
func NewWriter(q Outbox, now func() time.Time) *Writer {
	return &Writer{Queue: q, Now: now, Rand: rand.Reader}
}

// Add valideert, geeft het item een nieuw UUIDv7-id en zet het pending in de wachtrij (direct aan de beurt).
func (w *Writer) Add(ctx context.Context, tenant, topic string, payload []byte) (Item, error) {
	if f := ValidateAdd(tenant, topic, payload); len(f) > 0 {
		return Item{}, fmt.Errorf("%w: %s", ErrInvalid, joinFields(f))
	}
	var rnd [10]byte
	if _, err := io.ReadFull(w.Rand, rnd[:]); err != nil {
		return Item{}, err
	}
	now := w.Now()
	it := Item{ID: NewUUIDv7(now.UnixMilli(), rnd), TenantID: tenant, Topic: topic,
		Payload: payload, Status: StatusPending, NextAt: now, CreatedAt: now}
	if err := w.Queue.Enqueue(ctx, it); err != nil {
		return Item{}, err
	}
	return it, nil
}

func joinFields(f map[string]string) string {
	keys := make([]string, 0, len(f))
	for k := range f {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		parts = append(parts, k+": "+f[k])
	}
	return strings.Join(parts, "; ")
}

var (
	queueMu sync.RWMutex
	current Outbox = NewMemQueue()
)

// CurrentQueue geeft de actieve wachtrij van dit proces.
func CurrentQueue() Outbox {
	queueMu.RLock()
	defer queueMu.RUnlock()
	return current
}

// SetQueue vervangt de actieve wachtrij (bv. door een Redis-variant of in tests).
func SetQueue(q Outbox) {
	queueMu.Lock()
	current = q
	queueMu.Unlock()
}
