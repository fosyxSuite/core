// Code gegenereerd door DevTeam2 uit spec.yaml. NIET MET DE HAND WIJZIGEN: pas de spec aan.

package tenants

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sort"
	"sync"
	"unicode/utf8"

	"github.com/jmoiron/sqlx"
)

// Store is alle opslag van deze feature. SQLStore gebruikt de database, MemStore het geheugen (tests).
type Store interface {
	ListTenant(ctx context.Context, limit, offset int) ([]Tenant, error)
	CountTenant(ctx context.Context) (int, error)
	GetTenant(ctx context.Context, iD int64) (Tenant, error)
	CreateTenant(ctx context.Context, v *Tenant) error
	UpdateTenant(ctx context.Context, v *Tenant) error
	GetTenantBySlug(ctx context.Context, slug string) (Tenant, error)
	GetTenantByDomain(ctx context.Context, domain string) (Tenant, error)
}

// SQLStore bewaart in PostgreSQL via sqlx.
type SQLStore struct {
	db *sqlx.DB
}

// NewSQLStore maakt een SQLStore.
func NewSQLStore(db *sqlx.DB) *SQLStore {
	return &SQLStore{db: db}
}

func (s *SQLStore) ListTenant(ctx context.Context, limit, offset int) ([]Tenant, error) {
	out := []Tenant{}
	err := s.db.SelectContext(ctx, &out, s.db.Rebind("SELECT \"id\", \"name\", \"slug\", \"domain\", \"status\", \"created_at\" FROM \"tenants\" ORDER BY \"id\" LIMIT ? OFFSET ?"), limit, offset)
	return out, err
}

func (s *SQLStore) CountTenant(ctx context.Context) (int, error) {
	var n int
	err := s.db.GetContext(ctx, &n, s.db.Rebind("SELECT COUNT(*) FROM \"tenants\""))
	return n, err
}

func (s *SQLStore) GetTenant(ctx context.Context, iD int64) (Tenant, error) {
	var v Tenant
	err := s.db.GetContext(ctx, &v, s.db.Rebind("SELECT \"id\", \"name\", \"slug\", \"domain\", \"status\", \"created_at\" FROM \"tenants\" WHERE \"id\" = ?"), iD)
	if errors.Is(err, sql.ErrNoRows) {
		return v, ErrNotFound
	}
	return v, err
}

func (s *SQLStore) CreateTenant(ctx context.Context, v *Tenant) error {
	return s.db.QueryRowxContext(ctx, s.db.Rebind("INSERT INTO \"tenants\" (\"name\", \"slug\", \"domain\", \"status\", \"created_at\") VALUES (?, ?, ?, ?, ?) RETURNING \"id\""), v.Name, v.Slug, v.Domain, v.Status, v.CreatedAt).Scan(&v.ID)
}

func (s *SQLStore) UpdateTenant(ctx context.Context, v *Tenant) error {
	if _, err := s.GetTenant(ctx, v.ID); err != nil {
		return err
	}
	_, err := s.db.ExecContext(ctx, s.db.Rebind("UPDATE \"tenants\" SET \"name\" = ?, \"slug\" = ?, \"domain\" = ?, \"status\" = ?, \"created_at\" = ? WHERE \"id\" = ?"), v.Name, v.Slug, v.Domain, v.Status, v.CreatedAt, v.ID)
	return err
}

func (s *SQLStore) GetTenantBySlug(ctx context.Context, slug string) (Tenant, error) {
	var v Tenant
	err := s.db.GetContext(ctx, &v, s.db.Rebind("SELECT \"id\", \"name\", \"slug\", \"domain\", \"status\", \"created_at\" FROM \"tenants\" WHERE \"slug\" = ? ORDER BY \"id\" LIMIT 1"), slug)
	if errors.Is(err, sql.ErrNoRows) {
		return v, ErrNotFound
	}
	return v, err
}

func (s *SQLStore) GetTenantByDomain(ctx context.Context, domain string) (Tenant, error) {
	var v Tenant
	err := s.db.GetContext(ctx, &v, s.db.Rebind("SELECT \"id\", \"name\", \"slug\", \"domain\", \"status\", \"created_at\" FROM \"tenants\" WHERE \"domain\" = ? ORDER BY \"id\" LIMIT 1"), domain)
	if errors.Is(err, sql.ErrNoRows) {
		return v, ErrNotFound
	}
	return v, err
}

// MemStore bewaart in het geheugen; voor tests en voor draaien zonder database.
type MemStore struct {
	mu     sync.Mutex
	seq    int64
	tenant map[int64]Tenant
}

// NewMemStore maakt een lege MemStore.
func NewMemStore() *MemStore {
	return &MemStore{
		tenant: map[int64]Tenant{},
	}
}

// checkTenantLen weigert te lange tekst, net als de database (VARCHAR-lengte uit spec.yaml).
func checkTenantLen(v *Tenant) error {
	if n := utf8.RuneCountInString(v.Name); n > 100 {
		return fmt.Errorf("Error 1406 (22001): Data too long for column 'name' (%d characters, column allows 100)", n)
	}
	if n := utf8.RuneCountInString(v.Slug); n > 63 {
		return fmt.Errorf("Error 1406 (22001): Data too long for column 'slug' (%d characters, column allows 63)", n)
	}
	if n := utf8.RuneCountInString(v.Domain); n > 255 {
		return fmt.Errorf("Error 1406 (22001): Data too long for column 'domain' (%d characters, column allows 255)", n)
	}
	if n := utf8.RuneCountInString(v.Status); n > 20 {
		return fmt.Errorf("Error 1406 (22001): Data too long for column 'status' (%d characters, column allows 20)", n)
	}
	return nil
}

func (m *MemStore) ListTenant(ctx context.Context, limit, offset int) ([]Tenant, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	all := m.sortedTenant()
	out := []Tenant{}
	for i := offset; i < len(all) && len(out) < limit; i++ {
		out = append(out, all[i])
	}
	return out, nil
}

func (m *MemStore) CountTenant(ctx context.Context) (int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(m.tenant), nil
}

func (m *MemStore) GetTenant(ctx context.Context, iD int64) (Tenant, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	v, ok := m.tenant[iD]
	if !ok {
		return Tenant{}, ErrNotFound
	}
	return v, nil
}

func (m *MemStore) CreateTenant(ctx context.Context, v *Tenant) error {
	if err := checkTenantLen(v); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.seq++
	v.ID = m.seq
	m.tenant[v.ID] = *v
	return nil
}

func (m *MemStore) UpdateTenant(ctx context.Context, v *Tenant) error {
	if err := checkTenantLen(v); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.tenant[v.ID]; !ok {
		return ErrNotFound
	}
	m.tenant[v.ID] = *v
	return nil
}

func (m *MemStore) GetTenantBySlug(ctx context.Context, slug string) (Tenant, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, v := range m.sortedTenantBy(func(a, b Tenant) bool { return a.ID < b.ID }) {
		if v.Slug == slug {
			return v, nil
		}
	}
	return Tenant{}, ErrNotFound
}

func (m *MemStore) GetTenantByDomain(ctx context.Context, domain string) (Tenant, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, v := range m.sortedTenantBy(func(a, b Tenant) bool { return a.ID < b.ID }) {
		if v.Domain == domain {
			return v, nil
		}
	}
	return Tenant{}, ErrNotFound
}

func (m *MemStore) sortedTenant() []Tenant {
	return m.sortedTenantBy(func(a, b Tenant) bool { return a.ID < b.ID })
}

func (m *MemStore) sortedTenantBy(less func(a, b Tenant) bool) []Tenant {
	out := make([]Tenant, 0, len(m.tenant))
	for _, v := range m.tenant {
		out = append(out, v)
	}
	sort.SliceStable(out, func(i, j int) bool { return less(out[i], out[j]) })
	return out
}

var (
	_ Store = (*SQLStore)(nil)
	_ Store = (*MemStore)(nil)
)
