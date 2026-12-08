package sqlconsole

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	_ "github.com/jackc/pgx/v5/stdlib" // registreert de driver "pgx"
)

// PGXOpener is de echte Opener: pgx via database/sql (PostgreSQL-protocol).
type PGXOpener struct{}

type pgxExec struct{ db *sql.DB }

// Open maakt een kleine pool (max 3 open, 1 idle, levensduur 5 min, idle 2 min) en controleert met een ping (time-out 20 s)
// of een host uit de DSN bereikbaar is; bij een fout de pool sluiten en de fout teruggeven.
// Neem over uit referentie/fosyxdbm/features/sqlconsole/pgx.go: PGXOpener.Open.
func (PGXOpener) Open(ctx context.Context, dsn string) (Executor, error) {
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(3)
	db.SetMaxIdleConns(1)
	db.SetConnMaxLifetime(5 * time.Minute)
	db.SetConnMaxIdleTime(2 * time.Minute)
	pctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	if err := db.PingContext(pctx); err != nil {
		_ = db.Close()
		return nil, err
	}
	return &pgxExec{db: db}, nil
}

// Close sluit de pool.
func (e *pgxExec) Close() error { return e.db.Close() }

// Query voert q uit en geeft hoogstens maxRows rijen. Is IsReadOnlySQL(q) false en bevat q geen "returning"
// (hoofdletterongevoelig): db.ExecContext en RawResult{Columns: []string{}, Rows: [][]any{}, Affected: RowsAffected}. Anders
// db.QueryContext en lees de rijen (kolomnamen, waarden via FormatCell); bij het bereiken van maxRows wordt de query
// geannuleerd en de rest genegeerd. Bij een verbindingsfout (geen *pgconn.PgError, ctx nog niet afgelopen) en een
// leesstatement één nieuwe poging. Geen read-only transactie nodig: de console is alleen voor admin.
// Neem over uit referentie/fosyxdbm/features/sqlconsole/pgx.go: Query, once en readRows; zonder de readOnly-parameter.
func (e *pgxExec) Query(ctx context.Context, q string, maxRows int) (RawResult, error) {
	res, err := e.once(ctx, q, maxRows)
	var pg *pgconn.PgError
	if err != nil && !errors.As(err, &pg) && ctx.Err() == nil && IsReadOnlySQL(q) {
		return e.once(ctx, q, maxRows)
	}
	return res, err
}

// once voert q één keer uit (zie Query).
func (e *pgxExec) once(ctx context.Context, q string, maxRows int) (RawResult, error) {
	qctx, cancel := context.WithCancel(ctx)
	defer cancel()
	if !IsReadOnlySQL(q) && !strings.Contains(strings.ToLower(q), "returning") {
		r, err := e.db.ExecContext(qctx, q)
		if err != nil {
			return RawResult{}, err
		}
		n, _ := r.RowsAffected()
		return RawResult{Columns: []string{}, Rows: [][]any{}, Affected: n}, nil
	}
	rows, err := e.db.QueryContext(qctx, q)
	if err != nil {
		return RawResult{}, err
	}
	return readRows(rows, maxRows, cancel)
}

// readRows leest hoogstens maxRows rijen; bij het bereiken van de grens wordt de query geannuleerd.
func readRows(rows *sql.Rows, maxRows int, cancel context.CancelFunc) (RawResult, error) {
	cols, err := rows.Columns()
	if err != nil {
		_ = rows.Close()
		return RawResult{}, err
	}
	out := RawResult{Columns: cols, Rows: [][]any{}}
	if maxRows <= 0 {
		cancel()
		_ = rows.Close()
		return out, nil
	}
	for rows.Next() {
		vals := make([]any, len(cols))
		ptrs := make([]any, len(cols))
		for i := range vals {
			ptrs[i] = &vals[i]
		}
		if err := rows.Scan(ptrs...); err != nil {
			_ = rows.Close()
			return RawResult{}, err
		}
		for i := range vals {
			vals[i] = FormatCell(vals[i])
		}
		out.Rows = append(out.Rows, vals)
		if len(out.Rows) >= maxRows {
			cancel()
			_ = rows.Close()
			return out, nil
		}
	}
	err = rows.Err()
	_ = rows.Close()
	return out, err
}
