// Code gegenereerd door DevTeam2 uit spec.yaml. NIET MET DE HAND WIJZIGEN: pas de spec aan.

package monitoring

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
	ListAppState(ctx context.Context, limit, offset int) ([]AppState, error)
	CountAppState(ctx context.Context) (int, error)
	GetAppState(ctx context.Context, iD int64) (AppState, error)
	CreateAppState(ctx context.Context, v *AppState) error
	UpdateAppState(ctx context.Context, v *AppState) error
	GetAppStateByHostApp(ctx context.Context, hostID int64, app string) (AppState, error)
}

// SQLStore bewaart in PostgreSQL via sqlx.
type SQLStore struct {
	db *sqlx.DB
}

// NewSQLStore maakt een SQLStore.
func NewSQLStore(db *sqlx.DB) *SQLStore {
	return &SQLStore{db: db}
}

func (s *SQLStore) ListAppState(ctx context.Context, limit, offset int) ([]AppState, error) {
	out := []AppState{}
	err := s.db.SelectContext(ctx, &out, s.db.Rebind("SELECT \"id\", \"host_id\", \"app\", \"healthy\", \"updated_at\" FROM \"monitoring_states\" ORDER BY \"id\" LIMIT ? OFFSET ?"), limit, offset)
	return out, err
}

func (s *SQLStore) CountAppState(ctx context.Context) (int, error) {
	var n int
	err := s.db.GetContext(ctx, &n, s.db.Rebind("SELECT COUNT(*) FROM \"monitoring_states\""))
	return n, err
}

func (s *SQLStore) GetAppState(ctx context.Context, iD int64) (AppState, error) {
	var v AppState
	err := s.db.GetContext(ctx, &v, s.db.Rebind("SELECT \"id\", \"host_id\", \"app\", \"healthy\", \"updated_at\" FROM \"monitoring_states\" WHERE \"id\" = ?"), iD)
	if errors.Is(err, sql.ErrNoRows) {
		return v, ErrNotFound
	}
	return v, err
}

func (s *SQLStore) CreateAppState(ctx context.Context, v *AppState) error {
	return s.db.QueryRowxContext(ctx, s.db.Rebind("INSERT INTO \"monitoring_states\" (\"host_id\", \"app\", \"healthy\", \"updated_at\") VALUES (?, ?, ?, ?) RETURNING \"id\""), v.HostID, v.App, v.Healthy, v.UpdatedAt).Scan(&v.ID)
}

func (s *SQLStore) UpdateAppState(ctx context.Context, v *AppState) error {
	if _, err := s.GetAppState(ctx, v.ID); err != nil {
		return err
	}
	_, err := s.db.ExecContext(ctx, s.db.Rebind("UPDATE \"monitoring_states\" SET \"host_id\" = ?, \"app\" = ?, \"healthy\" = ?, \"updated_at\" = ? WHERE \"id\" = ?"), v.HostID, v.App, v.Healthy, v.UpdatedAt, v.ID)
	return err
}

func (s *SQLStore) GetAppStateByHostApp(ctx context.Context, hostID int64, app string) (AppState, error) {
	var v AppState
	err := s.db.GetContext(ctx, &v, s.db.Rebind("SELECT \"id\", \"host_id\", \"app\", \"healthy\", \"updated_at\" FROM \"monitoring_states\" WHERE \"host_id\" = ? AND \"app\" = ? ORDER BY \"id\" LIMIT 1"), hostID, app)
	if errors.Is(err, sql.ErrNoRows) {
		return v, ErrNotFound
	}
	return v, err
}

// MemStore bewaart in het geheugen; voor tests en voor draaien zonder database.
type MemStore struct {
	mu       sync.Mutex
	seq      int64
	appState map[int64]AppState
}

// NewMemStore maakt een lege MemStore.
func NewMemStore() *MemStore {
	return &MemStore{
		appState: map[int64]AppState{},
	}
}

// checkAppStateLen weigert te lange tekst, net als de database (VARCHAR-lengte uit spec.yaml).
func checkAppStateLen(v *AppState) error {
	if n := utf8.RuneCountInString(v.App); n > 100 {
		return fmt.Errorf("Error 1406 (22001): Data too long for column 'app' (%d characters, column allows 100)", n)
	}
	return nil
}

func (m *MemStore) ListAppState(ctx context.Context, limit, offset int) ([]AppState, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	all := m.sortedAppState()
	out := []AppState{}
	for i := offset; i < len(all) && len(out) < limit; i++ {
		out = append(out, all[i])
	}
	return out, nil
}

func (m *MemStore) CountAppState(ctx context.Context) (int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(m.appState), nil
}

func (m *MemStore) GetAppState(ctx context.Context, iD int64) (AppState, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	v, ok := m.appState[iD]
	if !ok {
		return AppState{}, ErrNotFound
	}
	return v, nil
}

func (m *MemStore) CreateAppState(ctx context.Context, v *AppState) error {
	if err := checkAppStateLen(v); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.seq++
	v.ID = m.seq
	m.appState[v.ID] = *v
	return nil
}

func (m *MemStore) UpdateAppState(ctx context.Context, v *AppState) error {
	if err := checkAppStateLen(v); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.appState[v.ID]; !ok {
		return ErrNotFound
	}
	m.appState[v.ID] = *v
	return nil
}

func (m *MemStore) GetAppStateByHostApp(ctx context.Context, hostID int64, app string) (AppState, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, v := range m.sortedAppStateBy(func(a, b AppState) bool { return a.ID < b.ID }) {
		if v.HostID == hostID && v.App == app {
			return v, nil
		}
	}
	return AppState{}, ErrNotFound
}

func (m *MemStore) sortedAppState() []AppState {
	return m.sortedAppStateBy(func(a, b AppState) bool { return a.ID < b.ID })
}

func (m *MemStore) sortedAppStateBy(less func(a, b AppState) bool) []AppState {
	out := make([]AppState, 0, len(m.appState))
	for _, v := range m.appState {
		out = append(out, v)
	}
	sort.SliceStable(out, func(i, j int) bool { return less(out[i], out[j]) })
	return out
}

var (
	_ Store = (*SQLStore)(nil)
	_ Store = (*MemStore)(nil)
)
