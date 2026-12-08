package operations

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"fosyx-platform/platform"
)

var admin = platform.Principal{ID: 1, Username: "root", Role: "admin", TenantID: 1}

func okStep(msg string) StepFunc {
	return func(ctx context.Context, log func(string, string)) error {
		log("info", msg)
		return nil
	}
}

func defs() []StepDef {
	return []StepDef{
		{Name: "create", Resumable: true, Run: okStep("created")},
		{Name: "install", Resumable: false, Run: okStep("installed")},
	}
}

func clock() func() time.Time { return func() time.Time { return t0 } }

type fakeCatalog struct{ defs []StepDef }

func (f fakeCatalog) StepsFor(string, int64) ([]StepDef, error) { return f.defs, nil }

// useCatalog zet een nep-catalogus met synchrone uitvoering; de runtime wordt na de test hersteld.
func useCatalog(t *testing.T, c Catalog) {
	t.Helper()
	SetRuntime(Runtime{Catalog: c, Go: func(f func()) { f() }})
	t.Cleanup(func() { SetRuntime(Runtime{}) })
}

type recStore struct {
	Store
	steps []string
}

func (r *recStore) UpdateOpStep(ctx context.Context, v *OpStep) error {
	r.steps = append(r.steps, fmt.Sprintf("%d:%s", v.Seq, v.Status))
	return r.Store.UpdateOpStep(ctx, v)
}

func newOp(t *testing.T, env Env, ds []StepDef) Operation {
	t.Helper()
	op, err := NewOperation(context.Background(), env.Store, t0, 1, 7, "install", ds)
	if err != nil {
		t.Fatal(err)
	}
	return op
}

func detail(t *testing.T, env Env, id string) OperationDetail {
	t.Helper()
	d, err := GetOperation(context.Background(), env, admin, GetOperationRequest{ID: id})
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func TestExecuteRunsStepsInOrderAndStoresEveryChange(t *testing.T) {
	env := NewTestEnv(t0)
	rec := &recStore{Store: env.Store}
	op := newOp(t, env, defs())
	if err := Execute(context.Background(), rec, clock(), op.ID, defs()); err != nil {
		t.Fatal(err)
	}
	want := []string{"1:RUNNING", "1:DONE", "2:RUNNING", "2:DONE"}
	if fmt.Sprint(rec.steps) != fmt.Sprint(want) {
		t.Errorf("volgorde %v, wil %v", rec.steps, want)
	}
	d := detail(t, env, op.ID)
	if d.Status != OpDone || d.Progress != 100 || len(d.Steps) != 2 {
		t.Fatalf("%+v", d)
	}
	if d.Steps[0].LastLog != "created" || d.Steps[1].LastLog != "installed" {
		t.Errorf("steps %+v", d.Steps)
	}
}

func TestFailingStepFailsOperationAndLeavesRestPending(t *testing.T) {
	env := NewTestEnv(t0)
	ds := defs()
	ds[0].Run = func(context.Context, func(string, string)) error { return errors.New("boom") }
	op := newOp(t, env, ds)
	if err := Execute(context.Background(), env.Store, clock(), op.ID, ds); err != nil {
		t.Fatal(err)
	}
	d := detail(t, env, op.ID)
	if d.Status != OpFailed || d.Reason != "boom" || d.Steps[0].Status != OpFailed || d.Steps[1].Status != OpPending {
		t.Errorf("%+v", d)
	}
	if d.Steps[0].LastLog != "boom" || d.Progress != 0 {
		t.Errorf("log/voortgang: %+v", d)
	}
}

func TestExecuteStopsOnCancelledContextWithoutChangingStatus(t *testing.T) {
	env := NewTestEnv(t0)
	op := newOp(t, env, defs())
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := Execute(ctx, env.Store, clock(), op.ID, defs()); !errors.Is(err, context.Canceled) {
		t.Errorf("fout %v", err)
	}
	if d := detail(t, env, op.ID); d.Steps[0].Status != OpPending {
		t.Errorf("%+v", d)
	}
}

func seedRunning(t *testing.T, env Env, resumable bool) Operation {
	t.Helper()
	ctx := context.Background()
	ds := defs()
	ds[1].Resumable = resumable
	op := newOp(t, env, ds)
	op.Status = OpRunning
	_ = env.Store.UpdateOperation(ctx, &op)
	steps, _ := env.Store.ListStepsByOperation(ctx, op.ID)
	steps[0].Status, steps[1].Status = OpDone, OpRunning
	_ = env.Store.UpdateOpStep(ctx, &steps[0])
	_ = env.Store.UpdateOpStep(ctx, &steps[1])
	return op
}

func TestRecoverResumesResumableStepAndOperationFinishes(t *testing.T) {
	env := NewTestEnv(t0)
	op := seedRunning(t, env, true)
	useCatalog(t, fakeCatalog{defs()})
	if err := ResumeAll(context.Background(), env.Store, clock()); err != nil {
		t.Fatal(err)
	}
	d := detail(t, env, op.ID)
	if d.Status != OpDone || d.Steps[1].Status != OpDone || d.Progress != 100 {
		t.Errorf("%+v", d)
	}
}

func TestRecoverMovesResumableStepBackToPending(t *testing.T) {
	env := NewTestEnv(t0)
	op := seedRunning(t, env, true)
	res, err := Recover(context.Background(), env.Store, t0)
	if err != nil || res.Resumed != 1 || res.Failed != 0 || len(res.ResumeIDs) != 1 || res.ResumeIDs[0] != op.ID {
		t.Fatalf("%+v %v", res, err)
	}
	if d := detail(t, env, op.ID); d.Steps[1].Status != OpPending || d.Status != OpRunning {
		t.Errorf("%+v", d)
	}
}

func TestRecoverFailsNonResumableStepWithReadableReason(t *testing.T) {
	env := NewTestEnv(t0)
	op := seedRunning(t, env, false)
	res, err := Recover(context.Background(), env.Store, t0)
	if err != nil || res.Failed != 1 || res.Resumed != 0 {
		t.Fatalf("%+v %v", res, err)
	}
	d := detail(t, env, op.ID)
	want := "stap 2 (install) onderbroken door herstart, niet hervatbaar"
	if d.Status != OpFailed || d.Reason != want || d.Steps[1].Status != OpFailed || d.Steps[1].LastLog != want {
		t.Errorf("%+v", d)
	}
}

func TestRecoverLeavesFinishedAndPendingOperationsAlone(t *testing.T) {
	env := NewTestEnv(t0)
	op := newOp(t, env, defs()) // PENDING
	res, err := Recover(context.Background(), env.Store, t0)
	if err != nil || res.Resumed+res.Failed != 0 {
		t.Fatalf("%+v %v", res, err)
	}
	if detail(t, env, op.ID).Status != OpPending {
		t.Error("status mag niet wijzigen")
	}
}

func TestGetOperationHasStepsNeverNullAndTenantIsolation(t *testing.T) {
	env := NewTestEnv(t0)
	empty := newOp(t, env, nil)
	if d := detail(t, env, empty.ID); d.Steps == nil || len(d.Steps) != 0 || d.Progress != 0 {
		t.Errorf("%+v", d)
	}
	other := platform.Principal{ID: 9, Role: "admin", TenantID: 2}
	if _, err := GetOperation(context.Background(), env, other, GetOperationRequest{ID: empty.ID}); !errors.Is(err, ErrNotFound) {
		t.Errorf("andere tenant: %v", err)
	}
	if _, err := GetOperation(context.Background(), env, admin, GetOperationRequest{ID: "nope"}); !errors.Is(err, ErrNotFound) {
		t.Errorf("onbekend: %v", err)
	}
}

func seedLogs(t *testing.T, env Env, opID string, n int) {
	t.Helper()
	for i := 1; i <= n; i++ {
		l := OpLog{ID: fmt.Sprintf("log-%03d", i), OperationID: opID, StepSeq: 1 + i%2, Level: "info", Message: "m", CreatedAt: t0}
		if err := env.Store.CreateOpLog(context.Background(), &l); err != nil {
			t.Fatal(err)
		}
	}
}

func TestListOperationLogsCursorStepFilterAndLimits(t *testing.T) {
	env := NewTestEnv(t0)
	ctx := context.Background()
	op := newOp(t, env, defs())
	seedLogs(t, env, op.ID, 60)
	p, err := ListOperationLogs(ctx, env, admin, ListOperationLogsRequest{ID: op.ID, Limit: "2"})
	if err != nil || len(p.Items) != 2 || p.Items[0].ID != "log-001" || p.Next != "log-002" {
		t.Fatalf("%+v %v", p, err)
	}
	p, _ = ListOperationLogs(ctx, env, admin, ListOperationLogsRequest{ID: op.ID, After: p.Next, Limit: "3"})
	if len(p.Items) != 3 || p.Items[0].ID != "log-003" {
		t.Errorf("cursor: %+v", p)
	}
	p, _ = ListOperationLogs(ctx, env, admin, ListOperationLogsRequest{ID: op.ID, Step: "2", Limit: "500"})
	if len(p.Items) != 30 || p.Next != "" || p.Items[0].StepSeq != 2 {
		t.Errorf("stap + max: %d %q", len(p.Items), p.Next)
	}
	for _, bad := range []string{"", "abc", "0"} {
		p, _ = ListOperationLogs(ctx, env, admin, ListOperationLogsRequest{ID: op.ID, Limit: bad})
		if len(p.Items) != 50 || p.Next == "" {
			t.Errorf("limit %q valt terug op 50: %d", bad, len(p.Items))
		}
	}
}

func TestListOperationLogsEmptyIsNotNullAndUnknownIsNotFound(t *testing.T) {
	env := NewTestEnv(t0)
	op := newOp(t, env, nil)
	p, err := ListOperationLogs(context.Background(), env, admin, ListOperationLogsRequest{ID: op.ID})
	if err != nil || p.Items == nil || len(p.Items) != 0 {
		t.Errorf("%+v %v", p, err)
	}
	if _, err := ListOperationLogs(context.Background(), env, admin, ListOperationLogsRequest{ID: "nope"}); !errors.Is(err, ErrNotFound) {
		t.Errorf("onbekend: %v", err)
	}
	other := platform.Principal{Role: "user", TenantID: 2}
	if _, err := ListOperationLogs(context.Background(), env, other, ListOperationLogsRequest{ID: op.ID}); !errors.Is(err, ErrNotFound) {
		t.Errorf("andere tenant: %v", err)
	}
}

func TestRetryContinuesFromFailedStepAndKeepsDoneSteps(t *testing.T) {
	env := NewTestEnv(t0)
	ctx := context.Background()
	first, second := 0, 0
	ds := defs()
	ds[0].Run = func(context.Context, func(string, string)) error { first++; return nil }
	ds[1].Run = func(_ context.Context, log func(string, string)) error {
		second++
		if second == 1 {
			return errors.New("boom")
		}
		log("info", "ok")
		return nil
	}
	op := newOp(t, env, ds)
	if err := Execute(ctx, env.Store, clock(), op.ID, ds); err != nil {
		t.Fatal(err)
	}
	if detail(t, env, op.ID).Status != OpFailed {
		t.Fatal("verwacht FAILED")
	}
	useCatalog(t, fakeCatalog{ds})
	d, err := RetryOperation(ctx, env, admin, RetryOperationRequest{ID: op.ID})
	if err != nil {
		t.Fatal(err)
	}
	if d.Status != OpRunning || d.Reason != "" || d.Steps[0].Status != OpDone || d.Steps[1].Status != OpPending {
		t.Errorf("antwoord: %+v", d)
	}
	final := detail(t, env, op.ID)
	if final.Status != OpDone || final.Progress != 100 || first != 1 || second != 2 {
		t.Errorf("einde: %+v eerste=%d tweede=%d", final, first, second)
	}
}

func TestRetryOnOperationThatIsNotFailedIsConflict(t *testing.T) {
	env := NewTestEnv(t0)
	op := newOp(t, env, defs())
	useCatalog(t, fakeCatalog{defs()})
	for _, status := range []string{OpPending, OpRunning, OpDone} {
		op.Status = status
		_ = env.Store.UpdateOperation(context.Background(), &op)
		if _, err := RetryOperation(context.Background(), env, admin, RetryOperationRequest{ID: op.ID}); !errors.Is(err, ErrInvalidTransition) {
			t.Errorf("%s: %v", status, err)
		}
	}
}

func TestRetryUnknownOrOtherTenantIsNotFound(t *testing.T) {
	env := NewTestEnv(t0)
	op := newOp(t, env, defs())
	useCatalog(t, fakeCatalog{defs()})
	if _, err := RetryOperation(context.Background(), env, admin, RetryOperationRequest{ID: "nope"}); !errors.Is(err, ErrNotFound) {
		t.Errorf("onbekend: %v", err)
	}
	other := platform.Principal{Role: "admin", TenantID: 2}
	if _, err := RetryOperation(context.Background(), env, other, RetryOperationRequest{ID: op.ID}); !errors.Is(err, ErrNotFound) {
		t.Errorf("andere tenant: %v", err)
	}
}

func TestPurgeLogsRemovesOnlyOldAndRetentionIsConfigurable(t *testing.T) {
	env := NewTestEnv(t0)
	ctx := context.Background()
	op := newOp(t, env, defs())
	old := OpLog{ID: "old", OperationID: op.ID, StepSeq: 1, Message: "x", CreatedAt: t0.Add(-40 * 24 * time.Hour)}
	mid := OpLog{ID: "mid", OperationID: op.ID, StepSeq: 1, Message: "y", CreatedAt: t0.Add(-10 * 24 * time.Hour)}
	fresh := OpLog{ID: "new", OperationID: op.ID, StepSeq: 1, Message: "z", CreatedAt: t0.Add(-time.Hour)}
	for _, l := range []*OpLog{&old, &mid, &fresh} {
		_ = env.Store.CreateOpLog(ctx, l)
	}
	n, err := PurgeLogs(ctx, env.Store, t0, LogRetentionDays*24*time.Hour)
	if err != nil || n != 1 {
		t.Fatalf("%d %v", n, err)
	}
	n, _ = PurgeLogs(ctx, env.Store, t0, 7*24*time.Hour) // kortere termijn
	left, _ := env.Store.ListLogsByOperation(ctx, op.ID)
	if n != 1 || len(left) != 1 || left[0].ID != "new" {
		t.Errorf("%d %+v", n, left)
	}
}
