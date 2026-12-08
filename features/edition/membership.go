package edition

import (
	"context"
	"errors"
	"slices"
	"sort"
	"sync"
	"time"

	"fosyx-platform/platform"
)

// MemMembership houdt de nodes bij in het geheugen.
type MemMembership struct {
	mu       sync.Mutex
	now      func() time.Time
	ttl      time.Duration
	lastSeen map[string]time.Time
}

// NewMemMembership maakt een lege geheugenopslag.
func NewMemMembership(now func() time.Time, ttl time.Duration) *MemMembership {
	return &MemMembership{now: now, ttl: ttl, lastSeen: map[string]time.Time{}}
}

// Register meldt nodeID aan op het huidige tijdstip.
func (m *MemMembership) Register(_ context.Context, nodeID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.lastSeen[nodeID] = m.now()
	return nil
}

// Active geeft de nodes met een aanmelding jonger dan ttl.
func (m *MemMembership) Active(_ context.Context) ([]string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	// Gebruik dezelfde vervalgrens als de sleutelopslag en geef ook zonder leden een niet-nil lijst terug.
	return ActiveNodeIDs(m.lastSeen, m.now(), m.ttl), nil
}

// Leave verwijdert nodeID.
func (m *MemMembership) Leave(_ context.Context, nodeID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.lastSeen, nodeID)
	return nil
}

const (
	redisNodesList  = "edition:nodes"
	redisNodePrefix = "edition:node:"
)

// RedisMembership houdt de nodes bij in Redis via platform.KeyValueStore.
type RedisMembership struct {
	kv  platform.KeyValueStore
	ttl time.Duration
}

// NewRedisMembership maakt de Redis-opslag.
func NewRedisMembership(kv platform.KeyValueStore, ttl time.Duration) *RedisMembership {
	return &RedisMembership{kv: kv, ttl: ttl}
}

// Register leest de index met LRange(ctx, redisNodesList, 0, -1). Voeg nodeID met
// RPush toe als het ontbreekt. Schrijf daarna de aanwezigheid met
// Set(ctx, redisNodePrefix+nodeID, "1", r.ttl), ook bij een bestaande indexvermelding.
// Stop bij de eerste opslagfout en geef die door. Door deze volgorde kan een
// mislukte Set bij de volgende poging worden hersteld zonder een extra indexvermelding.
// De registratie schrijft nu de aanwezigheid en verlengt die bij iedere heartbeat.
func (r *RedisMembership) Register(ctx context.Context, nodeID string) error {
	ids, err := r.kv.LRange(ctx, redisNodesList, 0, -1)
	if err != nil {
		return err
	}
	if !slices.Contains(ids, nodeID) {
		if _, err := r.kv.RPush(ctx, redisNodesList, nodeID); err != nil {
			return err
		}
	}
	return r.kv.Set(ctx, redisNodePrefix+nodeID, "1", r.ttl)
}

// Active leest de index met LRange(ctx, redisNodesList, 0, -1) en controleert elk
// uniek ID met Get(ctx, redisNodePrefix+id). Sla een ID over als errors.Is(err,
// platform.ErrKeyNotFound) waar is. Geef andere opslagfouten door. Geef de
// actieve IDs gesorteerd terug, met een niet-nil lege slice als er geen zijn.
// Een dubbele indexvermelding mag geen extra plaats in het cluster innemen.
// De clusteraanmelding leest nu de actuele bezetting uit de sleutelopslag.
func (r *RedisMembership) Active(ctx context.Context) ([]string, error) {
	ids, err := r.kv.LRange(ctx, redisNodesList, 0, -1)
	if err != nil {
		return nil, err
	}
	seen := make(map[string]struct{}, len(ids))
	active := []string{}
	for _, id := range ids {
		if _, exists := seen[id]; exists {
			continue
		}
		seen[id] = struct{}{}
		_, err := r.kv.Get(ctx, redisNodePrefix+id)
		if errors.Is(err, platform.ErrKeyNotFound) {
			continue
		}
		if err != nil {
			return nil, err
		}
		active = append(active, id)
	}
	sort.Strings(active)
	return active, nil
}

// Leave verwijdert de aanwezigheid. De indexvermelding kan worden hergebruikt.
func (r *RedisMembership) Leave(ctx context.Context, nodeID string) error {
	_, err := r.kv.Delete(ctx, redisNodePrefix+nodeID)
	return err
}
