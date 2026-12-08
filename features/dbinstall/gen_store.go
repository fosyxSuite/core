// Code gegenereerd door DevTeam2 uit spec.yaml. NIET MET DE HAND WIJZIGEN: pas de spec aan.

package dbinstall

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
	ListInstallJob(ctx context.Context, limit, offset int) ([]InstallJob, error)
	CountInstallJob(ctx context.Context) (int, error)
	GetInstallJob(ctx context.Context, iD int64) (InstallJob, error)
	CreateInstallJob(ctx context.Context, v *InstallJob) error
	DeleteInstallJob(ctx context.Context, iD int64) error
	GetJobByKey(ctx context.Context, tenantID int64, idemKey string) (InstallJob, error)
	GetJobByName(ctx context.Context, tenantID int64, hostID int64, nameLower string) (InstallJob, error)
	GetJobByCluster(ctx context.Context, clusterID int64) (InstallJob, error)
	GetJobByOperation(ctx context.Context, operationID string) (InstallJob, error)
}

// SQLStore bewaart in PostgreSQL via sqlx.
type SQLStore struct {
	db *sqlx.DB
}

// NewSQLStore maakt een SQLStore.
func NewSQLStore(db *sqlx.DB) *SQLStore {
	return &SQLStore{db: db}
}

func (s *SQLStore) ListInstallJob(ctx context.Context, limit, offset int) ([]InstallJob, error) {
	out := []InstallJob{}
	err := s.db.SelectContext(ctx, &out, s.db.Rebind("SELECT \"id\", \"tenant_id\", \"host_id\", \"cluster_id\", \"operation_id\", \"idem_key\", \"name_lower\", \"storage\", \"bridge\", \"gateway\", \"ips\", \"base_vmid\", \"created_at\" FROM \"db_install_jobs\" ORDER BY \"id\" LIMIT ? OFFSET ?"), limit, offset)
	return out, err
}

func (s *SQLStore) CountInstallJob(ctx context.Context) (int, error) {
	var n int
	err := s.db.GetContext(ctx, &n, s.db.Rebind("SELECT COUNT(*) FROM \"db_install_jobs\""))
	return n, err
}

func (s *SQLStore) GetInstallJob(ctx context.Context, iD int64) (InstallJob, error) {
	var v InstallJob
	err := s.db.GetContext(ctx, &v, s.db.Rebind("SELECT \"id\", \"tenant_id\", \"host_id\", \"cluster_id\", \"operation_id\", \"idem_key\", \"name_lower\", \"storage\", \"bridge\", \"gateway\", \"ips\", \"base_vmid\", \"created_at\" FROM \"db_install_jobs\" WHERE \"id\" = ?"), iD)
	if errors.Is(err, sql.ErrNoRows) {
		return v, ErrNotFound
	}
	return v, err
}

func (s *SQLStore) CreateInstallJob(ctx context.Context, v *InstallJob) error {
	return s.db.QueryRowxContext(ctx, s.db.Rebind("INSERT INTO \"db_install_jobs\" (\"tenant_id\", \"host_id\", \"cluster_id\", \"operation_id\", \"idem_key\", \"name_lower\", \"storage\", \"bridge\", \"gateway\", \"ips\", \"base_vmid\", \"created_at\") VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?) RETURNING \"id\""), v.TenantID, v.HostID, v.ClusterID, v.OperationID, v.IdemKey, v.NameLower, v.Storage, v.Bridge, v.Gateway, v.IPs, v.BaseVMID, v.CreatedAt).Scan(&v.ID)
}

func (s *SQLStore) DeleteInstallJob(ctx context.Context, iD int64) error {
	res, err := s.db.ExecContext(ctx, s.db.Rebind("DELETE FROM \"db_install_jobs\" WHERE \"id\" = ?"), iD)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *SQLStore) GetJobByKey(ctx context.Context, tenantID int64, idemKey string) (InstallJob, error) {
	var v InstallJob
	err := s.db.GetContext(ctx, &v, s.db.Rebind("SELECT \"id\", \"tenant_id\", \"host_id\", \"cluster_id\", \"operation_id\", \"idem_key\", \"name_lower\", \"storage\", \"bridge\", \"gateway\", \"ips\", \"base_vmid\", \"created_at\" FROM \"db_install_jobs\" WHERE \"tenant_id\" = ? AND \"idem_key\" = ? ORDER BY \"id\" LIMIT 1"), tenantID, idemKey)
	if errors.Is(err, sql.ErrNoRows) {
		return v, ErrNotFound
	}
	return v, err
}

func (s *SQLStore) GetJobByName(ctx context.Context, tenantID int64, hostID int64, nameLower string) (InstallJob, error) {
	var v InstallJob
	err := s.db.GetContext(ctx, &v, s.db.Rebind("SELECT \"id\", \"tenant_id\", \"host_id\", \"cluster_id\", \"operation_id\", \"idem_key\", \"name_lower\", \"storage\", \"bridge\", \"gateway\", \"ips\", \"base_vmid\", \"created_at\" FROM \"db_install_jobs\" WHERE \"tenant_id\" = ? AND \"host_id\" = ? AND \"name_lower\" = ? ORDER BY \"id\" LIMIT 1"), tenantID, hostID, nameLower)
	if errors.Is(err, sql.ErrNoRows) {
		return v, ErrNotFound
	}
	return v, err
}

func (s *SQLStore) GetJobByCluster(ctx context.Context, clusterID int64) (InstallJob, error) {
	var v InstallJob
	err := s.db.GetContext(ctx, &v, s.db.Rebind("SELECT \"id\", \"tenant_id\", \"host_id\", \"cluster_id\", \"operation_id\", \"idem_key\", \"name_lower\", \"storage\", \"bridge\", \"gateway\", \"ips\", \"base_vmid\", \"created_at\" FROM \"db_install_jobs\" WHERE \"cluster_id\" = ? ORDER BY \"id\" LIMIT 1"), clusterID)
	if errors.Is(err, sql.ErrNoRows) {
		return v, ErrNotFound
	}
	return v, err
}

func (s *SQLStore) GetJobByOperation(ctx context.Context, operationID string) (InstallJob, error) {
	var v InstallJob
	err := s.db.GetContext(ctx, &v, s.db.Rebind("SELECT \"id\", \"tenant_id\", \"host_id\", \"cluster_id\", \"operation_id\", \"idem_key\", \"name_lower\", \"storage\", \"bridge\", \"gateway\", \"ips\", \"base_vmid\", \"created_at\" FROM \"db_install_jobs\" WHERE \"operation_id\" = ? ORDER BY \"id\" LIMIT 1"), operationID)
	if errors.Is(err, sql.ErrNoRows) {
		return v, ErrNotFound
	}
	return v, err
}

// MemStore bewaart in het geheugen; voor tests en voor draaien zonder database.
type MemStore struct {
	mu         sync.Mutex
	seq        int64
	installJob map[int64]InstallJob
}

// NewMemStore maakt een lege MemStore.
func NewMemStore() *MemStore {
	return &MemStore{
		installJob: map[int64]InstallJob{},
	}
}

// checkInstallJobLen weigert te lange tekst, net als de database (VARCHAR-lengte uit spec.yaml).
func checkInstallJobLen(v *InstallJob) error {
	if n := utf8.RuneCountInString(v.OperationID); n > 36 {
		return fmt.Errorf("Error 1406 (22001): Data too long for column 'operation_id' (%d characters, column allows 36)", n)
	}
	if n := utf8.RuneCountInString(v.IdemKey); n > 100 {
		return fmt.Errorf("Error 1406 (22001): Data too long for column 'idem_key' (%d characters, column allows 100)", n)
	}
	if n := utf8.RuneCountInString(v.NameLower); n > 63 {
		return fmt.Errorf("Error 1406 (22001): Data too long for column 'name_lower' (%d characters, column allows 63)", n)
	}
	if n := utf8.RuneCountInString(v.Storage); n > 100 {
		return fmt.Errorf("Error 1406 (22001): Data too long for column 'storage' (%d characters, column allows 100)", n)
	}
	if n := utf8.RuneCountInString(v.Bridge); n > 50 {
		return fmt.Errorf("Error 1406 (22001): Data too long for column 'bridge' (%d characters, column allows 50)", n)
	}
	if n := utf8.RuneCountInString(v.Gateway); n > 64 {
		return fmt.Errorf("Error 1406 (22001): Data too long for column 'gateway' (%d characters, column allows 64)", n)
	}
	return nil
}

func (m *MemStore) ListInstallJob(ctx context.Context, limit, offset int) ([]InstallJob, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	all := m.sortedInstallJob()
	out := []InstallJob{}
	for i := offset; i < len(all) && len(out) < limit; i++ {
		out = append(out, all[i])
	}
	return out, nil
}

func (m *MemStore) CountInstallJob(ctx context.Context) (int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(m.installJob), nil
}

func (m *MemStore) GetInstallJob(ctx context.Context, iD int64) (InstallJob, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	v, ok := m.installJob[iD]
	if !ok {
		return InstallJob{}, ErrNotFound
	}
	return v, nil
}

func (m *MemStore) CreateInstallJob(ctx context.Context, v *InstallJob) error {
	if err := checkInstallJobLen(v); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.seq++
	v.ID = m.seq
	m.installJob[v.ID] = *v
	return nil
}

func (m *MemStore) DeleteInstallJob(ctx context.Context, iD int64) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.installJob[iD]; !ok {
		return ErrNotFound
	}
	delete(m.installJob, iD)
	return nil
}

func (m *MemStore) GetJobByKey(ctx context.Context, tenantID int64, idemKey string) (InstallJob, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, v := range m.sortedInstallJobBy(func(a, b InstallJob) bool { return a.ID < b.ID }) {
		if v.TenantID == tenantID && v.IdemKey == idemKey {
			return v, nil
		}
	}
	return InstallJob{}, ErrNotFound
}

func (m *MemStore) GetJobByName(ctx context.Context, tenantID int64, hostID int64, nameLower string) (InstallJob, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, v := range m.sortedInstallJobBy(func(a, b InstallJob) bool { return a.ID < b.ID }) {
		if v.TenantID == tenantID && v.HostID == hostID && v.NameLower == nameLower {
			return v, nil
		}
	}
	return InstallJob{}, ErrNotFound
}

func (m *MemStore) GetJobByCluster(ctx context.Context, clusterID int64) (InstallJob, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, v := range m.sortedInstallJobBy(func(a, b InstallJob) bool { return a.ID < b.ID }) {
		if v.ClusterID == clusterID {
			return v, nil
		}
	}
	return InstallJob{}, ErrNotFound
}

func (m *MemStore) GetJobByOperation(ctx context.Context, operationID string) (InstallJob, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, v := range m.sortedInstallJobBy(func(a, b InstallJob) bool { return a.ID < b.ID }) {
		if v.OperationID == operationID {
			return v, nil
		}
	}
	return InstallJob{}, ErrNotFound
}

func (m *MemStore) sortedInstallJob() []InstallJob {
	return m.sortedInstallJobBy(func(a, b InstallJob) bool { return a.ID < b.ID })
}

func (m *MemStore) sortedInstallJobBy(less func(a, b InstallJob) bool) []InstallJob {
	out := make([]InstallJob, 0, len(m.installJob))
	for _, v := range m.installJob {
		out = append(out, v)
	}
	sort.SliceStable(out, func(i, j int) bool { return less(out[i], out[j]) })
	return out
}

var (
	_ Store = (*SQLStore)(nil)
	_ Store = (*MemStore)(nil)
)
