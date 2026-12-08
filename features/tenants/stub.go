package tenants

import (
	"context"
	"sync"
	"time"
)

// StubStore is an in‑memory implementation of the tenants.Store interface.
// It is used only for unit tests and contains no persistence logic.
type StubStore struct {
	mu      sync.Mutex
	tenants map[int64]*Tenant
	nextID  int64
}

// NewStubStore creates a new empty StubStore.
func NewStubStore() *StubStore {
	return &StubStore{
		tenants: make(map[int64]*Tenant),
		nextID:  1,
	}
}

// CreateTenant stores a new tenant and assigns it an ID.
func (s *StubStore) CreateTenant(ctx context.Context, t *Tenant) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	t.ID = s.nextID
	s.nextID++
	t.CreatedAt = time.Now()
	s.tenants[t.ID] = t
	return nil
}

// GetTenant retrieves a tenant by its ID.
func (s *StubStore) GetTenant(ctx context.Context, id int64) (*Tenant, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	t, ok := s.tenants[id]
	if !ok {
		return nil, ErrNotFound
	}
	return t, nil
}

// ListTenant returns a paginated list of tenants.
func (s *StubStore) ListTenant(ctx context.Context, limit, offset int) ([]*Tenant, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	items := make([]*Tenant, 0, len(s.tenants))
	for _, t := range s.tenants {
		items = append(items, t)
	}
	if offset > len(items) {
		return []*Tenant{}, nil
	}
	end := offset + limit
	if end > len(items) {
		end = len(items)
	}
	return items[offset:end], nil
}

// UpdateTenant updates an existing tenant.
func (s *StubStore) UpdateTenant(ctx context.Context, t *Tenant) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.tenants[t.ID]; !ok {
		return ErrNotFound
	}
	s.tenants[t.ID] = t
	return nil
}

// DeleteTenant removes a tenant from the store.
func (s *StubStore) DeleteTenant(ctx context.Context, id int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.tenants[id]; !ok {
		return ErrNotFound
	}
	delete(s.tenants, id)
	return nil
}

// GetTenantBySlug finds a tenant by its slug.
func (s *StubStore) GetTenantBySlug(ctx context.Context, slug string) (*Tenant, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, t := range s.tenants {
		if t.Slug == slug {
			return t, nil
		}
	}
	return nil, ErrNotFound
}

// GetTenantByDomain finds a tenant by its domain.
func (s *StubStore) GetTenantByDomain(ctx context.Context, domain string) (*Tenant, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, t := range s.tenants {
		if t.Domain == domain {
			return t, nil
		}
	}
	return nil, ErrNotFound
}
