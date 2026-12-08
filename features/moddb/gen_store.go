// Code gegenereerd door DevTeam2 uit spec.yaml. NIET MET DE HAND WIJZIGEN: pas de spec aan.

package moddb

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
	GetModuleDatabase(ctx context.Context, iD int64) (ModuleDatabase, error)
	CreateModuleDatabase(ctx context.Context, v *ModuleDatabase) error
	UpdateModuleDatabase(ctx context.Context, v *ModuleDatabase) error
	DeleteModuleDatabase(ctx context.Context, iD int64) error
	GetModuleDatabaseByModule(ctx context.Context, module string) (ModuleDatabase, error)
}

// SQLStore bewaart in PostgreSQL via sqlx.
type SQLStore struct {
	db *sqlx.DB
}

// NewSQLStore maakt een SQLStore.
func NewSQLStore(db *sqlx.DB) *SQLStore {
	return &SQLStore{db: db}
}

func (s *SQLStore) GetModuleDatabase(ctx context.Context, iD int64) (ModuleDatabase, error) {
	var v ModuleDatabase
	err := s.db.GetContext(ctx, &v, s.db.Rebind("SELECT \"id\", \"module\", \"db_name\", \"role_name\", \"status\", \"fresh\", \"created_at\", \"updated_at\" FROM \"moddb_databases\" WHERE \"id\" = ?"), iD)
	if errors.Is(err, sql.ErrNoRows) {
		return v, ErrNotFound
	}
	return v, err
}

func (s *SQLStore) CreateModuleDatabase(ctx context.Context, v *ModuleDatabase) error {
	return s.db.QueryRowxContext(ctx, s.db.Rebind("INSERT INTO \"moddb_databases\" (\"module\", \"db_name\", \"role_name\", \"status\", \"fresh\", \"created_at\", \"updated_at\") VALUES (?, ?, ?, ?, ?, ?, ?) RETURNING \"id\""), v.Module, v.DBName, v.RoleName, v.Status, v.Fresh, v.CreatedAt, v.UpdatedAt).Scan(&v.ID)
}

func (s *SQLStore) UpdateModuleDatabase(ctx context.Context, v *ModuleDatabase) error {
	if _, err := s.GetModuleDatabase(ctx, v.ID); err != nil {
		return err
	}
	_, err := s.db.ExecContext(ctx, s.db.Rebind("UPDATE \"moddb_databases\" SET \"module\" = ?, \"db_name\" = ?, \"role_name\" = ?, \"status\" = ?, \"fresh\" = ?, \"created_at\" = ?, \"updated_at\" = ? WHERE \"id\" = ?"), v.Module, v.DBName, v.RoleName, v.Status, v.Fresh, v.CreatedAt, v.UpdatedAt, v.ID)
	return err
}

func (s *SQLStore) DeleteModuleDatabase(ctx context.Context, iD int64) error {
	res, err := s.db.ExecContext(ctx, s.db.Rebind("DELETE FROM \"moddb_databases\" WHERE \"id\" = ?"), iD)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *SQLStore) GetModuleDatabaseByModule(ctx context.Context, module string) (ModuleDatabase, error) {
	var v ModuleDatabase
	err := s.db.GetContext(ctx, &v, s.db.Rebind("SELECT \"id\", \"module\", \"db_name\", \"role_name\", \"status\", \"fresh\", \"created_at\", \"updated_at\" FROM \"moddb_databases\" WHERE \"module\" = ? ORDER BY \"id\" LIMIT 1"), module)
	if errors.Is(err, sql.ErrNoRows) {
		return v, ErrNotFound
	}
	return v, err
}

// MemStore bewaart in het geheugen; voor tests en voor draaien zonder database.
type MemStore struct {
	mu             sync.Mutex
	seq            int64
	moduleDatabase map[int64]ModuleDatabase
}

// NewMemStore maakt een lege MemStore.
func NewMemStore() *MemStore {
	return &MemStore{
		moduleDatabase: map[int64]ModuleDatabase{},
	}
}

// checkModuleDatabaseLen weigert te lange tekst, net als de database (VARCHAR-lengte uit spec.yaml).
func checkModuleDatabaseLen(v *ModuleDatabase) error {
	if n := utf8.RuneCountInString(v.Module); n > 100 {
		return fmt.Errorf("Error 1406 (22001): Data too long for column 'module' (%d characters, column allows 100)", n)
	}
	if n := utf8.RuneCountInString(v.DBName); n > 63 {
		return fmt.Errorf("Error 1406 (22001): Data too long for column 'db_name' (%d characters, column allows 63)", n)
	}
	if n := utf8.RuneCountInString(v.RoleName); n > 63 {
		return fmt.Errorf("Error 1406 (22001): Data too long for column 'role_name' (%d characters, column allows 63)", n)
	}
	if n := utf8.RuneCountInString(v.Status); n > 20 {
		return fmt.Errorf("Error 1406 (22001): Data too long for column 'status' (%d characters, column allows 20)", n)
	}
	return nil
}

func (m *MemStore) GetModuleDatabase(ctx context.Context, iD int64) (ModuleDatabase, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	v, ok := m.moduleDatabase[iD]
	if !ok {
		return ModuleDatabase{}, ErrNotFound
	}
	return v, nil
}

func (m *MemStore) CreateModuleDatabase(ctx context.Context, v *ModuleDatabase) error {
	if err := checkModuleDatabaseLen(v); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.seq++
	v.ID = m.seq
	m.moduleDatabase[v.ID] = *v
	return nil
}

func (m *MemStore) UpdateModuleDatabase(ctx context.Context, v *ModuleDatabase) error {
	if err := checkModuleDatabaseLen(v); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.moduleDatabase[v.ID]; !ok {
		return ErrNotFound
	}
	m.moduleDatabase[v.ID] = *v
	return nil
}

func (m *MemStore) DeleteModuleDatabase(ctx context.Context, iD int64) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.moduleDatabase[iD]; !ok {
		return ErrNotFound
	}
	delete(m.moduleDatabase, iD)
	return nil
}

func (m *MemStore) GetModuleDatabaseByModule(ctx context.Context, module string) (ModuleDatabase, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, v := range m.sortedModuleDatabaseBy(func(a, b ModuleDatabase) bool { return a.ID < b.ID }) {
		if v.Module == module {
			return v, nil
		}
	}
	return ModuleDatabase{}, ErrNotFound
}

func (m *MemStore) sortedModuleDatabase() []ModuleDatabase {
	return m.sortedModuleDatabaseBy(func(a, b ModuleDatabase) bool { return a.ID < b.ID })
}

func (m *MemStore) sortedModuleDatabaseBy(less func(a, b ModuleDatabase) bool) []ModuleDatabase {
	out := make([]ModuleDatabase, 0, len(m.moduleDatabase))
	for _, v := range m.moduleDatabase {
		out = append(out, v)
	}
	sort.SliceStable(out, func(i, j int) bool { return less(out[i], out[j]) })
	return out
}

var (
	_ Store = (*SQLStore)(nil)
	_ Store = (*MemStore)(nil)
)
