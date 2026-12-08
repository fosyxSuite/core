package dbclusters

import (
	"context"
	"crypto/rand"
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"strings"

	"fosyx-platform/features/dbpct"
	"fosyx-platform/features/hosts"
	"fosyx-platform/platform"
)

// ProductionRuntime bouwt de echte Runtime: hostopslag van Core, pct via de dbpct-runner, pgx voor YSQL, crypto/rand.
func ProductionRuntime(deps platform.Deps, hostsRT hosts.Runtime) Runtime {
	var hs hosts.Store = hosts.NewMemStore()
	if deps.DB != nil {
		hs = hosts.NewSQLStore(deps.DB)
	}
	return Runtime{
		Hosts: hs, HostsRT: hostsRT, Power: newPctPower(), SQL: PGXAdmin{},
		Rand: func(n int) []byte {
			b := make([]byte, n)
			if _, err := rand.Read(b); err != nil {
				return nil // GenerateDBPassword geeft dan "" en provisionDatabase weigert
			}
			return b
		},
	}
}

// PctPower voert containeracties uit met `pct` via de runner van dbpct (dbpct.SystemRunner).
type PctPower struct {
	run func(ctx context.Context, conn hosts.Conn, argv []string) (out string, exit int, err error)
}

// Do voert op uit op container vmid. Vertaling: OpStart -> ["start", "<vmid>"], OpStop -> ["stop", "<vmid>"],
// OpDelete -> ["destroy", "<vmid>", "--purge"]. (1) dbpct.ValidVMID(vmid); fout: error. (2) p.run(...) met die argv.
// (3) Een fout of exitcode != 0 geeft een error met de (getrimde) uitvoer, zonder token. Onbekende op: error.
// Gebruik strconv.Itoa voor het vmid; er is geen shell.
func (p PctPower) Do(ctx context.Context, conn hosts.Conn, vmid int, op string) error {
	if err := dbpct.ValidVMID(vmid); err != nil {
		return err
	}
	id := strconv.Itoa(vmid)
	var argv []string
	switch op {
	case OpStart:
		argv = []string{"start", id}
	case OpStop:
		argv = []string{"stop", id}
	case OpDelete:
		argv = []string{"destroy", id, "--purge"}
	default:
		return fmt.Errorf("onbekende containeractie %q", op)
	}
	if p.run == nil {
		return errors.New("pct-runner is niet ingesteld")
	}
	out, exit, err := p.run(ctx, conn, argv)
	msg := scrubToken(strings.TrimSpace(out), conn)
	if err != nil {
		return fmt.Errorf("pct %s mislukt: %s", op, scrubToken(strings.TrimSpace(err.Error())+" "+msg, conn))
	}
	if exit != 0 {
		return fmt.Errorf("pct %s mislukt (exitcode %d): %s", op, exit, msg)
	}
	return nil
}

// scrubToken vervangt het geheim en de token-id van conn in s door "***".
func scrubToken(s string, conn hosts.Conn) string {
	for _, secret := range []string{conn.TokenSecret, conn.TokenID} {
		if secret != "" {
			s = strings.ReplaceAll(s, secret, "***")
		}
	}
	return s
}

// newPctPower maakt PctPower met run op basis van dbpct.SystemRunner{}.Run (maxOutput 4096; geef string(out) terug).
func newPctPower() PctPower {
	return PctPower{
		run: func(ctx context.Context, conn hosts.Conn, argv []string) (string, int, error) {
			out, exit, err := dbpct.SystemRunner{}.Run(ctx, conn, argv, 4096)
			return string(out), exit, err
		},
	}
}

// PGXAdmin is de echte YSQL-beheerder: pgx via database/sql, één korte verbinding per aanroep.
// Neem over uit referentie/fosyxdbm/features/install/db_real.go: PGXAdmin, YSQLDSN (open, Exec, Exists).
// Importeer _ "github.com/jackc/pgx/v5/stdlib". Het wachtwoord van een statement wordt nooit in een fout opgenomen.
type PGXAdmin struct{}

// Exec voert één statement uit op addr ("ip:poort").
func (PGXAdmin) Exec(ctx context.Context, addr, query string) error {
	dsn := url.URL{Scheme: "postgres", User: url.User("yugabyte"), Host: addr, Path: "/yugabyte",
		RawQuery: "sslmode=disable&connect_timeout=10"}
	db, err := sql.Open("pgx", dsn.String())
	if err != nil {
		return err
	}
	defer db.Close()
	_, err = db.ExecContext(ctx, query)
	return err
}

// Exists zegt of de SELECT minstens één rij geeft (sql.ErrNoRows is false, nil).
func (PGXAdmin) Exists(ctx context.Context, addr, query string, args ...any) (bool, error) {
	dsn := url.URL{Scheme: "postgres", User: url.User("yugabyte"), Host: addr, Path: "/yugabyte",
		RawQuery: "sslmode=disable&connect_timeout=10"}
	db, err := sql.Open("pgx", dsn.String())
	if err != nil {
		return false, err
	}
	defer db.Close()
	var one int
	err = db.QueryRowContext(ctx, query, args...).Scan(&one)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	return err == nil, err
}

var (
	_ = sql.ErrNoRows
	_ = errors.New
	_ = url.URL{}
)
