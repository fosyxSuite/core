// Code gegenereerd door DevTeam2 uit spec.yaml. NIET MET DE HAND WIJZIGEN: pas de spec aan.

package modules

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
	ListInstalledModule(ctx context.Context, limit, offset int) ([]InstalledModule, error)
	CountInstalledModule(ctx context.Context) (int, error)
	CreateInstalledModule(ctx context.Context, v *InstalledModule) error
	DeleteInstalledModule(ctx context.Context, iD int64) error
	GetInstalledModuleByName(ctx context.Context, name string) (InstalledModule, error)
}

// SQLStore bewaart in PostgreSQL via sqlx.
type SQLStore struct {
	db *sqlx.DB
}

// NewSQLStore maakt een SQLStore.
func NewSQLStore(db *sqlx.DB) *SQLStore {
	return &SQLStore{db: db}
}

func (s *SQLStore) ListInstalledModule(ctx context.Context, limit, offset int) ([]InstalledModule, error) {
	out := []InstalledModule{}
	err := s.db.SelectContext(ctx, &out, s.db.Rebind("SELECT \"id\", \"name\", \"version\", \"installed_at\" FROM \"installed_modules\" ORDER BY \"id\" LIMIT ? OFFSET ?"), limit, offset)
	return out, err
}

func (s *SQLStore) CountInstalledModule(ctx context.Context) (int, error) {
	var n int
	err := s.db.GetContext(ctx, &n, s.db.Rebind("SELECT COUNT(*) FROM \"installed_modules\""))
	return n, err
}

func (s *SQLStore) CreateInstalledModule(ctx context.Context, v *InstalledModule) error {
	return s.db.QueryRowxContext(ctx, s.db.Rebind("INSERT INTO \"installed_modules\" (\"name\", \"version\", \"installed_at\") VALUES (?, ?, ?) RETURNING \"id\""), v.Name, v.Version, v.InstalledAt).Scan(&v.ID)
}

func (s *SQLStore) DeleteInstalledModule(ctx context.Context, iD int64) error {
	res, err := s.db.ExecContext(ctx, s.db.Rebind("DELETE FROM \"installed_modules\" WHERE \"id\" = ?"), iD)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *SQLStore) GetInstalledModuleByName(ctx context.Context, name string) (InstalledModule, error) {
	var v InstalledModule
	err := s.db.GetContext(ctx, &v, s.db.Rebind("SELECT \"id\", \"name\", \"version\", \"installed_at\" FROM \"installed_modules\" WHERE \"name\" = ? ORDER BY \"id\" LIMIT 1"), name)
	if errors.Is(err, sql.ErrNoRows) {
		return v, ErrNotFound
	}
	return v, err
}

// MemStore bewaart in het geheugen; voor tests en voor draaien zonder database.
type MemStore struct {
	mu              sync.Mutex
	seq             int64
	installedModule map[int64]InstalledModule
}

// NewMemStore maakt een lege MemStore.
func NewMemStore() *MemStore {
	return &MemStore{
		installedModule: map[int64]InstalledModule{},
	}
}

// checkInstalledModuleLen weigert te lange tekst, net als de database (VARCHAR-lengte uit spec.yaml).
func checkInstalledModuleLen(v *InstalledModule) error {
	if n := utf8.RuneCountInString(v.Name); n > 100 {
		return fmt.Errorf("Error 1406 (22001): Data too long for column 'name' (%d characters, column allows 100)", n)
	}
	if n := utf8.RuneCountInString(v.Version); n > 50 {
		return fmt.Errorf("Error 1406 (22001): Data too long for column 'version' (%d characters, column allows 50)", n)
	}
	return nil
}

func (m *MemStore) ListInstalledModule(ctx context.Context, limit, offset int) ([]InstalledModule, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	all := m.sortedInstalledModule()
	out := []InstalledModule{}
	for i := offset; i < len(all) && len(out) < limit; i++ {
		out = append(out, all[i])
	}
	return out, nil
}

func (m *MemStore) CountInstalledModule(ctx context.Context) (int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(m.installedModule), nil
}

func (m *MemStore) CreateInstalledModule(ctx context.Context, v *InstalledModule) error {
	if err := checkInstalledModuleLen(v); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.seq++
	v.ID = m.seq
	m.installedModule[v.ID] = *v
	return nil
}

func (m *MemStore) DeleteInstalledModule(ctx context.Context, iD int64) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.installedModule[iD]; !ok {
		return ErrNotFound
	}
	delete(m.installedModule, iD)
	return nil
}

func (m *MemStore) GetInstalledModuleByName(ctx context.Context, name string) (InstalledModule, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, v := range m.sortedInstalledModuleBy(func(a, b InstalledModule) bool { return a.ID < b.ID }) {
		if v.Name == name {
			return v, nil
		}
	}
	return InstalledModule{}, ErrNotFound
}

func (m *MemStore) sortedInstalledModule() []InstalledModule {
	return m.sortedInstalledModuleBy(func(a, b InstalledModule) bool { return a.ID < b.ID })
}

func (m *MemStore) sortedInstalledModuleBy(less func(a, b InstalledModule) bool) []InstalledModule {
	out := make([]InstalledModule, 0, len(m.installedModule))
	for _, v := range m.installedModule {
		out = append(out, v)
	}
	sort.SliceStable(out, func(i, j int) bool { return less(out[i], out[j]) })
	return out
}

var (
	_ Store = (*SQLStore)(nil)
	_ Store = (*MemStore)(nil)
)
