// Code gegenereerd door DevTeam2 uit spec.yaml. NIET MET DE HAND WIJZIGEN: pas de spec aan.

package operations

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
	ListOperation(ctx context.Context, limit, offset int) ([]Operation, error)
	CountOperation(ctx context.Context) (int, error)
	GetOperation(ctx context.Context, iD string) (Operation, error)
	CreateOperation(ctx context.Context, v *Operation) error
	UpdateOperation(ctx context.Context, v *Operation) error
	ListOperationsByStatus(ctx context.Context, status string) ([]Operation, error)
	GetOpStep(ctx context.Context, iD string) (OpStep, error)
	CreateOpStep(ctx context.Context, v *OpStep) error
	UpdateOpStep(ctx context.Context, v *OpStep) error
	ListStepsByOperation(ctx context.Context, operationID string) ([]OpStep, error)
	GetOpLog(ctx context.Context, iD string) (OpLog, error)
	CreateOpLog(ctx context.Context, v *OpLog) error
	DeleteOpLog(ctx context.Context, iD string) error
	ListLogsByOperation(ctx context.Context, operationID string) ([]OpLog, error)
}

// SQLStore bewaart in PostgreSQL via sqlx.
type SQLStore struct {
	db *sqlx.DB
}

// NewSQLStore maakt een SQLStore.
func NewSQLStore(db *sqlx.DB) *SQLStore {
	return &SQLStore{db: db}
}

func (s *SQLStore) ListOperation(ctx context.Context, limit, offset int) ([]Operation, error) {
	out := []Operation{}
	err := s.db.SelectContext(ctx, &out, s.db.Rebind("SELECT \"id\", \"tenant_id\", \"cluster_id\", \"op_type\", \"status\", \"reason\", \"progress\", \"created_at\", \"updated_at\" FROM \"operations\" ORDER BY \"id\" LIMIT ? OFFSET ?"), limit, offset)
	return out, err
}

func (s *SQLStore) CountOperation(ctx context.Context) (int, error) {
	var n int
	err := s.db.GetContext(ctx, &n, s.db.Rebind("SELECT COUNT(*) FROM \"operations\""))
	return n, err
}

func (s *SQLStore) GetOperation(ctx context.Context, iD string) (Operation, error) {
	var v Operation
	err := s.db.GetContext(ctx, &v, s.db.Rebind("SELECT \"id\", \"tenant_id\", \"cluster_id\", \"op_type\", \"status\", \"reason\", \"progress\", \"created_at\", \"updated_at\" FROM \"operations\" WHERE \"id\" = ?"), iD)
	if errors.Is(err, sql.ErrNoRows) {
		return v, ErrNotFound
	}
	return v, err
}

func (s *SQLStore) CreateOperation(ctx context.Context, v *Operation) error {
	_, err := s.db.ExecContext(ctx, s.db.Rebind("INSERT INTO \"operations\" (\"id\", \"tenant_id\", \"cluster_id\", \"op_type\", \"status\", \"reason\", \"progress\", \"created_at\", \"updated_at\") VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)"), v.ID, v.TenantID, v.ClusterID, v.Type, v.Status, v.Reason, v.Progress, v.CreatedAt, v.UpdatedAt)
	return err
}

func (s *SQLStore) UpdateOperation(ctx context.Context, v *Operation) error {
	if _, err := s.GetOperation(ctx, v.ID); err != nil {
		return err
	}
	_, err := s.db.ExecContext(ctx, s.db.Rebind("UPDATE \"operations\" SET \"tenant_id\" = ?, \"cluster_id\" = ?, \"op_type\" = ?, \"status\" = ?, \"reason\" = ?, \"progress\" = ?, \"created_at\" = ?, \"updated_at\" = ? WHERE \"id\" = ?"), v.TenantID, v.ClusterID, v.Type, v.Status, v.Reason, v.Progress, v.CreatedAt, v.UpdatedAt, v.ID)
	return err
}

func (s *SQLStore) ListOperationsByStatus(ctx context.Context, status string) ([]Operation, error) {
	out := []Operation{}
	err := s.db.SelectContext(ctx, &out, s.db.Rebind("SELECT \"id\", \"tenant_id\", \"cluster_id\", \"op_type\", \"status\", \"reason\", \"progress\", \"created_at\", \"updated_at\" FROM \"operations\" WHERE \"status\" = ? ORDER BY \"id\""), status)
	return out, err
}

func (s *SQLStore) GetOpStep(ctx context.Context, iD string) (OpStep, error) {
	var v OpStep
	err := s.db.GetContext(ctx, &v, s.db.Rebind("SELECT \"id\", \"operation_id\", \"seq\", \"name\", \"status\", \"resumable\", \"updated_at\" FROM \"op_steps\" WHERE \"id\" = ?"), iD)
	if errors.Is(err, sql.ErrNoRows) {
		return v, ErrNotFound
	}
	return v, err
}

func (s *SQLStore) CreateOpStep(ctx context.Context, v *OpStep) error {
	_, err := s.db.ExecContext(ctx, s.db.Rebind("INSERT INTO \"op_steps\" (\"id\", \"operation_id\", \"seq\", \"name\", \"status\", \"resumable\", \"updated_at\") VALUES (?, ?, ?, ?, ?, ?, ?)"), v.ID, v.OperationID, v.Seq, v.Name, v.Status, v.Resumable, v.UpdatedAt)
	return err
}

func (s *SQLStore) UpdateOpStep(ctx context.Context, v *OpStep) error {
	if _, err := s.GetOpStep(ctx, v.ID); err != nil {
		return err
	}
	_, err := s.db.ExecContext(ctx, s.db.Rebind("UPDATE \"op_steps\" SET \"operation_id\" = ?, \"seq\" = ?, \"name\" = ?, \"status\" = ?, \"resumable\" = ?, \"updated_at\" = ? WHERE \"id\" = ?"), v.OperationID, v.Seq, v.Name, v.Status, v.Resumable, v.UpdatedAt, v.ID)
	return err
}

func (s *SQLStore) ListStepsByOperation(ctx context.Context, operationID string) ([]OpStep, error) {
	out := []OpStep{}
	err := s.db.SelectContext(ctx, &out, s.db.Rebind("SELECT \"id\", \"operation_id\", \"seq\", \"name\", \"status\", \"resumable\", \"updated_at\" FROM \"op_steps\" WHERE \"operation_id\" = ? ORDER BY \"seq\""), operationID)
	return out, err
}

func (s *SQLStore) GetOpLog(ctx context.Context, iD string) (OpLog, error) {
	var v OpLog
	err := s.db.GetContext(ctx, &v, s.db.Rebind("SELECT \"id\", \"operation_id\", \"step_seq\", \"level\", \"message\", \"created_at\" FROM \"op_logs\" WHERE \"id\" = ?"), iD)
	if errors.Is(err, sql.ErrNoRows) {
		return v, ErrNotFound
	}
	return v, err
}

func (s *SQLStore) CreateOpLog(ctx context.Context, v *OpLog) error {
	_, err := s.db.ExecContext(ctx, s.db.Rebind("INSERT INTO \"op_logs\" (\"id\", \"operation_id\", \"step_seq\", \"level\", \"message\", \"created_at\") VALUES (?, ?, ?, ?, ?, ?)"), v.ID, v.OperationID, v.StepSeq, v.Level, v.Message, v.CreatedAt)
	return err
}

func (s *SQLStore) DeleteOpLog(ctx context.Context, iD string) error {
	res, err := s.db.ExecContext(ctx, s.db.Rebind("DELETE FROM \"op_logs\" WHERE \"id\" = ?"), iD)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *SQLStore) ListLogsByOperation(ctx context.Context, operationID string) ([]OpLog, error) {
	out := []OpLog{}
	err := s.db.SelectContext(ctx, &out, s.db.Rebind("SELECT \"id\", \"operation_id\", \"step_seq\", \"level\", \"message\", \"created_at\" FROM \"op_logs\" WHERE \"operation_id\" = ? ORDER BY \"id\""), operationID)
	return out, err
}

// MemStore bewaart in het geheugen; voor tests en voor draaien zonder database.
type MemStore struct {
	mu        sync.Mutex
	seq       int64
	operation map[string]Operation
	opStep    map[string]OpStep
	opLog     map[string]OpLog
}

// NewMemStore maakt een lege MemStore.
func NewMemStore() *MemStore {
	return &MemStore{
		operation: map[string]Operation{},
		opStep:    map[string]OpStep{},
		opLog:     map[string]OpLog{},
	}
}

// checkOperationLen weigert te lange tekst, net als de database (VARCHAR-lengte uit spec.yaml).
func checkOperationLen(v *Operation) error {
	if n := utf8.RuneCountInString(v.ID); n > 36 {
		return fmt.Errorf("Error 1406 (22001): Data too long for column 'id' (%d characters, column allows 36)", n)
	}
	if n := utf8.RuneCountInString(v.Type); n > 40 {
		return fmt.Errorf("Error 1406 (22001): Data too long for column 'op_type' (%d characters, column allows 40)", n)
	}
	if n := utf8.RuneCountInString(v.Status); n > 20 {
		return fmt.Errorf("Error 1406 (22001): Data too long for column 'status' (%d characters, column allows 20)", n)
	}
	return nil
}

func (m *MemStore) ListOperation(ctx context.Context, limit, offset int) ([]Operation, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	all := m.sortedOperation()
	out := []Operation{}
	for i := offset; i < len(all) && len(out) < limit; i++ {
		out = append(out, all[i])
	}
	return out, nil
}

func (m *MemStore) CountOperation(ctx context.Context) (int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(m.operation), nil
}

func (m *MemStore) GetOperation(ctx context.Context, iD string) (Operation, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	v, ok := m.operation[iD]
	if !ok {
		return Operation{}, ErrNotFound
	}
	return v, nil
}

func (m *MemStore) CreateOperation(ctx context.Context, v *Operation) error {
	if err := checkOperationLen(v); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.operation[v.ID] = *v
	return nil
}

func (m *MemStore) UpdateOperation(ctx context.Context, v *Operation) error {
	if err := checkOperationLen(v); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.operation[v.ID]; !ok {
		return ErrNotFound
	}
	m.operation[v.ID] = *v
	return nil
}

func (m *MemStore) ListOperationsByStatus(ctx context.Context, status string) ([]Operation, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := []Operation{}
	for _, v := range m.sortedOperationBy(func(a, b Operation) bool { return a.ID < b.ID }) {
		if v.Status == status {
			out = append(out, v)
		}
	}
	return out, nil
}

func (m *MemStore) sortedOperation() []Operation {
	return m.sortedOperationBy(func(a, b Operation) bool { return a.ID < b.ID })
}

func (m *MemStore) sortedOperationBy(less func(a, b Operation) bool) []Operation {
	out := make([]Operation, 0, len(m.operation))
	for _, v := range m.operation {
		out = append(out, v)
	}
	sort.SliceStable(out, func(i, j int) bool { return less(out[i], out[j]) })
	return out
}

// checkOpStepLen weigert te lange tekst, net als de database (VARCHAR-lengte uit spec.yaml).
func checkOpStepLen(v *OpStep) error {
	if n := utf8.RuneCountInString(v.ID); n > 36 {
		return fmt.Errorf("Error 1406 (22001): Data too long for column 'id' (%d characters, column allows 36)", n)
	}
	if n := utf8.RuneCountInString(v.OperationID); n > 36 {
		return fmt.Errorf("Error 1406 (22001): Data too long for column 'operation_id' (%d characters, column allows 36)", n)
	}
	if n := utf8.RuneCountInString(v.Name); n > 60 {
		return fmt.Errorf("Error 1406 (22001): Data too long for column 'name' (%d characters, column allows 60)", n)
	}
	if n := utf8.RuneCountInString(v.Status); n > 20 {
		return fmt.Errorf("Error 1406 (22001): Data too long for column 'status' (%d characters, column allows 20)", n)
	}
	return nil
}

func (m *MemStore) GetOpStep(ctx context.Context, iD string) (OpStep, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	v, ok := m.opStep[iD]
	if !ok {
		return OpStep{}, ErrNotFound
	}
	return v, nil
}

func (m *MemStore) CreateOpStep(ctx context.Context, v *OpStep) error {
	if err := checkOpStepLen(v); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.opStep[v.ID] = *v
	return nil
}

func (m *MemStore) UpdateOpStep(ctx context.Context, v *OpStep) error {
	if err := checkOpStepLen(v); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.opStep[v.ID]; !ok {
		return ErrNotFound
	}
	m.opStep[v.ID] = *v
	return nil
}

func (m *MemStore) ListStepsByOperation(ctx context.Context, operationID string) ([]OpStep, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := []OpStep{}
	for _, v := range m.sortedOpStepBy(func(a, b OpStep) bool { return a.Seq < b.Seq }) {
		if v.OperationID == operationID {
			out = append(out, v)
		}
	}
	return out, nil
}

func (m *MemStore) sortedOpStep() []OpStep {
	return m.sortedOpStepBy(func(a, b OpStep) bool { return a.ID < b.ID })
}

func (m *MemStore) sortedOpStepBy(less func(a, b OpStep) bool) []OpStep {
	out := make([]OpStep, 0, len(m.opStep))
	for _, v := range m.opStep {
		out = append(out, v)
	}
	sort.SliceStable(out, func(i, j int) bool { return less(out[i], out[j]) })
	return out
}

// checkOpLogLen weigert te lange tekst, net als de database (VARCHAR-lengte uit spec.yaml).
func checkOpLogLen(v *OpLog) error {
	if n := utf8.RuneCountInString(v.ID); n > 36 {
		return fmt.Errorf("Error 1406 (22001): Data too long for column 'id' (%d characters, column allows 36)", n)
	}
	if n := utf8.RuneCountInString(v.OperationID); n > 36 {
		return fmt.Errorf("Error 1406 (22001): Data too long for column 'operation_id' (%d characters, column allows 36)", n)
	}
	if n := utf8.RuneCountInString(v.Level); n > 10 {
		return fmt.Errorf("Error 1406 (22001): Data too long for column 'level' (%d characters, column allows 10)", n)
	}
	return nil
}

func (m *MemStore) GetOpLog(ctx context.Context, iD string) (OpLog, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	v, ok := m.opLog[iD]
	if !ok {
		return OpLog{}, ErrNotFound
	}
	return v, nil
}

func (m *MemStore) CreateOpLog(ctx context.Context, v *OpLog) error {
	if err := checkOpLogLen(v); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.opLog[v.ID] = *v
	return nil
}

func (m *MemStore) DeleteOpLog(ctx context.Context, iD string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.opLog[iD]; !ok {
		return ErrNotFound
	}
	delete(m.opLog, iD)
	return nil
}

func (m *MemStore) ListLogsByOperation(ctx context.Context, operationID string) ([]OpLog, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := []OpLog{}
	for _, v := range m.sortedOpLogBy(func(a, b OpLog) bool { return a.ID < b.ID }) {
		if v.OperationID == operationID {
			out = append(out, v)
		}
	}
	return out, nil
}

func (m *MemStore) sortedOpLog() []OpLog {
	return m.sortedOpLogBy(func(a, b OpLog) bool { return a.ID < b.ID })
}

func (m *MemStore) sortedOpLogBy(less func(a, b OpLog) bool) []OpLog {
	out := make([]OpLog, 0, len(m.opLog))
	for _, v := range m.opLog {
		out = append(out, v)
	}
	sort.SliceStable(out, func(i, j int) bool { return less(out[i], out[j]) })
	return out
}

var (
	_ Store = (*SQLStore)(nil)
	_ Store = (*MemStore)(nil)
)
