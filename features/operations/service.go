package operations

import (
	"context"
	"errors"
	"time"

	"fosyx-platform/features/audit"
	"fosyx-platform/platform"
)

func newID(now time.Time) string { return audit.NewUUIDv7(now) }

// NewOperation maakt een operatie (Status PENDING, Progress 0) met per def een stap (Seq 1.., PENDING).
// Zonder defs ontstaat een operatie zonder stappen.
func NewOperation(ctx context.Context, st Store, now time.Time, tenantID, clusterID int64, opType string, defs []StepDef) (Operation, error) {
	op := Operation{ID: newID(now), TenantID: tenantID, ClusterID: clusterID, Type: opType, Status: OpPending, CreatedAt: now, UpdatedAt: now}
	if err := st.CreateOperation(ctx, &op); err != nil {
		return Operation{}, err
	}
	for i, d := range defs {
		step := OpStep{ID: newID(now), OperationID: op.ID, Seq: i + 1, Name: d.Name, Status: OpPending, Resumable: d.Resumable, UpdatedAt: now}
		if err := st.CreateOpStep(ctx, &step); err != nil {
			return Operation{}, err
		}
	}
	return op, nil
}

// AppendLog schrijft een logregel bij stap seq van operatie opID.
func AppendLog(ctx context.Context, st Store, now time.Time, opID string, seq int, level, msg string) error {
	return st.CreateOpLog(ctx, &OpLog{ID: newID(now), OperationID: opID, StepSeq: seq, Level: level, Message: msg, CreatedAt: now})
}

// loadOwned leest een operatie van de tenant van who; onbekend of van een andere tenant geeft ErrNotFound.
func loadOwned(ctx context.Context, env Env, who platform.Principal, id string) (Operation, error) {
	op, err := env.Store.GetOperation(ctx, id)
	if err != nil {
		return Operation{}, err
	}
	if !OwnedBy(op, who.TenantID) {
		return Operation{}, ErrNotFound
	}
	return op, nil
}

// loadDetail leest stappen en logs van op en bouwt het antwoord (Steps nooit nil).
func loadDetail(ctx context.Context, env Env, op Operation) (OperationDetail, error) {
	steps, err := env.Store.ListStepsByOperation(ctx, op.ID)
	if err != nil {
		return OperationDetail{}, err
	}
	logs, err := env.Store.ListLogsByOperation(ctx, op.ID)
	if err != nil {
		return OperationDetail{}, err
	}
	return BuildDetail(op, steps, logs), nil
}

func setStepStatus(ctx context.Context, st Store, at time.Time, step *OpStep, to string) error {
	if err := CheckStepTransition(step.Status, to); err != nil {
		return err
	}
	step.Status = to
	step.UpdatedAt = at
	return st.UpdateOpStep(ctx, step)
}

func replaceStep(steps []OpStep, step OpStep) {
	for i := range steps {
		if steps[i].Seq == step.Seq {
			steps[i] = step
		}
	}
}

func invokeStep(ctx context.Context, st Store, now func() time.Time, opID string, step OpStep, defs []StepDef) error {
	i := step.Seq - 1
	if i < 0 || i >= len(defs) || defs[i].Run == nil {
		return errors.New("geen definitie voor stap " + step.Name)
	}
	logf := func(level, msg string) { _ = AppendLog(ctx, st, now(), opID, step.Seq, level, msg) }
	return defs[i].Run(ctx, logf)
}

func failStep(ctx context.Context, st Store, now func() time.Time, op *Operation, steps []OpStep, step OpStep, cause error) error {
	if err := setStepStatus(ctx, st, now(), &step, OpFailed); err != nil {
		return err
	}
	replaceStep(steps, step)
	if err := AppendLog(ctx, st, now(), op.ID, step.Seq, "error", cause.Error()); err != nil {
		return err
	}
	if err := CheckOpTransition(op.Status, OpFailed); err != nil {
		return err
	}
	op.Status, op.Reason = OpFailed, cause.Error()
	op.Progress, op.UpdatedAt = ProgressPercent(steps), now()
	return st.UpdateOperation(ctx, op)
}

// runStep voert één stap uit; true = stoppen (stap mislukt).
func runStep(ctx context.Context, st Store, now func() time.Time, op *Operation, steps []OpStep, step OpStep, defs []StepDef) (bool, error) {
	if err := setStepStatus(ctx, st, now(), &step, OpRunning); err != nil {
		return false, err
	}
	if runErr := invokeStep(ctx, st, now, op.ID, step, defs); runErr != nil {
		return true, failStep(ctx, st, now, op, steps, step, runErr)
	}
	if err := setStepStatus(ctx, st, now(), &step, OpDone); err != nil {
		return false, err
	}
	replaceStep(steps, step)
	op.Progress, op.UpdatedAt = ProgressPercent(steps), now()
	return false, st.UpdateOperation(ctx, op)
}

func closeOperation(ctx context.Context, st Store, now func() time.Time, op *Operation, steps []OpStep) error {
	op.Progress, op.UpdatedAt = ProgressPercent(steps), now()
	if op.Status == OpRunning {
		if final := FinalStatus(steps); final != OpRunning {
			if err := CheckOpTransition(OpRunning, final); err != nil {
				return err
			}
			op.Status = final
		}
	}
	return st.UpdateOperation(ctx, op)
}

// Execute voert operatie opID uit met defs (index i hoort bij Seq i+1): operatie → RUNNING, dan telkens de PENDING-stap
// met de laagste Seq via RUNNING naar DONE; elke wijziging wordt direct opgeslagen. Een fout zet stap en operatie op FAILED
// (Reason = foutmelding), de rest blijft PENDING, en geeft nil terug (de fout zit in de operatie). Geannuleerde ctx
// tussen stappen: stop zonder statuswijziging en geef ctx.Err().
func Execute(ctx context.Context, st Store, now func() time.Time, opID string, defs []StepDef) error {
	op, err := st.GetOperation(ctx, opID)
	if err != nil {
		return err
	}
	if op.Status != OpRunning {
		if err := CheckOpTransition(op.Status, OpRunning); err != nil {
			return err
		}
		op.Status, op.UpdatedAt = OpRunning, now()
		if err := st.UpdateOperation(ctx, &op); err != nil {
			return err
		}
	}
	for {
		steps, err := st.ListStepsByOperation(ctx, opID)
		if err != nil {
			return err
		}
		next, ok := NextPending(steps)
		if !ok {
			return closeOperation(ctx, st, now, &op, steps)
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		stop, err := runStep(ctx, st, now, &op, steps, next, defs)
		if err != nil || stop {
			return err
		}
	}
}

func recoverFail(ctx context.Context, st Store, now time.Time, op Operation, steps []OpStep, rec Recovery) error {
	for i := range steps {
		if steps[i].Seq == rec.StepSeq {
			if err := setStepStatus(ctx, st, now, &steps[i], OpFailed); err != nil {
				return err
			}
		}
	}
	if err := CheckOpTransition(op.Status, OpFailed); err != nil {
		return err
	}
	op.Status, op.Reason, op.UpdatedAt = OpFailed, rec.Reason, now
	if err := st.UpdateOperation(ctx, &op); err != nil {
		return err
	}
	return AppendLog(ctx, st, now, op.ID, rec.StepSeq, "error", rec.Reason)
}

func recoverResume(ctx context.Context, st Store, now time.Time, op Operation, steps []OpStep, rec Recovery) error {
	if rec.StepSeq == 0 {
		return nil
	}
	for i := range steps {
		if steps[i].Seq == rec.StepSeq {
			if err := setStepStatus(ctx, st, now, &steps[i], OpPending); err != nil {
				return err
			}
		}
	}
	return AppendLog(ctx, st, now, op.ID, rec.StepSeq, "info", "hervat na herstart")
}

// Recover loopt na een herstart over de RUNNING-operaties en past DecideRecovery toe: hervatbaar → stap terug naar
// PENDING (en de operatie komt in ResumeIDs; de aanroeper start daarna Execute), anders stap en operatie FAILED met reden.
func Recover(ctx context.Context, st Store, now time.Time) (RecoverResult, error) {
	var res RecoverResult
	ops, err := st.ListOperationsByStatus(ctx, OpRunning)
	if err != nil {
		return res, err
	}
	for _, op := range ops {
		steps, err := st.ListStepsByOperation(ctx, op.ID)
		if err != nil {
			return res, err
		}
		rec := DecideRecovery(op, steps)
		switch rec.Action {
		case RecoverFail:
			if err := recoverFail(ctx, st, now, op, steps, rec); err != nil {
				return res, err
			}
			res.Failed++
		case RecoverResume:
			if err := recoverResume(ctx, st, now, op, steps, rec); err != nil {
				return res, err
			}
			res.Resumed++
			res.ResumeIDs = append(res.ResumeIDs, op.ID)
		}
	}
	return res, nil
}

const purgePage = 100

func purgeOperation(ctx context.Context, st Store, now time.Time, retention time.Duration, opID string) (int, error) {
	logs, err := st.ListLogsByOperation(ctx, opID)
	if err != nil {
		return 0, err
	}
	n := 0
	for _, l := range logs {
		if !ShouldPurgeLog(l.CreatedAt, now, retention) {
			continue
		}
		if err := st.DeleteOpLog(ctx, l.ID); err != nil {
			return n, err
		}
		n++
	}
	return n, nil
}

// PurgeLogs verwijdert logregels die strikt ouder zijn dan retention (bv. LogRetentionDays*24h) en geeft het aantal.
func PurgeLogs(ctx context.Context, st Store, now time.Time, retention time.Duration) (int, error) {
	total := 0
	for off := 0; ; off += purgePage {
		ops, err := st.ListOperation(ctx, purgePage, off)
		if err != nil {
			return total, err
		}
		for _, op := range ops {
			n, err := purgeOperation(ctx, st, now, retention, op.ID)
			total += n
			if err != nil {
				return total, err
			}
		}
		if len(ops) < purgePage {
			return total, nil
		}
	}
}
