// Code gegenereerd door DevTeam2 uit spec.yaml. NIET MET DE HAND WIJZIGEN: pas de spec aan.

package dbhealth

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
	ListSample(ctx context.Context, limit, offset int) ([]Sample, error)
	CountSample(ctx context.Context) (int, error)
	CreateSample(ctx context.Context, v *Sample) error
	DeleteSample(ctx context.Context, iD int64) error
	ListSamplesByBucket(ctx context.Context, clusterID int64, bucket string) ([]Sample, error)
	GetNodeMark(ctx context.Context, iD int64) (NodeMark, error)
	CreateNodeMark(ctx context.Context, v *NodeMark) error
	UpdateNodeMark(ctx context.Context, v *NodeMark) error
	GetNodeMarkByNode(ctx context.Context, nodeID int64) (NodeMark, error)
}

// SQLStore bewaart in PostgreSQL via sqlx.
type SQLStore struct {
	db *sqlx.DB
}

// NewSQLStore maakt een SQLStore.
func NewSQLStore(db *sqlx.DB) *SQLStore {
	return &SQLStore{db: db}
}

func (s *SQLStore) ListSample(ctx context.Context, limit, offset int) ([]Sample, error) {
	out := []Sample{}
	err := s.db.SelectContext(ctx, &out, s.db.Rebind("SELECT \"id\", \"tenant_id\", \"cluster_id\", \"node_id\", \"bucket\", \"sampled_at\", \"node_status\", \"master_role\", \"cpu_pct\", \"mem_used\", \"mem_max\", \"disk_used\", \"disk_max\", \"tablet_leaders\", \"tablets\" FROM \"health_samples\" ORDER BY \"id\" LIMIT ? OFFSET ?"), limit, offset)
	return out, err
}

func (s *SQLStore) CountSample(ctx context.Context) (int, error) {
	var n int
	err := s.db.GetContext(ctx, &n, s.db.Rebind("SELECT COUNT(*) FROM \"health_samples\""))
	return n, err
}

func (s *SQLStore) CreateSample(ctx context.Context, v *Sample) error {
	return s.db.QueryRowxContext(ctx, s.db.Rebind("INSERT INTO \"health_samples\" (\"tenant_id\", \"cluster_id\", \"node_id\", \"bucket\", \"sampled_at\", \"node_status\", \"master_role\", \"cpu_pct\", \"mem_used\", \"mem_max\", \"disk_used\", \"disk_max\", \"tablet_leaders\", \"tablets\") VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?) RETURNING \"id\""), v.TenantID, v.ClusterID, v.NodeID, v.Bucket, v.At, v.Status, v.MasterRole, v.CPU, v.MemUsed, v.MemMax, v.DiskUsed, v.DiskMax, v.Leaders, v.Tablets).Scan(&v.ID)
}

func (s *SQLStore) DeleteSample(ctx context.Context, iD int64) error {
	res, err := s.db.ExecContext(ctx, s.db.Rebind("DELETE FROM \"health_samples\" WHERE \"id\" = ?"), iD)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *SQLStore) ListSamplesByBucket(ctx context.Context, clusterID int64, bucket string) ([]Sample, error) {
	out := []Sample{}
	err := s.db.SelectContext(ctx, &out, s.db.Rebind("SELECT \"id\", \"tenant_id\", \"cluster_id\", \"node_id\", \"bucket\", \"sampled_at\", \"node_status\", \"master_role\", \"cpu_pct\", \"mem_used\", \"mem_max\", \"disk_used\", \"disk_max\", \"tablet_leaders\", \"tablets\" FROM \"health_samples\" WHERE \"cluster_id\" = ? AND \"bucket\" = ? ORDER BY \"id\""), clusterID, bucket)
	return out, err
}

func (s *SQLStore) GetNodeMark(ctx context.Context, iD int64) (NodeMark, error) {
	var v NodeMark
	err := s.db.GetContext(ctx, &v, s.db.Rebind("SELECT \"id\", \"tenant_id\", \"cluster_id\", \"node_id\", \"node_status\", \"updated_at\" FROM \"health_node_marks\" WHERE \"id\" = ?"), iD)
	if errors.Is(err, sql.ErrNoRows) {
		return v, ErrNotFound
	}
	return v, err
}

func (s *SQLStore) CreateNodeMark(ctx context.Context, v *NodeMark) error {
	return s.db.QueryRowxContext(ctx, s.db.Rebind("INSERT INTO \"health_node_marks\" (\"tenant_id\", \"cluster_id\", \"node_id\", \"node_status\", \"updated_at\") VALUES (?, ?, ?, ?, ?) RETURNING \"id\""), v.TenantID, v.ClusterID, v.NodeID, v.Status, v.UpdatedAt).Scan(&v.ID)
}

func (s *SQLStore) UpdateNodeMark(ctx context.Context, v *NodeMark) error {
	if _, err := s.GetNodeMark(ctx, v.ID); err != nil {
		return err
	}
	_, err := s.db.ExecContext(ctx, s.db.Rebind("UPDATE \"health_node_marks\" SET \"tenant_id\" = ?, \"cluster_id\" = ?, \"node_id\" = ?, \"node_status\" = ?, \"updated_at\" = ? WHERE \"id\" = ?"), v.TenantID, v.ClusterID, v.NodeID, v.Status, v.UpdatedAt, v.ID)
	return err
}

func (s *SQLStore) GetNodeMarkByNode(ctx context.Context, nodeID int64) (NodeMark, error) {
	var v NodeMark
	err := s.db.GetContext(ctx, &v, s.db.Rebind("SELECT \"id\", \"tenant_id\", \"cluster_id\", \"node_id\", \"node_status\", \"updated_at\" FROM \"health_node_marks\" WHERE \"node_id\" = ? ORDER BY \"id\" LIMIT 1"), nodeID)
	if errors.Is(err, sql.ErrNoRows) {
		return v, ErrNotFound
	}
	return v, err
}

// MemStore bewaart in het geheugen; voor tests en voor draaien zonder database.
type MemStore struct {
	mu       sync.Mutex
	seq      int64
	sample   map[int64]Sample
	nodeMark map[int64]NodeMark
}

// NewMemStore maakt een lege MemStore.
func NewMemStore() *MemStore {
	return &MemStore{
		sample:   map[int64]Sample{},
		nodeMark: map[int64]NodeMark{},
	}
}

// checkSampleLen weigert te lange tekst, net als de database (VARCHAR-lengte uit spec.yaml).
func checkSampleLen(v *Sample) error {
	if n := utf8.RuneCountInString(v.Bucket); n > 13 {
		return fmt.Errorf("Error 1406 (22001): Data too long for column 'bucket' (%d characters, column allows 13)", n)
	}
	if n := utf8.RuneCountInString(v.Status); n > 20 {
		return fmt.Errorf("Error 1406 (22001): Data too long for column 'node_status' (%d characters, column allows 20)", n)
	}
	if n := utf8.RuneCountInString(v.MasterRole); n > 10 {
		return fmt.Errorf("Error 1406 (22001): Data too long for column 'master_role' (%d characters, column allows 10)", n)
	}
	return nil
}

func (m *MemStore) ListSample(ctx context.Context, limit, offset int) ([]Sample, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	all := m.sortedSample()
	out := []Sample{}
	for i := offset; i < len(all) && len(out) < limit; i++ {
		out = append(out, all[i])
	}
	return out, nil
}

func (m *MemStore) CountSample(ctx context.Context) (int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(m.sample), nil
}

func (m *MemStore) CreateSample(ctx context.Context, v *Sample) error {
	if err := checkSampleLen(v); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.seq++
	v.ID = m.seq
	m.sample[v.ID] = *v
	return nil
}

func (m *MemStore) DeleteSample(ctx context.Context, iD int64) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.sample[iD]; !ok {
		return ErrNotFound
	}
	delete(m.sample, iD)
	return nil
}

func (m *MemStore) ListSamplesByBucket(ctx context.Context, clusterID int64, bucket string) ([]Sample, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := []Sample{}
	for _, v := range m.sortedSampleBy(func(a, b Sample) bool { return a.ID < b.ID }) {
		if v.ClusterID == clusterID && v.Bucket == bucket {
			out = append(out, v)
		}
	}
	return out, nil
}

func (m *MemStore) sortedSample() []Sample {
	return m.sortedSampleBy(func(a, b Sample) bool { return a.ID < b.ID })
}

func (m *MemStore) sortedSampleBy(less func(a, b Sample) bool) []Sample {
	out := make([]Sample, 0, len(m.sample))
	for _, v := range m.sample {
		out = append(out, v)
	}
	sort.SliceStable(out, func(i, j int) bool { return less(out[i], out[j]) })
	return out
}

// checkNodeMarkLen weigert te lange tekst, net als de database (VARCHAR-lengte uit spec.yaml).
func checkNodeMarkLen(v *NodeMark) error {
	if n := utf8.RuneCountInString(v.Status); n > 20 {
		return fmt.Errorf("Error 1406 (22001): Data too long for column 'node_status' (%d characters, column allows 20)", n)
	}
	return nil
}

func (m *MemStore) GetNodeMark(ctx context.Context, iD int64) (NodeMark, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	v, ok := m.nodeMark[iD]
	if !ok {
		return NodeMark{}, ErrNotFound
	}
	return v, nil
}

func (m *MemStore) CreateNodeMark(ctx context.Context, v *NodeMark) error {
	if err := checkNodeMarkLen(v); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.seq++
	v.ID = m.seq
	m.nodeMark[v.ID] = *v
	return nil
}

func (m *MemStore) UpdateNodeMark(ctx context.Context, v *NodeMark) error {
	if err := checkNodeMarkLen(v); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.nodeMark[v.ID]; !ok {
		return ErrNotFound
	}
	m.nodeMark[v.ID] = *v
	return nil
}

func (m *MemStore) GetNodeMarkByNode(ctx context.Context, nodeID int64) (NodeMark, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, v := range m.sortedNodeMarkBy(func(a, b NodeMark) bool { return a.ID < b.ID }) {
		if v.NodeID == nodeID {
			return v, nil
		}
	}
	return NodeMark{}, ErrNotFound
}

func (m *MemStore) sortedNodeMark() []NodeMark {
	return m.sortedNodeMarkBy(func(a, b NodeMark) bool { return a.ID < b.ID })
}

func (m *MemStore) sortedNodeMarkBy(less func(a, b NodeMark) bool) []NodeMark {
	out := make([]NodeMark, 0, len(m.nodeMark))
	for _, v := range m.nodeMark {
		out = append(out, v)
	}
	sort.SliceStable(out, func(i, j int) bool { return less(out[i], out[j]) })
	return out
}

var (
	_ Store = (*SQLStore)(nil)
	_ Store = (*MemStore)(nil)
)
