// Code gegenereerd door DevTeam2 uit spec.yaml. NIET MET DE HAND WIJZIGEN: pas de spec aan.

package dbclusters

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
	ListCluster(ctx context.Context, limit, offset int) ([]Cluster, error)
	CountCluster(ctx context.Context) (int, error)
	GetCluster(ctx context.Context, iD int64) (Cluster, error)
	CreateCluster(ctx context.Context, v *Cluster) error
	UpdateCluster(ctx context.Context, v *Cluster) error
	DeleteCluster(ctx context.Context, iD int64) error
	ListClustersByTenant(ctx context.Context, tenantID int64) ([]Cluster, error)
	ListNode(ctx context.Context, limit, offset int) ([]Node, error)
	CountNode(ctx context.Context) (int, error)
	GetNode(ctx context.Context, iD int64) (Node, error)
	CreateNode(ctx context.Context, v *Node) error
	UpdateNode(ctx context.Context, v *Node) error
	DeleteNode(ctx context.Context, iD int64) error
	ListNodesByCluster(ctx context.Context, clusterID int64) ([]Node, error)
}

// SQLStore bewaart in PostgreSQL via sqlx.
type SQLStore struct {
	db *sqlx.DB
}

// NewSQLStore maakt een SQLStore.
func NewSQLStore(db *sqlx.DB) *SQLStore {
	return &SQLStore{db: db}
}

func (s *SQLStore) ListCluster(ctx context.Context, limit, offset int) ([]Cluster, error) {
	out := []Cluster{}
	err := s.db.SelectContext(ctx, &out, s.db.Rebind("SELECT \"id\", \"tenant_id\", \"name\", \"name_lower\", \"version\", \"node_count\", \"replication_factor\", \"status\", \"owner_token\", \"database_name\", \"db_user\", \"password_cipher\", \"created_at\", \"updated_at\" FROM \"db_clusters\" ORDER BY \"id\" LIMIT ? OFFSET ?"), limit, offset)
	return out, err
}

func (s *SQLStore) CountCluster(ctx context.Context) (int, error) {
	var n int
	err := s.db.GetContext(ctx, &n, s.db.Rebind("SELECT COUNT(*) FROM \"db_clusters\""))
	return n, err
}

func (s *SQLStore) GetCluster(ctx context.Context, iD int64) (Cluster, error) {
	var v Cluster
	err := s.db.GetContext(ctx, &v, s.db.Rebind("SELECT \"id\", \"tenant_id\", \"name\", \"name_lower\", \"version\", \"node_count\", \"replication_factor\", \"status\", \"owner_token\", \"database_name\", \"db_user\", \"password_cipher\", \"created_at\", \"updated_at\" FROM \"db_clusters\" WHERE \"id\" = ?"), iD)
	if errors.Is(err, sql.ErrNoRows) {
		return v, ErrNotFound
	}
	return v, err
}

func (s *SQLStore) CreateCluster(ctx context.Context, v *Cluster) error {
	return s.db.QueryRowxContext(ctx, s.db.Rebind("INSERT INTO \"db_clusters\" (\"tenant_id\", \"name\", \"name_lower\", \"version\", \"node_count\", \"replication_factor\", \"status\", \"owner_token\", \"database_name\", \"db_user\", \"password_cipher\", \"created_at\", \"updated_at\") VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?) RETURNING \"id\""), v.TenantID, v.Name, v.NameLower, v.Version, v.NodeCount, v.ReplicationFactor, v.Status, v.OwnerToken, v.Database, v.DBUser, v.PasswordCipher, v.CreatedAt, v.UpdatedAt).Scan(&v.ID)
}

func (s *SQLStore) UpdateCluster(ctx context.Context, v *Cluster) error {
	if _, err := s.GetCluster(ctx, v.ID); err != nil {
		return err
	}
	_, err := s.db.ExecContext(ctx, s.db.Rebind("UPDATE \"db_clusters\" SET \"tenant_id\" = ?, \"name\" = ?, \"name_lower\" = ?, \"version\" = ?, \"node_count\" = ?, \"replication_factor\" = ?, \"status\" = ?, \"owner_token\" = ?, \"database_name\" = ?, \"db_user\" = ?, \"password_cipher\" = ?, \"created_at\" = ?, \"updated_at\" = ? WHERE \"id\" = ?"), v.TenantID, v.Name, v.NameLower, v.Version, v.NodeCount, v.ReplicationFactor, v.Status, v.OwnerToken, v.Database, v.DBUser, v.PasswordCipher, v.CreatedAt, v.UpdatedAt, v.ID)
	return err
}

func (s *SQLStore) DeleteCluster(ctx context.Context, iD int64) error {
	res, err := s.db.ExecContext(ctx, s.db.Rebind("DELETE FROM \"db_clusters\" WHERE \"id\" = ?"), iD)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *SQLStore) ListClustersByTenant(ctx context.Context, tenantID int64) ([]Cluster, error) {
	out := []Cluster{}
	err := s.db.SelectContext(ctx, &out, s.db.Rebind("SELECT \"id\", \"tenant_id\", \"name\", \"name_lower\", \"version\", \"node_count\", \"replication_factor\", \"status\", \"owner_token\", \"database_name\", \"db_user\", \"password_cipher\", \"created_at\", \"updated_at\" FROM \"db_clusters\" WHERE \"tenant_id\" = ? ORDER BY \"id\""), tenantID)
	return out, err
}

func (s *SQLStore) ListNode(ctx context.Context, limit, offset int) ([]Node, error) {
	out := []Node{}
	err := s.db.SelectContext(ctx, &out, s.db.Rebind("SELECT \"id\", \"cluster_id\", \"seq\", \"proxmox_node\", \"container_id\", \"ip\", \"vcpu\", \"memory_mb\", \"disk_gb\", \"status\", \"created_at\" FROM \"db_nodes\" ORDER BY \"id\" LIMIT ? OFFSET ?"), limit, offset)
	return out, err
}

func (s *SQLStore) CountNode(ctx context.Context) (int, error) {
	var n int
	err := s.db.GetContext(ctx, &n, s.db.Rebind("SELECT COUNT(*) FROM \"db_nodes\""))
	return n, err
}

func (s *SQLStore) GetNode(ctx context.Context, iD int64) (Node, error) {
	var v Node
	err := s.db.GetContext(ctx, &v, s.db.Rebind("SELECT \"id\", \"cluster_id\", \"seq\", \"proxmox_node\", \"container_id\", \"ip\", \"vcpu\", \"memory_mb\", \"disk_gb\", \"status\", \"created_at\" FROM \"db_nodes\" WHERE \"id\" = ?"), iD)
	if errors.Is(err, sql.ErrNoRows) {
		return v, ErrNotFound
	}
	return v, err
}

func (s *SQLStore) CreateNode(ctx context.Context, v *Node) error {
	return s.db.QueryRowxContext(ctx, s.db.Rebind("INSERT INTO \"db_nodes\" (\"cluster_id\", \"seq\", \"proxmox_node\", \"container_id\", \"ip\", \"vcpu\", \"memory_mb\", \"disk_gb\", \"status\", \"created_at\") VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?) RETURNING \"id\""), v.ClusterID, v.Seq, v.ProxmoxNode, v.ContainerID, v.IP, v.VCPU, v.MemoryMB, v.DiskGB, v.Status, v.CreatedAt).Scan(&v.ID)
}

func (s *SQLStore) UpdateNode(ctx context.Context, v *Node) error {
	if _, err := s.GetNode(ctx, v.ID); err != nil {
		return err
	}
	_, err := s.db.ExecContext(ctx, s.db.Rebind("UPDATE \"db_nodes\" SET \"cluster_id\" = ?, \"seq\" = ?, \"proxmox_node\" = ?, \"container_id\" = ?, \"ip\" = ?, \"vcpu\" = ?, \"memory_mb\" = ?, \"disk_gb\" = ?, \"status\" = ?, \"created_at\" = ? WHERE \"id\" = ?"), v.ClusterID, v.Seq, v.ProxmoxNode, v.ContainerID, v.IP, v.VCPU, v.MemoryMB, v.DiskGB, v.Status, v.CreatedAt, v.ID)
	return err
}

func (s *SQLStore) DeleteNode(ctx context.Context, iD int64) error {
	res, err := s.db.ExecContext(ctx, s.db.Rebind("DELETE FROM \"db_nodes\" WHERE \"id\" = ?"), iD)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *SQLStore) ListNodesByCluster(ctx context.Context, clusterID int64) ([]Node, error) {
	out := []Node{}
	err := s.db.SelectContext(ctx, &out, s.db.Rebind("SELECT \"id\", \"cluster_id\", \"seq\", \"proxmox_node\", \"container_id\", \"ip\", \"vcpu\", \"memory_mb\", \"disk_gb\", \"status\", \"created_at\" FROM \"db_nodes\" WHERE \"cluster_id\" = ? ORDER BY \"seq\""), clusterID)
	return out, err
}

// MemStore bewaart in het geheugen; voor tests en voor draaien zonder database.
type MemStore struct {
	mu      sync.Mutex
	seq     int64
	cluster map[int64]Cluster
	node    map[int64]Node
}

// NewMemStore maakt een lege MemStore.
func NewMemStore() *MemStore {
	return &MemStore{
		cluster: map[int64]Cluster{},
		node:    map[int64]Node{},
	}
}

// checkClusterLen weigert te lange tekst, net als de database (VARCHAR-lengte uit spec.yaml).
func checkClusterLen(v *Cluster) error {
	if n := utf8.RuneCountInString(v.Name); n > 63 {
		return fmt.Errorf("Error 1406 (22001): Data too long for column 'name' (%d characters, column allows 63)", n)
	}
	if n := utf8.RuneCountInString(v.NameLower); n > 63 {
		return fmt.Errorf("Error 1406 (22001): Data too long for column 'name_lower' (%d characters, column allows 63)", n)
	}
	if n := utf8.RuneCountInString(v.Version); n > 20 {
		return fmt.Errorf("Error 1406 (22001): Data too long for column 'version' (%d characters, column allows 20)", n)
	}
	if n := utf8.RuneCountInString(v.Status); n > 20 {
		return fmt.Errorf("Error 1406 (22001): Data too long for column 'status' (%d characters, column allows 20)", n)
	}
	if n := utf8.RuneCountInString(v.OwnerToken); n > 100 {
		return fmt.Errorf("Error 1406 (22001): Data too long for column 'owner_token' (%d characters, column allows 100)", n)
	}
	if n := utf8.RuneCountInString(v.Database); n > 63 {
		return fmt.Errorf("Error 1406 (22001): Data too long for column 'database_name' (%d characters, column allows 63)", n)
	}
	if n := utf8.RuneCountInString(v.DBUser); n > 63 {
		return fmt.Errorf("Error 1406 (22001): Data too long for column 'db_user' (%d characters, column allows 63)", n)
	}
	return nil
}

func (m *MemStore) ListCluster(ctx context.Context, limit, offset int) ([]Cluster, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	all := m.sortedCluster()
	out := []Cluster{}
	for i := offset; i < len(all) && len(out) < limit; i++ {
		out = append(out, all[i])
	}
	return out, nil
}

func (m *MemStore) CountCluster(ctx context.Context) (int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(m.cluster), nil
}

func (m *MemStore) GetCluster(ctx context.Context, iD int64) (Cluster, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	v, ok := m.cluster[iD]
	if !ok {
		return Cluster{}, ErrNotFound
	}
	return v, nil
}

func (m *MemStore) CreateCluster(ctx context.Context, v *Cluster) error {
	if err := checkClusterLen(v); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.seq++
	v.ID = m.seq
	m.cluster[v.ID] = *v
	return nil
}

func (m *MemStore) UpdateCluster(ctx context.Context, v *Cluster) error {
	if err := checkClusterLen(v); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.cluster[v.ID]; !ok {
		return ErrNotFound
	}
	m.cluster[v.ID] = *v
	return nil
}

func (m *MemStore) DeleteCluster(ctx context.Context, iD int64) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.cluster[iD]; !ok {
		return ErrNotFound
	}
	delete(m.cluster, iD)
	return nil
}

func (m *MemStore) ListClustersByTenant(ctx context.Context, tenantID int64) ([]Cluster, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := []Cluster{}
	for _, v := range m.sortedClusterBy(func(a, b Cluster) bool { return a.ID < b.ID }) {
		if v.TenantID == tenantID {
			out = append(out, v)
		}
	}
	return out, nil
}

func (m *MemStore) sortedCluster() []Cluster {
	return m.sortedClusterBy(func(a, b Cluster) bool { return a.ID < b.ID })
}

func (m *MemStore) sortedClusterBy(less func(a, b Cluster) bool) []Cluster {
	out := make([]Cluster, 0, len(m.cluster))
	for _, v := range m.cluster {
		out = append(out, v)
	}
	sort.SliceStable(out, func(i, j int) bool { return less(out[i], out[j]) })
	return out
}

// checkNodeLen weigert te lange tekst, net als de database (VARCHAR-lengte uit spec.yaml).
func checkNodeLen(v *Node) error {
	if n := utf8.RuneCountInString(v.ProxmoxNode); n > 100 {
		return fmt.Errorf("Error 1406 (22001): Data too long for column 'proxmox_node' (%d characters, column allows 100)", n)
	}
	if n := utf8.RuneCountInString(v.IP); n > 64 {
		return fmt.Errorf("Error 1406 (22001): Data too long for column 'ip' (%d characters, column allows 64)", n)
	}
	if n := utf8.RuneCountInString(v.Status); n > 20 {
		return fmt.Errorf("Error 1406 (22001): Data too long for column 'status' (%d characters, column allows 20)", n)
	}
	return nil
}

func (m *MemStore) ListNode(ctx context.Context, limit, offset int) ([]Node, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	all := m.sortedNode()
	out := []Node{}
	for i := offset; i < len(all) && len(out) < limit; i++ {
		out = append(out, all[i])
	}
	return out, nil
}

func (m *MemStore) CountNode(ctx context.Context) (int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(m.node), nil
}

func (m *MemStore) GetNode(ctx context.Context, iD int64) (Node, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	v, ok := m.node[iD]
	if !ok {
		return Node{}, ErrNotFound
	}
	return v, nil
}

func (m *MemStore) CreateNode(ctx context.Context, v *Node) error {
	if err := checkNodeLen(v); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.seq++
	v.ID = m.seq
	m.node[v.ID] = *v
	return nil
}

func (m *MemStore) UpdateNode(ctx context.Context, v *Node) error {
	if err := checkNodeLen(v); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.node[v.ID]; !ok {
		return ErrNotFound
	}
	m.node[v.ID] = *v
	return nil
}

func (m *MemStore) DeleteNode(ctx context.Context, iD int64) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.node[iD]; !ok {
		return ErrNotFound
	}
	delete(m.node, iD)
	return nil
}

func (m *MemStore) ListNodesByCluster(ctx context.Context, clusterID int64) ([]Node, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := []Node{}
	for _, v := range m.sortedNodeBy(func(a, b Node) bool { return a.Seq < b.Seq }) {
		if v.ClusterID == clusterID {
			out = append(out, v)
		}
	}
	return out, nil
}

func (m *MemStore) sortedNode() []Node {
	return m.sortedNodeBy(func(a, b Node) bool { return a.ID < b.ID })
}

func (m *MemStore) sortedNodeBy(less func(a, b Node) bool) []Node {
	out := make([]Node, 0, len(m.node))
	for _, v := range m.node {
		out = append(out, v)
	}
	sort.SliceStable(out, func(i, j int) bool { return less(out[i], out[j]) })
	return out
}

var (
	_ Store = (*SQLStore)(nil)
	_ Store = (*MemStore)(nil)
)
