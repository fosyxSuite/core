package settings

import (
	"context"
	"database/sql"
	"errors"
	"sync"

	"github.com/jmoiron/sqlx"
)

// SQLRepo bewaart de instelling in platform_settings (id = 1).
type SQLRepo struct{ db *sqlx.DB }

func NewSQLRepo(db *sqlx.DB) *SQLRepo { return &SQLRepo{db: db} }

type row struct {
	LocalStorage bool   `db:"local_storage"`
	LocalLogging bool   `db:"local_logging"`
	Edition      string `db:"edition"`
}

func (r *SQLRepo) Load(ctx context.Context) (Settings, error) {
	var v row
	err := r.db.GetContext(ctx, &v, "SELECT local_storage, local_logging, edition FROM platform_settings WHERE id = 1")
	if errors.Is(err, sql.ErrNoRows) {
		return Defaults(), nil
	}
	if err != nil {
		return Settings{}, err
	}
	return Settings{LocalStorage: v.LocalStorage, LocalLogging: v.LocalLogging, Edition: v.Edition}, nil
}

func (r *SQLRepo) Save(ctx context.Context, s Settings) error {
	_, err := r.db.ExecContext(ctx, `INSERT INTO platform_settings (id, local_storage, local_logging, edition)
VALUES (1, $1, $2, $3) ON CONFLICT (id) DO UPDATE SET local_storage = EXCLUDED.local_storage,
local_logging = EXCLUDED.local_logging, edition = EXCLUDED.edition`, s.LocalStorage, s.LocalLogging, s.Edition)
	return err
}

// MemRepo is de geheugenopslag (zonder database en in tests).
type MemRepo struct {
	mu sync.Mutex
	s  Settings
}

func NewMemRepo() *MemRepo { return &MemRepo{s: Defaults()} }

func (m *MemRepo) Load(context.Context) (Settings, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.s, nil
}

func (m *MemRepo) Save(_ context.Context, s Settings) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.s = s
	return nil
}
