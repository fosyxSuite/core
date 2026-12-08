package operations

import (
	"errors"
	"testing"
	"time"
)

var t0 = time.Date(2026, 3, 1, 12, 0, 0, 0, time.UTC)

func st(seq int, status string) OpStep {
	return OpStep{ID: "s", Seq: seq, Name: "n", Status: status}
}

func TestStepTransitions(t *testing.T) {
	cases := []struct {
		from, to string
		ok       bool
	}{
		{OpPending, OpRunning, true}, {OpPending, StepSkipped, true}, {OpPending, OpDone, false},
		{OpRunning, OpDone, true}, {OpRunning, OpFailed, true}, {OpRunning, OpPending, true},
		{OpDone, OpRunning, false}, {OpFailed, OpPending, false}, {StepSkipped, OpRunning, false}, {"X", OpRunning, false},
	}
	for _, c := range cases {
		if CanStepTransition(c.from, c.to) != c.ok {
			t.Errorf("%s→%s moet %v zijn", c.from, c.to, c.ok)
		}
		if (CheckStepTransition(c.from, c.to) == nil) != c.ok {
			t.Errorf("check %s→%s", c.from, c.to)
		}
	}
	if err := CheckStepTransition(OpDone, OpRunning); !errors.Is(err, ErrInvalidTransition) {
		t.Errorf("fout: %v", err)
	}
}

func TestOperationTransitions(t *testing.T) {
	ok := [][2]string{{OpPending, OpRunning}, {OpPending, OpFailed}, {OpRunning, OpDone}, {OpRunning, OpFailed}}
	for _, c := range ok {
		if err := CheckOpTransition(c[0], c[1]); err != nil {
			t.Errorf("%v: %v", c, err)
		}
	}
	bad := [][2]string{{OpFailed, OpRunning}, {OpDone, OpRunning}, {OpPending, OpDone}, {OpRunning, OpPending}}
	for _, c := range bad {
		if err := CheckOpTransition(c[0], c[1]); !errors.Is(err, ErrInvalidTransition) {
			t.Errorf("%v moet ErrInvalidTransition geven: %v", c, err)
		}
	}
}

func TestProgressPercent(t *testing.T) {
	cases := []struct {
		steps []OpStep
		want  int
	}{
		{nil, 0},
		{[]OpStep{st(1, OpPending)}, 0},
		{[]OpStep{st(1, OpDone), st(2, OpPending)}, 50},
		{[]OpStep{st(1, OpDone), st(2, StepSkipped), st(3, OpRunning)}, 66},
		{[]OpStep{st(1, OpDone), st(2, StepSkipped)}, 100},
		{[]OpStep{st(1, OpFailed), st(2, OpDone), st(3, OpPending)}, 33},
	}
	for i, c := range cases {
		if got := ProgressPercent(c.steps); got != c.want {
			t.Errorf("geval %d: %d, wil %d", i, got, c.want)
		}
	}
}

func TestNextPendingTakesLowestSeqUnsorted(t *testing.T) {
	got, ok := NextPending([]OpStep{st(3, OpPending), st(1, OpDone), st(2, OpPending)})
	if !ok || got.Seq != 2 {
		t.Errorf("%+v %v", got, ok)
	}
	if _, ok := NextPending([]OpStep{st(1, OpDone), st(2, OpFailed)}); ok {
		t.Error("geen PENDING verwacht")
	}
}

func TestFinalStatus(t *testing.T) {
	cases := []struct {
		steps []OpStep
		want  string
	}{
		{nil, OpRunning},
		{[]OpStep{st(1, OpDone), st(2, StepSkipped)}, OpDone},
		{[]OpStep{st(1, OpDone), st(2, OpFailed), st(3, OpPending)}, OpFailed},
		{[]OpStep{st(1, OpDone), st(2, OpPending)}, OpRunning},
	}
	for i, c := range cases {
		if got := FinalStatus(c.steps); got != c.want {
			t.Errorf("geval %d: %s, wil %s", i, got, c.want)
		}
	}
}

func TestDecideRecovery(t *testing.T) {
	run := Operation{Status: OpRunning}
	resumable := OpStep{Seq: 2, Name: "install", Status: OpRunning, Resumable: true}
	fixed := OpStep{Seq: 2, Name: "install", Status: OpRunning}
	if r := DecideRecovery(Operation{Status: OpFailed}, []OpStep{fixed}); r.Action != RecoverNone {
		t.Errorf("niet RUNNING: %+v", r)
	}
	if r := DecideRecovery(run, []OpStep{st(1, OpDone), resumable}); r.Action != RecoverResume || r.StepSeq != 2 {
		t.Errorf("hervatbaar: %+v", r)
	}
	r := DecideRecovery(run, []OpStep{st(1, OpDone), fixed})
	if r.Action != RecoverFail || r.StepSeq != 2 || r.Reason != "stap 2 (install) onderbroken door herstart, niet hervatbaar" {
		t.Errorf("niet hervatbaar: %+v", r)
	}
	if r := DecideRecovery(run, []OpStep{st(1, OpDone), st(2, OpPending)}); r.Action != RecoverResume || r.StepSeq != 0 {
		t.Errorf("alleen PENDING: %+v", r)
	}
	if r := DecideRecovery(run, []OpStep{st(1, OpDone)}); r.Action != RecoverNone {
		t.Errorf("alles klaar: %+v", r)
	}
}

func TestLimitAndStepParsing(t *testing.T) {
	limits := map[string]int{"": 50, "abc": 50, "0": 50, "-3": 50, "7": 7, "200": 200, "201": 200, "9999": 200, " 20 ": 20}
	for in, want := range limits {
		if got := ParseLimit(in); got != want {
			t.Errorf("limit %q: %d, wil %d", in, got, want)
		}
	}
	steps := map[string]int{"": 0, "x": 0, "-1": 0, "0": 0, "2": 2}
	for in, want := range steps {
		if got := ParseStep(in); got != want {
			t.Errorf("step %q: %d, wil %d", in, got, want)
		}
	}
}

func TestRetentionDaysIsConfigurable(t *testing.T) {
	cases := map[string]int{"": 30, "x": 30, "0": 30, "-5": 30, "7": 7, " 90 ": 90}
	for in, want := range cases {
		if got := RetentionDays(in); got != want {
			t.Errorf("%q: %d, wil %d", in, got, want)
		}
	}
}

func TestShouldPurgeLogIsStrictlyOlder(t *testing.T) {
	ret := 30 * 24 * time.Hour
	if !ShouldPurgeLog(t0.Add(-ret-time.Second), t0, ret) {
		t.Error("ouder dan termijn moet weg")
	}
	if ShouldPurgeLog(t0.Add(-ret), t0, ret) || ShouldPurgeLog(t0.Add(-time.Hour), t0, ret) {
		t.Error("precies op de grens of jonger blijft")
	}
}

func logs(n int) []OpLog {
	out := []OpLog{}
	for i := 1; i <= n; i++ {
		out = append(out, OpLog{ID: "l" + string(rune('a'+i)), StepSeq: 1 + i%2, Message: "m"})
	}
	return out
}

func TestPageLogsCursorFilterAndNeverNil(t *testing.T) {
	all := logs(5) // lb(2) lc(1) ld(2) le(1) lf(2)
	p := PageLogs(all, 0, "", 2)
	if len(p.Items) != 2 || p.Items[0].ID != "lb" || p.Next != "lc" {
		t.Fatalf("%+v", p)
	}
	p = PageLogs(all, 0, p.Next, 10)
	if len(p.Items) != 3 || p.Items[0].ID != "ld" || p.Next != "" {
		t.Errorf("%+v", p)
	}
	p = PageLogs(all, 2, "", 10)
	if len(p.Items) != 3 || p.Items[2].ID != "lf" {
		t.Errorf("filter: %+v", p)
	}
	if p := PageLogs(nil, 0, "", 0); p.Items == nil || len(p.Items) != 0 || p.Next != "" {
		t.Errorf("leeg: %+v", p)
	}
}

func TestToStepViewsHasLastLogPerStepAndIsNeverNil(t *testing.T) {
	steps := []OpStep{st(1, OpDone), st(2, OpPending)}
	ls := []OpLog{{ID: "a", StepSeq: 1, Message: "eerste"}, {ID: "b", StepSeq: 1, Message: "laatste"}}
	v := ToStepViews(steps, ls)
	if v[0].LastLog != "laatste" || v[1].LastLog != "" {
		t.Errorf("%+v", v)
	}
	if ToStepViews(nil, nil) == nil {
		t.Error("nooit nil")
	}
}

func TestPlanRetryResetsOnlyTheFailedStep(t *testing.T) {
	op := Operation{ID: "o", Status: OpFailed, Reason: "boom", Progress: 33}
	steps := []OpStep{st(1, OpDone), st(2, OpFailed), st(3, OpPending)}
	newOp, newStep, err := PlanRetry(op, steps, t0)
	if err != nil {
		t.Fatal(err)
	}
	if newOp.Status != OpRunning || newOp.Reason != "" || newOp.Progress != 33 || !newOp.UpdatedAt.Equal(t0) {
		t.Errorf("operatie: %+v", newOp)
	}
	if newStep.Seq != 2 || newStep.Status != OpPending || !newStep.UpdatedAt.Equal(t0) {
		t.Errorf("stap: %+v", newStep)
	}
	if op.Status != OpFailed || steps[1].Status != OpFailed {
		t.Error("invoer mag niet wijzigen")
	}
}

func TestPlanRetryRejectsNonFailedOperation(t *testing.T) {
	steps := []OpStep{st(1, OpFailed)}
	for _, status := range []string{OpPending, OpRunning, OpDone} {
		if _, _, err := PlanRetry(Operation{Status: status}, steps, t0); !errors.Is(err, ErrInvalidTransition) {
			t.Errorf("%s: %v", status, err)
		}
	}
	if _, _, err := PlanRetry(Operation{Status: OpFailed}, []OpStep{st(1, OpDone)}, t0); !errors.Is(err, ErrInvalidTransition) {
		t.Errorf("zonder mislukte stap: %v", err)
	}
}
