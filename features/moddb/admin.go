package moddb

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"sync"

	"github.com/jackc/pgx/v5/pgconn"
)

// SQLAdmin voert beheer-SQL uit op de YugabyteDB-node. Bestaat een object al, geef dan ErrObjectExists terug.
// Fouten mogen nooit de SQL-tekst bevatten (daar staat het wachtwoord in).
type SQLAdmin interface {
	Exec(ctx context.Context, sql string) error
}

// PGAdmin is de echte SQLAdmin op een beheerverbinding.
type PGAdmin struct{ DB *sql.DB }

// Exec voert q uit. De PostgreSQL-codes 42710 (rol bestaat) en 42P04 (database bestaat) worden ErrObjectExists.
func (a PGAdmin) Exec(ctx context.Context, q string) error {
	_, err := a.DB.ExecContext(ctx, q)
	var pe *pgconn.PgError
	if errors.As(err, &pe) {
		if pe.Code == "42710" || pe.Code == "42P04" {
			return ErrObjectExists
		}
		return fmt.Errorf("%s (%s)", pe.Message, pe.Code)
	}
	return err
}

// FakeAdmin is de nep-SQLAdmin voor tests: hij onthoudt alle opdrachten.
type FakeAdmin struct {
	mu           sync.Mutex
	stmts        []string
	FailContains string // opdrachten met deze tekst mislukken (leeg = nooit)
	FailWith     error  // fout bij mislukken; nil geeft een standaardfout
}

// Exec onthoudt q en faalt als q FailContains bevat.
func (f *FakeAdmin) Exec(_ context.Context, q string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.stmts = append(f.stmts, q)
	if f.FailContains != "" && strings.Contains(q, f.FailContains) {
		if f.FailWith != nil {
			return f.FailWith
		}
		return errors.New("beheerfout")
	}
	return nil
}

// Executed geeft alle uitgevoerde opdrachten in volgorde.
func (f *FakeAdmin) Executed() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string{}, f.stmts...)
}
