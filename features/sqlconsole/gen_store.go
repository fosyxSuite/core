// Code gegenereerd door DevTeam2 uit spec.yaml. NIET MET DE HAND WIJZIGEN: pas de spec aan.

package sqlconsole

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
	CreateConsoleHistory(ctx context.Context, v *ConsoleHistory) error
	ListHistoryByUserCluster(ctx context.Context, tenantID int64, userID int64, clusterID int64) ([]ConsoleHistory, error)
}

// SQLStore bewaart in PostgreSQL via sqlx.
type SQLStore struct {
	db *sqlx.DB
}

// NewSQLStore maakt een SQLStore.
func NewSQLStore(db *sqlx.DB) *SQLStore {
	return &SQLStore{db: db}
}

func (s *SQLStore) CreateConsoleHistory(ctx context.Context, v *ConsoleHistory) error {
	return s.db.QueryRowxContext(ctx, s.db.Rebind("INSERT INTO \"sqlconsole_history\" (\"tenant_id\", \"user_id\", \"cluster_id\", \"database_name\", \"db_user\", \"sql_text\", \"status\", \"row_count\", \"duration_ms\", \"created_at\") VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?) RETURNING \"id\""), v.TenantID, v.UserID, v.ClusterID, v.Database, v.DBUser, v.SQLText, v.Status, v.Rows, v.DurationMS, v.CreatedAt).Scan(&v.ID)
}

func (s *SQLStore) ListHistoryByUserCluster(ctx context.Context, tenantID int64, userID int64, clusterID int64) ([]ConsoleHistory, error) {
	out := []ConsoleHistory{}
	err := s.db.SelectContext(ctx, &out, s.db.Rebind("SELECT \"id\", \"tenant_id\", \"user_id\", \"cluster_id\", \"database_name\", \"db_user\", \"sql_text\", \"status\", \"row_count\", \"duration_ms\", \"created_at\" FROM \"sqlconsole_history\" WHERE \"tenant_id\" = ? AND \"user_id\" = ? AND \"cluster_id\" = ? ORDER BY \"id\""), tenantID, userID, clusterID)
	return out, err
}

// MemStore bewaart in het geheugen; voor tests en voor draaien zonder database.
type MemStore struct {
	mu             sync.Mutex
	seq            int64
	consoleHistory map[int64]ConsoleHistory
}

// NewMemStore maakt een lege MemStore.
func NewMemStore() *MemStore {
	return &MemStore{
		consoleHistory: map[int64]ConsoleHistory{},
	}
}

// checkConsoleHistoryLen weigert te lange tekst, net als de database (VARCHAR-lengte uit spec.yaml).
func checkConsoleHistoryLen(v *ConsoleHistory) error {
	if n := utf8.RuneCountInString(v.Database); n > 63 {
		return fmt.Errorf("Error 1406 (22001): Data too long for column 'database_name' (%d characters, column allows 63)", n)
	}
	if n := utf8.RuneCountInString(v.DBUser); n > 63 {
		return fmt.Errorf("Error 1406 (22001): Data too long for column 'db_user' (%d characters, column allows 63)", n)
	}
	if n := utf8.RuneCountInString(v.Status); n > 10 {
		return fmt.Errorf("Error 1406 (22001): Data too long for column 'status' (%d characters, column allows 10)", n)
	}
	return nil
}

func (m *MemStore) CreateConsoleHistory(ctx context.Context, v *ConsoleHistory) error {
	if err := checkConsoleHistoryLen(v); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.seq++
	v.ID = m.seq
	m.consoleHistory[v.ID] = *v
	return nil
}

func (m *MemStore) ListHistoryByUserCluster(ctx context.Context, tenantID int64, userID int64, clusterID int64) ([]ConsoleHistory, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := []ConsoleHistory{}
	for _, v := range m.sortedConsoleHistoryBy(func(a, b ConsoleHistory) bool { return a.ID < b.ID }) {
		if v.TenantID == tenantID && v.UserID == userID && v.ClusterID == clusterID {
			out = append(out, v)
		}
	}
	return out, nil
}

func (m *MemStore) sortedConsoleHistory() []ConsoleHistory {
	return m.sortedConsoleHistoryBy(func(a, b ConsoleHistory) bool { return a.ID < b.ID })
}

func (m *MemStore) sortedConsoleHistoryBy(less func(a, b ConsoleHistory) bool) []ConsoleHistory {
	out := make([]ConsoleHistory, 0, len(m.consoleHistory))
	for _, v := range m.consoleHistory {
		out = append(out, v)
	}
	sort.SliceStable(out, func(i, j int) bool { return less(out[i], out[j]) })
	return out
}

var (
	_ Store = (*SQLStore)(nil)
	_ Store = (*MemStore)(nil)
)
