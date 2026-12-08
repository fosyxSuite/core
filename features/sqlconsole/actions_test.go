package sqlconsole

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	"fosyx-platform/features/audit"
	"fosyx-platform/features/dbclusters"
	"fosyx-platform/platform"
)

var t0 = time.Date(2026, 12, 8, 10, 0, 0, 0, time.UTC)

type call struct {
	sql         string
	max         int
	hasDeadline bool
}

type fakeExec struct {
	mu     sync.Mutex
	calls  []call
	raw    RawResult
	err    error
	block  bool
	closed bool
}

func (f *fakeExec) Query(ctx context.Context, q string, max int) (RawResult, error) {
	_, dl := ctx.Deadline()
	f.mu.Lock()
	f.calls = append(f.calls, call{q, max, dl})
	block, raw, err := f.block, f.raw, f.err
	f.mu.Unlock()
	if block {
		<-ctx.Done()
		return RawResult{}, ctx.Err()
	}
	return raw, err
}

func (f *fakeExec) Close() error { f.mu.Lock(); f.closed = true; f.mu.Unlock(); return nil }

type fakeOpener struct {
	dsns []string
	ex   *fakeExec
	err  error
}

func (o *fakeOpener) Open(_ context.Context, dsn string) (Executor, error) {
	o.dsns = append(o.dsns, dsn)
	if o.err != nil {
		return nil, o.err
	}
	return o.ex, nil
}

type auditLog struct {
	mu  sync.Mutex
	ins []audit.AuditEventInput
}

func (a *auditLog) add(_ context.Context, _ platform.Principal, in audit.AuditEventInput) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.ins = append(a.ins, in)
	return nil
}

var (
	admin  = platform.Principal{ID: 1, Username: "root", Role: "admin", TenantID: 1}
	admin2 = platform.Principal{ID: 2, Username: "eva", Role: "admin", TenantID: 1}
	alien  = platform.Principal{ID: 3, Username: "zed", Role: "admin", TenantID: 2}
)

func testRuntime(t *testing.T, nodes int, status string) (Runtime, *fakeOpener, *auditLog) {
	t.Helper()
	ctx := context.Background()
	cs := dbclusters.NewMemStore()
	c := dbclusters.Cluster{TenantID: 1, Name: "crm", NameLower: "crm", Status: status, Database: "app", DBUser: "app", PasswordCipher: "cipher", NodeCount: nodes}
	if err := cs.CreateCluster(ctx, &c); err != nil {
		t.Fatal(err)
	}
	for i := 1; i <= nodes; i++ {
		n := dbclusters.Node{ClusterID: c.ID, Seq: i, IP: fmt.Sprintf("10.0.0.%d", i)}
		if err := cs.CreateNode(ctx, &n); err != nil {
			t.Fatal(err)
		}
	}
	op := &fakeOpener{ex: &fakeExec{raw: RawResult{Columns: []string{"version"}, Rows: [][]any{{"PostgreSQL 11 YB"}}}}}
	al := &auditLog{}
	n := 0
	rt := Runtime{Clusters: cs, OpenSecret: func(tok string) (string, error) { return "pw-" + tok, nil }, Connector: op,
		Sessions: NewRegistry(), Audit: al.add, NewID: func() string { n++; return fmt.Sprintf("s%d", n) }, Idle: 15 * time.Minute}
	return rt, op, al
}

func setup(t *testing.T, nodes int, status string) (context.Context, Env, *fakeOpener, *auditLog, Runtime) {
	rt, op, al := testRuntime(t, nodes, status)
	return WithRuntime(context.Background(), rt), NewTestEnv(t0), op, al, rt
}

func open(t *testing.T, ctx context.Context, env Env, who platform.Principal) SessionView {
	t.Helper()
	v, err := OpenSession(ctx, env, who, OpenSessionRequest{Body: OpenInput{ClusterID: 1}})
	if err != nil {
		t.Fatalf("OpenSession: %v", err)
	}
	return v
}

func run(ctx context.Context, env Env, who platform.Principal, id, q string) (QueryResult, error) {
	return RunQuery(ctx, env, who, RunQueryRequest{ID: id, Body: QueryInput{SQL: q}})
}

func TestOpenSessionOnOneAndThreeNodes(t *testing.T) {
	for _, n := range []int{1, 3} {
		ctx, env, op, _, _ := setup(t, n, dbclusters.StatusRunning)
		v := open(t, ctx, env, admin)
		if v.ClusterID != 1 || v.Database != "app" || v.User != "app" || !v.ExpiresAt.Equal(t0.Add(15*time.Minute)) || v.ID == "" {
			t.Errorf("view %+v", v)
		}
		if dsn := op.dsns[0]; !strings.Contains(dsn, "app:pw-cipher@") || strings.Count(dsn, ":5433") != n {
			t.Errorf("n=%d dsn %q", n, dsn)
		}
		res, err := run(ctx, env, admin, v.ID, "SELECT version();")
		if err != nil || res.Status != StatusOK || res.RowCount != 1 || res.DurationMS < 0 || len(res.Columns) != 1 {
			t.Errorf("n=%d result %+v err %v", n, res, err)
		}
	}
}

func TestOpenSessionRefusals(t *testing.T) {
	ctx, env, _, _, _ := setup(t, 1, dbclusters.StatusStopped)
	if _, err := OpenSession(ctx, env, admin, OpenSessionRequest{Body: OpenInput{ClusterID: 1}}); !errors.Is(err, ErrClusterNotReady) {
		t.Errorf("stopped: %v", err)
	}
	if _, err := OpenSession(ctx, env, admin, OpenSessionRequest{Body: OpenInput{ClusterID: 99}}); !errors.Is(err, ErrNotFound) {
		t.Errorf("onbekend: %v", err)
	}
	if _, err := OpenSession(ctx, env, alien, OpenSessionRequest{Body: OpenInput{ClusterID: 1}}); !errors.Is(err, ErrNotFound) {
		t.Errorf("andere tenant: %v", err)
	}
	ctx, env, op, _, _ := setup(t, 1, dbclusters.StatusDegraded)
	if _, err := OpenSession(ctx, env, admin, OpenSessionRequest{Body: OpenInput{ClusterID: 1, User: "root"}}); !errors.Is(err, ErrInvalidTarget) {
		t.Errorf("slechte gebruiker: %v", err)
	}
	if _, err := OpenSession(ctx, env, admin, OpenSessionRequest{Body: OpenInput{ClusterID: 1, Database: "a-b"}}); !errors.Is(err, ErrInvalidTarget) {
		t.Errorf("slechte database: %v", err)
	}
	if len(op.dsns) != 0 {
		t.Errorf("geen verbinding bij een weigering: %v", op.dsns)
	}
	v, err := OpenSession(ctx, env, admin, OpenSessionRequest{Body: OpenInput{ClusterID: 1, User: "yugabyte", Database: "yugabyte"}})
	if err != nil || v.User != "yugabyte" || strings.Contains(op.dsns[0], "pw-") {
		t.Errorf("degraded + beheerdersgebruiker: %+v %v", v, err)
	}
}

func TestOpenFailureIs502AndHidesPassword(t *testing.T) {
	ctx, env, op, _, _ := setup(t, 1, dbclusters.StatusRunning)
	op.err = errors.New("dial failed using pw-cipher")
	_, err := OpenSession(ctx, env, admin, OpenSessionRequest{Body: OpenInput{ClusterID: 1}})
	if !errors.Is(err, ErrConnectFailed) || strings.Contains(err.Error(), "pw-cipher") {
		t.Errorf("err %v", err)
	}
}

func TestResultIsTruncatedAtLimit(t *testing.T) {
	ctx, env, op, _, _ := setup(t, 1, dbclusters.StatusRunning)
	var rows [][]any
	for i := 0; i < 1001; i++ {
		rows = append(rows, []any{i})
	}
	op.ex.raw = RawResult{Columns: []string{"n"}, Rows: rows}
	v := open(t, ctx, env, admin)
	res, _ := run(ctx, env, admin, v.ID, "SELECT n FROM big")
	if res.RowCount != 1000 || !res.Truncated || !strings.Contains(res.Message, "truncated") {
		t.Errorf("result %+v", res)
	}
	if c := op.ex.calls[0]; c.max != 1001 || !c.hasDeadline {
		t.Errorf("call %+v", c)
	}
}

func TestQueryStopsAtTimeout(t *testing.T) {
	ctx, env, op, al, _ := setup(t, 1, dbclusters.StatusRunning)
	op.ex.block = true
	v := open(t, ctx, env, admin)
	res, err := RunQuery(ctx, env, admin, RunQueryRequest{ID: v.ID, Body: QueryInput{SQL: "SELECT pg_sleep(60)", TimeoutSeconds: 1}})
	if err != nil || res.Status != StatusError || !strings.Contains(res.Error, "time limit") {
		t.Errorf("res %+v err %v", res, err)
	}
	if last := al.ins[len(al.ins)-1]; last.Action != ActionQuery || !strings.Contains(last.Detail, `"status":"ERROR"`) {
		t.Errorf("audit bij time-out: %+v", last)
	}
}

func TestSQLErrorIs200WithoutPassword(t *testing.T) {
	ctx, env, op, _, _ := setup(t, 1, dbclusters.StatusRunning)
	op.ex.err = errors.New(`ERROR: relation "x" does not exist (pw-cipher)`)
	v := open(t, ctx, env, admin)
	res, err := run(ctx, env, admin, v.ID, "SELECT * FROM x")
	if err != nil || res.Status != StatusError || !strings.Contains(res.Error, "does not exist") || strings.Contains(res.Error, "pw-cipher") {
		t.Errorf("res %+v err %v", res, err)
	}
	for _, q := range []string{"  ", strings.Repeat("a", MaxSQLLen+1)} {
		if _, err := run(ctx, env, admin, v.ID, q); !errors.Is(err, ErrInvalidSQL) {
			t.Errorf("ongeldige sql: %v", err)
		}
	}
}

func TestSessionsAreOwnedAndCloseIsIdempotent(t *testing.T) {
	ctx, env, op, al, _ := setup(t, 1, dbclusters.StatusRunning)
	v := open(t, ctx, env, admin)
	if _, err := run(ctx, env, admin2, v.ID, "SELECT 1"); !errors.Is(err, ErrNotFound) {
		t.Errorf("andere gebruiker: %v", err)
	}
	if err := CloseSession(ctx, env, admin2, CloseSessionRequest{ID: v.ID}); err != nil || op.ex.closed {
		t.Errorf("een ander mag niet sluiten: %v closed=%v", err, op.ex.closed)
	}
	if err := CloseSession(ctx, env, admin, CloseSessionRequest{ID: v.ID}); err != nil || !op.ex.closed {
		t.Errorf("sluiten: %v closed=%v", err, op.ex.closed)
	}
	if err := CloseSession(ctx, env, admin, CloseSessionRequest{ID: v.ID}); err != nil {
		t.Errorf("tweede keer moet niets doen: %v", err)
	}
	if _, err := run(ctx, env, admin, v.ID, "SELECT 1"); !errors.Is(err, ErrNotFound) {
		t.Errorf("na sluiten: %v", err)
	}
	var actions []string
	for _, in := range al.ins {
		actions = append(actions, in.Action)
	}
	if strings.Join(actions, ",") != "sqlconsole.open,sqlconsole.close" {
		t.Errorf("audit open en één keer sluiten: %v", actions)
	}
}

func TestSweepClosesIdleSessions(t *testing.T) {
	reg := NewRegistry()
	ex := &fakeExec{}
	who := platform.Principal{ID: 1, TenantID: 1}
	reg.Add(SessionInfo{ID: "s", UserID: 1, TenantID: 1}, ex, t0)
	if n := reg.Sweep(t0.Add(10*time.Minute), 15*time.Minute); n != 0 || ex.closed {
		t.Errorf("te vroeg: %d", n)
	}
	reg.Touch("s", who, t0.Add(10*time.Minute))
	if n := reg.Sweep(t0.Add(20*time.Minute), 15*time.Minute); n != 0 {
		t.Errorf("gebruik verlengt: %d", n)
	}
	if n := reg.Sweep(t0.Add(26*time.Minute), 15*time.Minute); n != 1 || !ex.closed {
		t.Errorf("sweep: %d", n)
	}
	if _, _, ok := reg.Touch("s", who, t0); ok {
		t.Error("opgeruimde sessie bestaat nog")
	}
}

func TestQueryAuditHasContextTruncatedSQLAndNoPassword(t *testing.T) {
	ctx, env, _, al, _ := setup(t, 1, dbclusters.StatusRunning)
	v := open(t, ctx, env, admin)
	sql := "CREATE ROLE x PASSWORD 'hunter2' -- pw-cipher " + strings.Repeat("y", 3000)
	if _, err := run(ctx, env, admin, v.ID, sql); err != nil {
		t.Fatal(err)
	}
	in := al.ins[len(al.ins)-1]
	var d map[string]any
	if err := json.Unmarshal([]byte(in.Detail), &d); err != nil {
		t.Fatal(err)
	}
	s, _ := d["sql"].(string)
	if in.Action != "sqlconsole.query" || in.EntityID != "1" || d["database"] != "app" || d["status"] != "OK" ||
		len([]rune(s)) != 1000 || strings.Contains(in.Detail, "hunter2") || strings.Contains(in.Detail, "pw-cipher") {
		t.Errorf("audit %+v", in)
	}
}

func seedHistory(t *testing.T, ctx context.Context, env Env, user int64, cluster int64) {
	t.Helper()
	h := ConsoleHistory{TenantID: 1, UserID: user, ClusterID: cluster, Database: "app", DBUser: "app", SQLText: "q", Status: StatusOK, CreatedAt: t0}
	if err := env.Store.CreateConsoleHistory(ctx, &h); err != nil {
		t.Fatal(err)
	}
}

func TestHistoryRecordedAndListedPerUserAndCluster(t *testing.T) {
	ctx, env, _, _, _ := setup(t, 1, dbclusters.StatusRunning)
	v := open(t, ctx, env, admin)
	if _, err := run(ctx, env, admin, v.ID, "SELECT version();"); err != nil {
		t.Fatal(err)
	}
	seedHistory(t, ctx, env, 1, 1)
	seedHistory(t, ctx, env, 1, 1)
	seedHistory(t, ctx, env, 2, 1)
	seedHistory(t, ctx, env, 1, 2)
	p, err := ListHistory(ctx, env, admin, ListHistoryRequest{Cluster: 1, Limit: 2})
	if err != nil || len(p.Items) != 2 || p.Items[0].ID <= p.Items[1].ID || p.Next == "" {
		t.Fatalf("pagina 1 %+v err %v", p, err)
	}
	p2, _ := ListHistory(ctx, env, admin, ListHistoryRequest{Cluster: 1, Limit: 2, After: p.Items[1].ID})
	if len(p2.Items) != 1 || p2.Items[0].SQL != "SELECT version();" || p2.Items[0].Status != StatusOK || p2.Next != "" {
		t.Errorf("pagina 2 %+v", p2)
	}
	if p, _ := ListHistory(ctx, env, admin, ListHistoryRequest{Cluster: 9}); p.Items == nil || len(p.Items) != 0 {
		t.Errorf("leeg %+v", p)
	}
}
