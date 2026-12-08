// Code gegenereerd door DevTeam2 uit spec.yaml. NIET MET DE HAND WIJZIGEN: pas de spec aan.

package audit

import (
	"context"
	"fmt"
	"sort"
	"sync"
	"unicode/utf8"

	"github.com/jmoiron/sqlx"
)

// Store is alle opslag van deze feature. SQLStore gebruikt de database, MemStore het geheugen (tests).
type Store interface {
	CreateAuditEvent(ctx context.Context, v *AuditEvent) error
	ListAuditEventsByTenant(ctx context.Context, tenantID string) ([]AuditEvent, error)
}

// SQLStore bewaart in PostgreSQL via sqlx.
type SQLStore struct {
	db *sqlx.DB
}

// NewSQLStore maakt een SQLStore.
func NewSQLStore(db *sqlx.DB) *SQLStore {
	return &SQLStore{db: db}
}

func (s *SQLStore) CreateAuditEvent(ctx context.Context, v *AuditEvent) error {
	_, err := s.db.ExecContext(ctx, s.db.Rebind("INSERT INTO \"audit_events\" (\"id\", \"tenant_id\", \"actor\", \"action\", \"entity\", \"entity_id\", \"occurred_at\", \"request_id\", \"ip\", \"detail\") VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)"), v.ID, v.TenantID, v.Actor, v.Action, v.Entity, v.EntityID, v.OccurredAt, v.RequestID, v.IP, v.Detail)
	return err
}

func (s *SQLStore) ListAuditEventsByTenant(ctx context.Context, tenantID string) ([]AuditEvent, error) {
	out := []AuditEvent{}
	err := s.db.SelectContext(ctx, &out, s.db.Rebind("SELECT \"id\", \"tenant_id\", \"actor\", \"action\", \"entity\", \"entity_id\", \"occurred_at\", \"request_id\", \"ip\", \"detail\" FROM \"audit_events\" WHERE \"tenant_id\" = ? ORDER BY \"id\""), tenantID)
	return out, err
}

// MemStore bewaart in het geheugen; voor tests en voor draaien zonder database.
type MemStore struct {
	mu         sync.Mutex
	seq        int64
	auditEvent map[string]AuditEvent
}

// NewMemStore maakt een lege MemStore.
func NewMemStore() *MemStore {
	return &MemStore{
		auditEvent: map[string]AuditEvent{},
	}
}

// checkAuditEventLen weigert te lange tekst, net als de database (VARCHAR-lengte uit spec.yaml).
func checkAuditEventLen(v *AuditEvent) error {
	if n := utf8.RuneCountInString(v.ID); n > 36 {
		return fmt.Errorf("Error 1406 (22001): Data too long for column 'id' (%d characters, column allows 36)", n)
	}
	if n := utf8.RuneCountInString(v.TenantID); n > 64 {
		return fmt.Errorf("Error 1406 (22001): Data too long for column 'tenant_id' (%d characters, column allows 64)", n)
	}
	if n := utf8.RuneCountInString(v.Actor); n > 100 {
		return fmt.Errorf("Error 1406 (22001): Data too long for column 'actor' (%d characters, column allows 100)", n)
	}
	if n := utf8.RuneCountInString(v.Action); n > 100 {
		return fmt.Errorf("Error 1406 (22001): Data too long for column 'action' (%d characters, column allows 100)", n)
	}
	if n := utf8.RuneCountInString(v.Entity); n > 100 {
		return fmt.Errorf("Error 1406 (22001): Data too long for column 'entity' (%d characters, column allows 100)", n)
	}
	if n := utf8.RuneCountInString(v.EntityID); n > 200 {
		return fmt.Errorf("Error 1406 (22001): Data too long for column 'entity_id' (%d characters, column allows 200)", n)
	}
	if n := utf8.RuneCountInString(v.RequestID); n > 100 {
		return fmt.Errorf("Error 1406 (22001): Data too long for column 'request_id' (%d characters, column allows 100)", n)
	}
	if n := utf8.RuneCountInString(v.IP); n > 64 {
		return fmt.Errorf("Error 1406 (22001): Data too long for column 'ip' (%d characters, column allows 64)", n)
	}
	return nil
}

func (m *MemStore) CreateAuditEvent(ctx context.Context, v *AuditEvent) error {
	if err := checkAuditEventLen(v); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.auditEvent[v.ID] = *v
	return nil
}

func (m *MemStore) ListAuditEventsByTenant(ctx context.Context, tenantID string) ([]AuditEvent, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := []AuditEvent{}
	for _, v := range m.sortedAuditEventBy(func(a, b AuditEvent) bool { return a.ID < b.ID }) {
		if v.TenantID == tenantID {
			out = append(out, v)
		}
	}
	return out, nil
}

func (m *MemStore) sortedAuditEvent() []AuditEvent {
	return m.sortedAuditEventBy(func(a, b AuditEvent) bool { return a.ID < b.ID })
}

func (m *MemStore) sortedAuditEventBy(less func(a, b AuditEvent) bool) []AuditEvent {
	out := make([]AuditEvent, 0, len(m.auditEvent))
	for _, v := range m.auditEvent {
		out = append(out, v)
	}
	sort.SliceStable(out, func(i, j int) bool { return less(out[i], out[j]) })
	return out
}

var (
	_ Store = (*SQLStore)(nil)
	_ Store = (*MemStore)(nil)
)
