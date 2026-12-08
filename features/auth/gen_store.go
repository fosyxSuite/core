// Code gegenereerd door DevTeam2 uit spec.yaml. NIET MET DE HAND WIJZIGEN: pas de spec aan.

package auth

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
	ListUser(ctx context.Context, limit, offset int) ([]User, error)
	CountUser(ctx context.Context) (int, error)
	GetUser(ctx context.Context, iD int64) (User, error)
	CreateUser(ctx context.Context, v *User) error
	UpdateUser(ctx context.Context, v *User) error
	DeleteUser(ctx context.Context, iD int64) error
	GetUserByUsername(ctx context.Context, username string) (User, error)
	GetUserByEmail(ctx context.Context, email string) (User, error)
	ListUsersByRole(ctx context.Context, role string) ([]User, error)
	ListUsersByTenant(ctx context.Context, tenantID int64) ([]User, error)
	ListUsersByTenantRole(ctx context.Context, tenantID int64, role string) ([]User, error)
	GetUserByTenantUsername(ctx context.Context, tenantID int64, username string) (User, error)
	GetUserByTenantEmail(ctx context.Context, tenantID int64, email string) (User, error)
	GetApiKey(ctx context.Context, iD int64) (ApiKey, error)
	CreateApiKey(ctx context.Context, v *ApiKey) error
	UpdateApiKey(ctx context.Context, v *ApiKey) error
	ListApiKeysByUser(ctx context.Context, userID int64) ([]ApiKey, error)
	GetApiKeyByHash(ctx context.Context, keyHash string) (ApiKey, error)
}

// SQLStore bewaart in PostgreSQL via sqlx.
type SQLStore struct {
	db *sqlx.DB
}

// NewSQLStore maakt een SQLStore.
func NewSQLStore(db *sqlx.DB) *SQLStore {
	return &SQLStore{db: db}
}

func (s *SQLStore) ListUser(ctx context.Context, limit, offset int) ([]User, error) {
	out := []User{}
	err := s.db.SelectContext(ctx, &out, s.db.Rebind("SELECT \"id\", \"tenant_id\", \"username\", \"email\", \"password_hash\", \"role\", \"blocked\", \"created_at\" FROM \"users\" ORDER BY \"id\" LIMIT ? OFFSET ?"), limit, offset)
	return out, err
}

func (s *SQLStore) CountUser(ctx context.Context) (int, error) {
	var n int
	err := s.db.GetContext(ctx, &n, s.db.Rebind("SELECT COUNT(*) FROM \"users\""))
	return n, err
}

func (s *SQLStore) GetUser(ctx context.Context, iD int64) (User, error) {
	var v User
	err := s.db.GetContext(ctx, &v, s.db.Rebind("SELECT \"id\", \"tenant_id\", \"username\", \"email\", \"password_hash\", \"role\", \"blocked\", \"created_at\" FROM \"users\" WHERE \"id\" = ?"), iD)
	if errors.Is(err, sql.ErrNoRows) {
		return v, ErrNotFound
	}
	return v, err
}

func (s *SQLStore) CreateUser(ctx context.Context, v *User) error {
	return s.db.QueryRowxContext(ctx, s.db.Rebind("INSERT INTO \"users\" (\"tenant_id\", \"username\", \"email\", \"password_hash\", \"role\", \"blocked\", \"created_at\") VALUES (?, ?, ?, ?, ?, ?, ?) RETURNING \"id\""), v.TenantID, v.Username, v.Email, v.PasswordHash, v.Role, v.Blocked, v.CreatedAt).Scan(&v.ID)
}

func (s *SQLStore) UpdateUser(ctx context.Context, v *User) error {
	if _, err := s.GetUser(ctx, v.ID); err != nil {
		return err
	}
	_, err := s.db.ExecContext(ctx, s.db.Rebind("UPDATE \"users\" SET \"tenant_id\" = ?, \"username\" = ?, \"email\" = ?, \"password_hash\" = ?, \"role\" = ?, \"blocked\" = ?, \"created_at\" = ? WHERE \"id\" = ?"), v.TenantID, v.Username, v.Email, v.PasswordHash, v.Role, v.Blocked, v.CreatedAt, v.ID)
	return err
}

func (s *SQLStore) DeleteUser(ctx context.Context, iD int64) error {
	res, err := s.db.ExecContext(ctx, s.db.Rebind("DELETE FROM \"users\" WHERE \"id\" = ?"), iD)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *SQLStore) GetUserByUsername(ctx context.Context, username string) (User, error) {
	var v User
	err := s.db.GetContext(ctx, &v, s.db.Rebind("SELECT \"id\", \"tenant_id\", \"username\", \"email\", \"password_hash\", \"role\", \"blocked\", \"created_at\" FROM \"users\" WHERE \"username\" = ? ORDER BY \"id\" LIMIT 1"), username)
	if errors.Is(err, sql.ErrNoRows) {
		return v, ErrNotFound
	}
	return v, err
}

func (s *SQLStore) GetUserByEmail(ctx context.Context, email string) (User, error) {
	var v User
	err := s.db.GetContext(ctx, &v, s.db.Rebind("SELECT \"id\", \"tenant_id\", \"username\", \"email\", \"password_hash\", \"role\", \"blocked\", \"created_at\" FROM \"users\" WHERE \"email\" = ? ORDER BY \"id\" LIMIT 1"), email)
	if errors.Is(err, sql.ErrNoRows) {
		return v, ErrNotFound
	}
	return v, err
}

func (s *SQLStore) ListUsersByRole(ctx context.Context, role string) ([]User, error) {
	out := []User{}
	err := s.db.SelectContext(ctx, &out, s.db.Rebind("SELECT \"id\", \"tenant_id\", \"username\", \"email\", \"password_hash\", \"role\", \"blocked\", \"created_at\" FROM \"users\" WHERE \"role\" = ? ORDER BY \"id\""), role)
	return out, err
}

func (s *SQLStore) ListUsersByTenant(ctx context.Context, tenantID int64) ([]User, error) {
	out := []User{}
	err := s.db.SelectContext(ctx, &out, s.db.Rebind("SELECT \"id\", \"tenant_id\", \"username\", \"email\", \"password_hash\", \"role\", \"blocked\", \"created_at\" FROM \"users\" WHERE \"tenant_id\" = ? ORDER BY \"id\""), tenantID)
	return out, err
}

func (s *SQLStore) ListUsersByTenantRole(ctx context.Context, tenantID int64, role string) ([]User, error) {
	out := []User{}
	err := s.db.SelectContext(ctx, &out, s.db.Rebind("SELECT \"id\", \"tenant_id\", \"username\", \"email\", \"password_hash\", \"role\", \"blocked\", \"created_at\" FROM \"users\" WHERE \"tenant_id\" = ? AND \"role\" = ? ORDER BY \"id\""), tenantID, role)
	return out, err
}

func (s *SQLStore) GetUserByTenantUsername(ctx context.Context, tenantID int64, username string) (User, error) {
	var v User
	err := s.db.GetContext(ctx, &v, s.db.Rebind("SELECT \"id\", \"tenant_id\", \"username\", \"email\", \"password_hash\", \"role\", \"blocked\", \"created_at\" FROM \"users\" WHERE \"tenant_id\" = ? AND \"username\" = ? ORDER BY \"id\" LIMIT 1"), tenantID, username)
	if errors.Is(err, sql.ErrNoRows) {
		return v, ErrNotFound
	}
	return v, err
}

func (s *SQLStore) GetUserByTenantEmail(ctx context.Context, tenantID int64, email string) (User, error) {
	var v User
	err := s.db.GetContext(ctx, &v, s.db.Rebind("SELECT \"id\", \"tenant_id\", \"username\", \"email\", \"password_hash\", \"role\", \"blocked\", \"created_at\" FROM \"users\" WHERE \"tenant_id\" = ? AND \"email\" = ? ORDER BY \"id\" LIMIT 1"), tenantID, email)
	if errors.Is(err, sql.ErrNoRows) {
		return v, ErrNotFound
	}
	return v, err
}

func (s *SQLStore) GetApiKey(ctx context.Context, iD int64) (ApiKey, error) {
	var v ApiKey
	err := s.db.GetContext(ctx, &v, s.db.Rebind("SELECT \"id\", \"tenant_id\", \"user_id\", \"name\", \"prefix\", \"key_hash\", \"revoked\", \"created_at\" FROM \"api_keys\" WHERE \"id\" = ?"), iD)
	if errors.Is(err, sql.ErrNoRows) {
		return v, ErrNotFound
	}
	return v, err
}

func (s *SQLStore) CreateApiKey(ctx context.Context, v *ApiKey) error {
	return s.db.QueryRowxContext(ctx, s.db.Rebind("INSERT INTO \"api_keys\" (\"tenant_id\", \"user_id\", \"name\", \"prefix\", \"key_hash\", \"revoked\", \"created_at\") VALUES (?, ?, ?, ?, ?, ?, ?) RETURNING \"id\""), v.TenantID, v.UserID, v.Name, v.Prefix, v.KeyHash, v.Revoked, v.CreatedAt).Scan(&v.ID)
}

func (s *SQLStore) UpdateApiKey(ctx context.Context, v *ApiKey) error {
	if _, err := s.GetApiKey(ctx, v.ID); err != nil {
		return err
	}
	_, err := s.db.ExecContext(ctx, s.db.Rebind("UPDATE \"api_keys\" SET \"tenant_id\" = ?, \"user_id\" = ?, \"name\" = ?, \"prefix\" = ?, \"key_hash\" = ?, \"revoked\" = ?, \"created_at\" = ? WHERE \"id\" = ?"), v.TenantID, v.UserID, v.Name, v.Prefix, v.KeyHash, v.Revoked, v.CreatedAt, v.ID)
	return err
}

func (s *SQLStore) ListApiKeysByUser(ctx context.Context, userID int64) ([]ApiKey, error) {
	out := []ApiKey{}
	err := s.db.SelectContext(ctx, &out, s.db.Rebind("SELECT \"id\", \"tenant_id\", \"user_id\", \"name\", \"prefix\", \"key_hash\", \"revoked\", \"created_at\" FROM \"api_keys\" WHERE \"user_id\" = ? ORDER BY \"id\""), userID)
	return out, err
}

func (s *SQLStore) GetApiKeyByHash(ctx context.Context, keyHash string) (ApiKey, error) {
	var v ApiKey
	err := s.db.GetContext(ctx, &v, s.db.Rebind("SELECT \"id\", \"tenant_id\", \"user_id\", \"name\", \"prefix\", \"key_hash\", \"revoked\", \"created_at\" FROM \"api_keys\" WHERE \"key_hash\" = ? ORDER BY \"id\" LIMIT 1"), keyHash)
	if errors.Is(err, sql.ErrNoRows) {
		return v, ErrNotFound
	}
	return v, err
}

// MemStore bewaart in het geheugen; voor tests en voor draaien zonder database.
type MemStore struct {
	mu     sync.Mutex
	seq    int64
	user   map[int64]User
	apiKey map[int64]ApiKey
}

// NewMemStore maakt een lege MemStore.
func NewMemStore() *MemStore {
	return &MemStore{
		user:   map[int64]User{},
		apiKey: map[int64]ApiKey{},
	}
}

// checkUserLen weigert te lange tekst, net als de database (VARCHAR-lengte uit spec.yaml).
func checkUserLen(v *User) error {
	if n := utf8.RuneCountInString(v.Username); n > 100 {
		return fmt.Errorf("Error 1406 (22001): Data too long for column 'username' (%d characters, column allows 100)", n)
	}
	if n := utf8.RuneCountInString(v.Email); n > 255 {
		return fmt.Errorf("Error 1406 (22001): Data too long for column 'email' (%d characters, column allows 255)", n)
	}
	if n := utf8.RuneCountInString(v.PasswordHash); n > 255 {
		return fmt.Errorf("Error 1406 (22001): Data too long for column 'password_hash' (%d characters, column allows 255)", n)
	}
	if n := utf8.RuneCountInString(v.Role); n > 20 {
		return fmt.Errorf("Error 1406 (22001): Data too long for column 'role' (%d characters, column allows 20)", n)
	}
	return nil
}

func (m *MemStore) ListUser(ctx context.Context, limit, offset int) ([]User, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	all := m.sortedUser()
	out := []User{}
	for i := offset; i < len(all) && len(out) < limit; i++ {
		out = append(out, all[i])
	}
	return out, nil
}

func (m *MemStore) CountUser(ctx context.Context) (int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(m.user), nil
}

func (m *MemStore) GetUser(ctx context.Context, iD int64) (User, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	v, ok := m.user[iD]
	if !ok {
		return User{}, ErrNotFound
	}
	return v, nil
}

func (m *MemStore) CreateUser(ctx context.Context, v *User) error {
	if err := checkUserLen(v); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.seq++
	v.ID = m.seq
	m.user[v.ID] = *v
	return nil
}

func (m *MemStore) UpdateUser(ctx context.Context, v *User) error {
	if err := checkUserLen(v); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.user[v.ID]; !ok {
		return ErrNotFound
	}
	m.user[v.ID] = *v
	return nil
}

func (m *MemStore) DeleteUser(ctx context.Context, iD int64) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.user[iD]; !ok {
		return ErrNotFound
	}
	delete(m.user, iD)
	return nil
}

func (m *MemStore) GetUserByUsername(ctx context.Context, username string) (User, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, v := range m.sortedUserBy(func(a, b User) bool { return a.ID < b.ID }) {
		if v.Username == username {
			return v, nil
		}
	}
	return User{}, ErrNotFound
}

func (m *MemStore) GetUserByEmail(ctx context.Context, email string) (User, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, v := range m.sortedUserBy(func(a, b User) bool { return a.ID < b.ID }) {
		if v.Email == email {
			return v, nil
		}
	}
	return User{}, ErrNotFound
}

func (m *MemStore) ListUsersByRole(ctx context.Context, role string) ([]User, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := []User{}
	for _, v := range m.sortedUserBy(func(a, b User) bool { return a.ID < b.ID }) {
		if v.Role == role {
			out = append(out, v)
		}
	}
	return out, nil
}

func (m *MemStore) ListUsersByTenant(ctx context.Context, tenantID int64) ([]User, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := []User{}
	for _, v := range m.sortedUserBy(func(a, b User) bool { return a.ID < b.ID }) {
		if v.TenantID == tenantID {
			out = append(out, v)
		}
	}
	return out, nil
}

func (m *MemStore) ListUsersByTenantRole(ctx context.Context, tenantID int64, role string) ([]User, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := []User{}
	for _, v := range m.sortedUserBy(func(a, b User) bool { return a.ID < b.ID }) {
		if v.TenantID == tenantID && v.Role == role {
			out = append(out, v)
		}
	}
	return out, nil
}

func (m *MemStore) GetUserByTenantUsername(ctx context.Context, tenantID int64, username string) (User, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, v := range m.sortedUserBy(func(a, b User) bool { return a.ID < b.ID }) {
		if v.TenantID == tenantID && v.Username == username {
			return v, nil
		}
	}
	return User{}, ErrNotFound
}

func (m *MemStore) GetUserByTenantEmail(ctx context.Context, tenantID int64, email string) (User, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, v := range m.sortedUserBy(func(a, b User) bool { return a.ID < b.ID }) {
		if v.TenantID == tenantID && v.Email == email {
			return v, nil
		}
	}
	return User{}, ErrNotFound
}

func (m *MemStore) sortedUser() []User {
	return m.sortedUserBy(func(a, b User) bool { return a.ID < b.ID })
}

func (m *MemStore) sortedUserBy(less func(a, b User) bool) []User {
	out := make([]User, 0, len(m.user))
	for _, v := range m.user {
		out = append(out, v)
	}
	sort.SliceStable(out, func(i, j int) bool { return less(out[i], out[j]) })
	return out
}

// checkApiKeyLen weigert te lange tekst, net als de database (VARCHAR-lengte uit spec.yaml).
func checkApiKeyLen(v *ApiKey) error {
	if n := utf8.RuneCountInString(v.Name); n > 64 {
		return fmt.Errorf("Error 1406 (22001): Data too long for column 'name' (%d characters, column allows 64)", n)
	}
	if n := utf8.RuneCountInString(v.Prefix); n > 16 {
		return fmt.Errorf("Error 1406 (22001): Data too long for column 'prefix' (%d characters, column allows 16)", n)
	}
	if n := utf8.RuneCountInString(v.KeyHash); n > 64 {
		return fmt.Errorf("Error 1406 (22001): Data too long for column 'key_hash' (%d characters, column allows 64)", n)
	}
	return nil
}

func (m *MemStore) GetApiKey(ctx context.Context, iD int64) (ApiKey, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	v, ok := m.apiKey[iD]
	if !ok {
		return ApiKey{}, ErrNotFound
	}
	return v, nil
}

func (m *MemStore) CreateApiKey(ctx context.Context, v *ApiKey) error {
	if err := checkApiKeyLen(v); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.seq++
	v.ID = m.seq
	m.apiKey[v.ID] = *v
	return nil
}

func (m *MemStore) UpdateApiKey(ctx context.Context, v *ApiKey) error {
	if err := checkApiKeyLen(v); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.apiKey[v.ID]; !ok {
		return ErrNotFound
	}
	m.apiKey[v.ID] = *v
	return nil
}

func (m *MemStore) ListApiKeysByUser(ctx context.Context, userID int64) ([]ApiKey, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := []ApiKey{}
	for _, v := range m.sortedApiKeyBy(func(a, b ApiKey) bool { return a.ID < b.ID }) {
		if v.UserID == userID {
			out = append(out, v)
		}
	}
	return out, nil
}

func (m *MemStore) GetApiKeyByHash(ctx context.Context, keyHash string) (ApiKey, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, v := range m.sortedApiKeyBy(func(a, b ApiKey) bool { return a.ID < b.ID }) {
		if v.KeyHash == keyHash {
			return v, nil
		}
	}
	return ApiKey{}, ErrNotFound
}

func (m *MemStore) sortedApiKey() []ApiKey {
	return m.sortedApiKeyBy(func(a, b ApiKey) bool { return a.ID < b.ID })
}

func (m *MemStore) sortedApiKeyBy(less func(a, b ApiKey) bool) []ApiKey {
	out := make([]ApiKey, 0, len(m.apiKey))
	for _, v := range m.apiKey {
		out = append(out, v)
	}
	sort.SliceStable(out, func(i, j int) bool { return less(out[i], out[j]) })
	return out
}

var (
	_ Store = (*SQLStore)(nil)
	_ Store = (*MemStore)(nil)
)
