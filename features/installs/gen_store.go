// Code gegenereerd door DevTeam2 uit spec.yaml. NIET MET DE HAND WIJZIGEN: pas de spec aan.

package installs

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
	GetInstallation(ctx context.Context, iD int64) (Installation, error)
	CreateInstallation(ctx context.Context, v *Installation) error
	UpdateInstallation(ctx context.Context, v *Installation) error
	ListInstallationsByModule(ctx context.Context, module string) ([]Installation, error)
}

// SQLStore bewaart in PostgreSQL via sqlx.
type SQLStore struct {
	db *sqlx.DB
}

// NewSQLStore maakt een SQLStore.
func NewSQLStore(db *sqlx.DB) *SQLStore {
	return &SQLStore{db: db}
}

func (s *SQLStore) GetInstallation(ctx context.Context, iD int64) (Installation, error) {
	var v Installation
	err := s.db.GetContext(ctx, &v, s.db.Rebind("SELECT \"id\", \"module\", \"version\", \"host_id\", \"status\", \"step\", \"progress\", \"vmid\", \"row_created\", \"log_json\", \"created_at\", \"updated_at\" FROM \"installations\" WHERE \"id\" = ?"), iD)
	if errors.Is(err, sql.ErrNoRows) {
		return v, ErrNotFound
	}
	return v, err
}

func (s *SQLStore) CreateInstallation(ctx context.Context, v *Installation) error {
	return s.db.QueryRowxContext(ctx, s.db.Rebind("INSERT INTO \"installations\" (\"module\", \"version\", \"host_id\", \"status\", \"step\", \"progress\", \"vmid\", \"row_created\", \"log_json\", \"created_at\", \"updated_at\") VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?) RETURNING \"id\""), v.Module, v.Version, v.HostID, v.Status, v.Step, v.Progress, v.VMID, v.RowCreated, v.LogJSON, v.CreatedAt, v.UpdatedAt).Scan(&v.ID)
}

func (s *SQLStore) UpdateInstallation(ctx context.Context, v *Installation) error {
	if _, err := s.GetInstallation(ctx, v.ID); err != nil {
		return err
	}
	_, err := s.db.ExecContext(ctx, s.db.Rebind("UPDATE \"installations\" SET \"module\" = ?, \"version\" = ?, \"host_id\" = ?, \"status\" = ?, \"step\" = ?, \"progress\" = ?, \"vmid\" = ?, \"row_created\" = ?, \"log_json\" = ?, \"created_at\" = ?, \"updated_at\" = ? WHERE \"id\" = ?"), v.Module, v.Version, v.HostID, v.Status, v.Step, v.Progress, v.VMID, v.RowCreated, v.LogJSON, v.CreatedAt, v.UpdatedAt, v.ID)
	return err
}

func (s *SQLStore) ListInstallationsByModule(ctx context.Context, module string) ([]Installation, error) {
	out := []Installation{}
	err := s.db.SelectContext(ctx, &out, s.db.Rebind("SELECT \"id\", \"module\", \"version\", \"host_id\", \"status\", \"step\", \"progress\", \"vmid\", \"row_created\", \"log_json\", \"created_at\", \"updated_at\" FROM \"installations\" WHERE \"module\" = ? ORDER BY \"id\""), module)
	return out, err
}

// MemStore bewaart in het geheugen; voor tests en voor draaien zonder database.
type MemStore struct {
	mu           sync.Mutex
	seq          int64
	installation map[int64]Installation
}

// NewMemStore maakt een lege MemStore.
func NewMemStore() *MemStore {
	return &MemStore{
		installation: map[int64]Installation{},
	}
}

// checkInstallationLen weigert te lange tekst, net als de database (VARCHAR-lengte uit spec.yaml).
func checkInstallationLen(v *Installation) error {
	if n := utf8.RuneCountInString(v.Module); n > 100 {
		return fmt.Errorf("Error 1406 (22001): Data too long for column 'module' (%d characters, column allows 100)", n)
	}
	if n := utf8.RuneCountInString(v.Version); n > 50 {
		return fmt.Errorf("Error 1406 (22001): Data too long for column 'version' (%d characters, column allows 50)", n)
	}
	if n := utf8.RuneCountInString(v.Status); n > 20 {
		return fmt.Errorf("Error 1406 (22001): Data too long for column 'status' (%d characters, column allows 20)", n)
	}
	if n := utf8.RuneCountInString(v.Step); n > 40 {
		return fmt.Errorf("Error 1406 (22001): Data too long for column 'step' (%d characters, column allows 40)", n)
	}
	return nil
}

func (m *MemStore) GetInstallation(ctx context.Context, iD int64) (Installation, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	v, ok := m.installation[iD]
	if !ok {
		return Installation{}, ErrNotFound
	}
	return v, nil
}

func (m *MemStore) CreateInstallation(ctx context.Context, v *Installation) error {
	if err := checkInstallationLen(v); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.seq++
	v.ID = m.seq
	m.installation[v.ID] = *v
	return nil
}

func (m *MemStore) UpdateInstallation(ctx context.Context, v *Installation) error {
	if err := checkInstallationLen(v); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.installation[v.ID]; !ok {
		return ErrNotFound
	}
	m.installation[v.ID] = *v
	return nil
}

func (m *MemStore) ListInstallationsByModule(ctx context.Context, module string) ([]Installation, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := []Installation{}
	for _, v := range m.sortedInstallationBy(func(a, b Installation) bool { return a.ID < b.ID }) {
		if v.Module == module {
			out = append(out, v)
		}
	}
	return out, nil
}

func (m *MemStore) sortedInstallation() []Installation {
	return m.sortedInstallationBy(func(a, b Installation) bool { return a.ID < b.ID })
}

func (m *MemStore) sortedInstallationBy(less func(a, b Installation) bool) []Installation {
	out := make([]Installation, 0, len(m.installation))
	for _, v := range m.installation {
		out = append(out, v)
	}
	sort.SliceStable(out, func(i, j int) bool { return less(out[i], out[j]) })
	return out
}

var (
	_ Store = (*SQLStore)(nil)
	_ Store = (*MemStore)(nil)
)
