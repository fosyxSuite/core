package moddb

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"fosyx-platform/platform"
)

var t0 = time.Date(2026, 12, 8, 10, 0, 0, 0, time.UTC)

type fixture struct {
	t   *testing.T
	env Env
	fa  *FakeAdmin
	rt  Runtime
	ctx context.Context
	svc Service
}

func newFixture(t *testing.T) *fixture {
	fa := &FakeAdmin{}
	rt := Runtime{Admin: fa, Addr: "10.0.0.9:5433"}
	env := NewTestEnv(t0)
	return &fixture{t: t, env: env, fa: fa, rt: rt, ctx: WithRuntime(context.Background(), rt), svc: rt.Service(env)}
}

func (f *fixture) record(module string) ModuleDatabase {
	f.t.Helper()
	r, err := f.env.Store.GetModuleDatabaseByModule(context.Background(), module)
	if err != nil {
		f.t.Fatalf("record %s: %v", module, err)
	}
	return r
}

func (f *fixture) ensureActive(module string) {
	f.t.Helper()
	if _, err := f.svc.EnsureDatabase(f.ctx, module); err != nil {
		f.t.Fatal(err)
	}
	if err := f.svc.ConfirmDatabase(f.ctx, module); err != nil {
		f.t.Fatal(err)
	}
}

func (f *fixture) del(naam, actie string, bevestig bool) error {
	return RemoveModuleDatabase(f.ctx, f.env, platform.Principal{Role: "admin"},
		RemoveModuleDatabaseRequest{Naam: naam, Actie: actie, Bevestig: bevestig})
}

func joined(f *FakeAdmin) string { return strings.Join(f.Executed(), "\n") }

func TestEnsureCreatesDatabaseAndRoleAndReturnsOwnDSN(t *testing.T) {
	f := newFixture(t)
	dsn, err := f.svc.EnsureDatabase(f.ctx, "FosyxLog")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(dsn, "postgres://fosyx_fosyxlog:") || !strings.HasSuffix(dsn, "@10.0.0.9:5433/fosyx_fosyxlog?sslmode=prefer") {
		t.Fatalf("dsn: %s", dsn)
	}
	pw := strings.TrimPrefix(strings.SplitN(dsn, "@", 2)[0], "postgres://fosyx_fosyxlog:")
	if len(pw) != PasswordLength {
		t.Errorf("wachtwoord van %d tekens", len(pw))
	}
	got := joined(f.fa)
	for _, part := range []string{`CREATE ROLE "fosyx_fosyxlog"`, `CREATE DATABASE "fosyx_fosyxlog"`, `FROM ` + pgEveryone, `TO "fosyx_fosyxlog"`} {
		if !strings.Contains(got, part) {
			t.Errorf("ontbreekt %q in:\n%s", part, got)
		}
	}
	r := f.record("fosyxlog")
	if r.Status != StatusInstalleren || !r.Fresh || r.DBName != "fosyx_fosyxlog" || r.RoleName != "fosyx_fosyxlog" {
		t.Fatalf("%+v", r)
	}
}

func TestEnsureNeverOverwritesAnActiveDatabase(t *testing.T) {
	f := newFixture(t)
	f.ensureActive("log")
	before := len(f.fa.Executed())
	if _, err := f.svc.EnsureDatabase(f.ctx, "log"); !errors.Is(err, ErrDatabaseExists) {
		t.Fatalf("verwacht ErrDatabaseExists: %v", err)
	}
	if len(f.fa.Executed()) != before || f.record("log").Status != StatusActief {
		t.Fatal("er mag niets zijn gewijzigd")
	}
}

func TestEnsureReusesKeptDatabaseWithNewPassword(t *testing.T) {
	f := newFixture(t)
	f.ensureActive("log")
	if err := f.svc.ReleaseDatabase(f.ctx, "log"); err != nil {
		t.Fatal(err)
	}
	f.fa.mu.Lock()
	f.fa.stmts = nil
	f.fa.mu.Unlock()
	dsn, err := f.svc.EnsureDatabase(f.ctx, "log")
	if err != nil {
		t.Fatal(err)
	}
	got := joined(f.fa)
	if !strings.Contains(got, `ALTER ROLE "fosyx_log" LOGIN PASSWORD`) || strings.Contains(got, "CREATE") || strings.Contains(got, "DROP") {
		t.Fatalf("hergebruik:\n%s", got)
	}
	if !strings.HasPrefix(dsn, "postgres://fosyx_log:") {
		t.Fatal(dsn)
	}
	if r := f.record("log"); r.Status != StatusInstalleren || r.Fresh {
		t.Fatalf("%+v", r)
	}
}

func TestEnsureFailureCleansUpWhatWasCreated(t *testing.T) {
	f := newFixture(t)
	f.fa.FailContains = "CREATE DATABASE"
	if _, err := f.svc.EnsureDatabase(f.ctx, "log"); !errors.Is(err, ErrAdminFailed) {
		t.Fatalf("verwacht ErrAdminFailed: %v", err)
	}
	if !strings.Contains(joined(f.fa), `DROP ROLE IF EXISTS "fosyx_log"`) {
		t.Fatalf("rol niet opgeruimd:\n%s", joined(f.fa))
	}
	if _, err := f.env.Store.GetModuleDatabaseByModule(context.Background(), "log"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("record moet weg zijn: %v", err)
	}
}

func TestEnsureExistingRoleIsConflictAndNotDropped(t *testing.T) {
	f := newFixture(t)
	f.fa.FailContains = "CREATE ROLE"
	f.fa.FailWith = ErrObjectExists
	if _, err := f.svc.EnsureDatabase(f.ctx, "log"); !errors.Is(err, ErrDatabaseExists) {
		t.Fatalf("verwacht ErrDatabaseExists: %v", err)
	}
	if strings.Contains(joined(f.fa), "DROP") {
		t.Fatalf("een bestaand object mag niet worden verwijderd:\n%s", joined(f.fa))
	}
}

func TestEnsureWithoutAdminFails(t *testing.T) {
	f := newFixture(t)
	svc := Runtime{}.Service(f.env)
	if _, err := svc.EnsureDatabase(f.ctx, "log"); !errors.Is(err, ErrAdminFailed) || svc.Configured() {
		t.Fatalf("%v", err)
	}
}

func TestReleaseOfUnconfirmedFreshDatabaseDropsIt(t *testing.T) {
	f := newFixture(t)
	if _, err := f.svc.EnsureDatabase(f.ctx, "log"); err != nil {
		t.Fatal(err)
	}
	if err := f.svc.ReleaseDatabase(f.ctx, "log"); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(joined(f.fa), `DROP DATABASE IF EXISTS "fosyx_log"`) {
		t.Fatal(joined(f.fa))
	}
	if _, err := f.env.Store.GetModuleDatabaseByModule(context.Background(), "log"); !errors.Is(err, ErrNotFound) {
		t.Fatal("record moet weg zijn")
	}
	if err := f.svc.ReleaseDatabase(f.ctx, "bestaat-niet"); err != nil {
		t.Errorf("geen record is geen fout: %v", err)
	}
}

func TestKeepOnlyRevokesRoleAndKeepsData(t *testing.T) {
	f := newFixture(t)
	f.ensureActive("log")
	if err := f.del("log", "bewaren", true); err != nil {
		t.Fatal(err)
	}
	got := joined(f.fa)
	if !strings.Contains(got, `ALTER ROLE "fosyx_log" NOLOGIN`) || strings.Contains(got, "DROP DATABASE") {
		t.Fatalf("bewaren:\n%s", got)
	}
	if f.record("log").Status != StatusBewaard {
		t.Fatal("status moet bewaard zijn")
	}
}

func TestDeleteDropsDatabaseAndRole(t *testing.T) {
	f := newFixture(t)
	f.ensureActive("log")
	if err := f.del("log", "verwijderen", true); err != nil {
		t.Fatal(err)
	}
	got := joined(f.fa)
	if !strings.Contains(got, `DROP DATABASE IF EXISTS "fosyx_log"`) || !strings.Contains(got, `DROP ROLE IF EXISTS "fosyx_log"`) {
		t.Fatal(got)
	}
	if _, err := f.env.Store.GetModuleDatabaseByModule(context.Background(), "log"); !errors.Is(err, ErrNotFound) {
		t.Fatal("record moet weg zijn")
	}
}

func TestDeleteWithoutConfirmationDoesNothing(t *testing.T) {
	f := newFixture(t)
	f.ensureActive("log")
	before := len(f.fa.Executed())
	if err := f.del("log", "verwijderen", false); !errors.Is(err, ErrNotConfirmed) {
		t.Fatalf("verwacht ErrNotConfirmed: %v", err)
	}
	if err := f.del("log", "weg", true); !errors.Is(err, ErrInvalidAction) {
		t.Fatalf("verwacht ErrInvalidAction: %v", err)
	}
	if len(f.fa.Executed()) != before || f.record("log").Status != StatusActief {
		t.Fatal("er mag niets zijn gewijzigd")
	}
}

func TestDeleteUnknownModuleIsNotFound(t *testing.T) {
	f := newFixture(t)
	if err := f.del("onbekend", "bewaren", true); !errors.Is(err, ErrNotFound) {
		t.Fatalf("verwacht ErrNotFound: %v", err)
	}
}

func reserve(f *fixture, naam string) (DatabaseView, error) {
	return ReserveDatabase(f.ctx, f.env, platform.Principal{Role: "admin"}, ReserveDatabaseRequest{Naam: naam})
}

func TestReserveCreatesRecordOnlyWithoutSQLOrSecrets(t *testing.T) {
	f := newFixture(t)
	v, err := reserve(f, "FosyxLog")
	if err != nil {
		t.Fatal(err)
	}
	if v != (DatabaseView{Module: "fosyxlog", Database: "fosyx_fosyxlog", Role: "fosyx_fosyxlog", Status: StatusInstalleren}) {
		t.Fatalf("%+v", v)
	}
	if len(f.fa.Executed()) != 0 {
		t.Fatal("reserveren voert geen SQL uit")
	}
	if v2, err := reserve(f, "fosyxlog"); err != nil || v2 != v {
		t.Fatalf("tweede keer moet idempotent zijn: %+v %v", v2, err)
	}
}

func TestReserveRejectsActiveAndInvalid(t *testing.T) {
	f := newFixture(t)
	f.ensureActive("log")
	if _, err := reserve(f, "log"); !errors.Is(err, ErrDatabaseExists) {
		t.Fatalf("verwacht ErrDatabaseExists: %v", err)
	}
	if _, err := reserve(f, "***"); !errors.Is(err, ErrInvalidModule) {
		t.Fatalf("verwacht ErrInvalidModule: %v", err)
	}
}

func TestReserveKeptDatabaseMakesItReusable(t *testing.T) {
	f := newFixture(t)
	f.ensureActive("log")
	if err := f.del("log", "bewaren", true); err != nil {
		t.Fatal(err)
	}
	v, err := reserve(f, "log")
	if err != nil || v.Status != StatusInstalleren || f.record("log").Fresh {
		t.Fatalf("%+v %v", v, err)
	}
}
