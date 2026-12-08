// Code gegenereerd door DevTeam2 uit spec.yaml. NIET MET DE HAND WIJZIGEN: pas de spec aan.

package hosts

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
	ListHost(ctx context.Context, limit, offset int) ([]Host, error)
	CountHost(ctx context.Context) (int, error)
	GetHost(ctx context.Context, iD int64) (Host, error)
	CreateHost(ctx context.Context, v *Host) error
	UpdateHost(ctx context.Context, v *Host) error
	DeleteHost(ctx context.Context, iD int64) error
}

// SQLStore bewaart in PostgreSQL via sqlx.
type SQLStore struct {
	db *sqlx.DB
}

// NewSQLStore maakt een SQLStore.
func NewSQLStore(db *sqlx.DB) *SQLStore {
	return &SQLStore{db: db}
}

func (s *SQLStore) ListHost(ctx context.Context, limit, offset int) ([]Host, error) {
	out := []Host{}
	err := s.db.SelectContext(ctx, &out, s.db.Rebind("SELECT \"id\", \"naam\", \"label\", \"node\", \"adres\", \"token_id\", \"token_secret_enc\", \"status\", \"snapshot\", \"zelfondertekend\", \"last_seen_at\", \"created_at\" FROM \"hosts\" ORDER BY \"id\" LIMIT ? OFFSET ?"), limit, offset)
	return out, err
}

func (s *SQLStore) CountHost(ctx context.Context) (int, error) {
	var n int
	err := s.db.GetContext(ctx, &n, s.db.Rebind("SELECT COUNT(*) FROM \"hosts\""))
	return n, err
}

func (s *SQLStore) GetHost(ctx context.Context, iD int64) (Host, error) {
	var v Host
	err := s.db.GetContext(ctx, &v, s.db.Rebind("SELECT \"id\", \"naam\", \"label\", \"node\", \"adres\", \"token_id\", \"token_secret_enc\", \"status\", \"snapshot\", \"zelfondertekend\", \"last_seen_at\", \"created_at\" FROM \"hosts\" WHERE \"id\" = ?"), iD)
	if errors.Is(err, sql.ErrNoRows) {
		return v, ErrNotFound
	}
	return v, err
}

func (s *SQLStore) CreateHost(ctx context.Context, v *Host) error {
	return s.db.QueryRowxContext(ctx, s.db.Rebind("INSERT INTO \"hosts\" (\"naam\", \"label\", \"node\", \"adres\", \"token_id\", \"token_secret_enc\", \"status\", \"snapshot\", \"zelfondertekend\", \"last_seen_at\", \"created_at\") VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?) RETURNING \"id\""), v.Name, v.Label, v.Node, v.Address, v.TokenID, v.TokenSecretEnc, v.Status, v.SnapshotJSON, v.SelfSigned, v.LastSeenAt, v.CreatedAt).Scan(&v.ID)
}

func (s *SQLStore) UpdateHost(ctx context.Context, v *Host) error {
	if _, err := s.GetHost(ctx, v.ID); err != nil {
		return err
	}
	_, err := s.db.ExecContext(ctx, s.db.Rebind("UPDATE \"hosts\" SET \"naam\" = ?, \"label\" = ?, \"node\" = ?, \"adres\" = ?, \"token_id\" = ?, \"token_secret_enc\" = ?, \"status\" = ?, \"snapshot\" = ?, \"zelfondertekend\" = ?, \"last_seen_at\" = ?, \"created_at\" = ? WHERE \"id\" = ?"), v.Name, v.Label, v.Node, v.Address, v.TokenID, v.TokenSecretEnc, v.Status, v.SnapshotJSON, v.SelfSigned, v.LastSeenAt, v.CreatedAt, v.ID)
	return err
}

func (s *SQLStore) DeleteHost(ctx context.Context, iD int64) error {
	res, err := s.db.ExecContext(ctx, s.db.Rebind("DELETE FROM \"hosts\" WHERE \"id\" = ?"), iD)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

// MemStore bewaart in het geheugen; voor tests en voor draaien zonder database.
type MemStore struct {
	mu   sync.Mutex
	seq  int64
	host map[int64]Host
}

// NewMemStore maakt een lege MemStore.
func NewMemStore() *MemStore {
	return &MemStore{
		host: map[int64]Host{},
	}
}

// checkHostLen weigert te lange tekst, net als de database (VARCHAR-lengte uit spec.yaml).
func checkHostLen(v *Host) error {
	if n := utf8.RuneCountInString(v.Name); n > 100 {
		return fmt.Errorf("Error 1406 (22001): Data too long for column 'naam' (%d characters, column allows 100)", n)
	}
	if n := utf8.RuneCountInString(v.Label); n > 50 {
		return fmt.Errorf("Error 1406 (22001): Data too long for column 'label' (%d characters, column allows 50)", n)
	}
	if n := utf8.RuneCountInString(v.Node); n > 100 {
		return fmt.Errorf("Error 1406 (22001): Data too long for column 'node' (%d characters, column allows 100)", n)
	}
	if n := utf8.RuneCountInString(v.Address); n > 300 {
		return fmt.Errorf("Error 1406 (22001): Data too long for column 'adres' (%d characters, column allows 300)", n)
	}
	if n := utf8.RuneCountInString(v.TokenID); n > 200 {
		return fmt.Errorf("Error 1406 (22001): Data too long for column 'token_id' (%d characters, column allows 200)", n)
	}
	if n := utf8.RuneCountInString(v.Status); n > 20 {
		return fmt.Errorf("Error 1406 (22001): Data too long for column 'status' (%d characters, column allows 20)", n)
	}
	return nil
}

func (m *MemStore) ListHost(ctx context.Context, limit, offset int) ([]Host, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	all := m.sortedHost()
	out := []Host{}
	for i := offset; i < len(all) && len(out) < limit; i++ {
		out = append(out, all[i])
	}
	return out, nil
}

func (m *MemStore) CountHost(ctx context.Context) (int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(m.host), nil
}

func (m *MemStore) GetHost(ctx context.Context, iD int64) (Host, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	v, ok := m.host[iD]
	if !ok {
		return Host{}, ErrNotFound
	}
	return v, nil
}

func (m *MemStore) CreateHost(ctx context.Context, v *Host) error {
	if err := checkHostLen(v); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.seq++
	v.ID = m.seq
	m.host[v.ID] = *v
	return nil
}

func (m *MemStore) UpdateHost(ctx context.Context, v *Host) error {
	if err := checkHostLen(v); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.host[v.ID]; !ok {
		return ErrNotFound
	}
	m.host[v.ID] = *v
	return nil
}

func (m *MemStore) DeleteHost(ctx context.Context, iD int64) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.host[iD]; !ok {
		return ErrNotFound
	}
	delete(m.host, iD)
	return nil
}

func (m *MemStore) sortedHost() []Host {
	return m.sortedHostBy(func(a, b Host) bool { return a.ID < b.ID })
}

func (m *MemStore) sortedHostBy(less func(a, b Host) bool) []Host {
	out := make([]Host, 0, len(m.host))
	for _, v := range m.host {
		out = append(out, v)
	}
	sort.SliceStable(out, func(i, j int) bool { return less(out[i], out[j]) })
	return out
}

var (
	_ Store = (*SQLStore)(nil)
	_ Store = (*MemStore)(nil)
)
