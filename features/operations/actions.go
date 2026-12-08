package operations

import (
	"context"
	"fmt"
	"fosyx-platform/platform"
)

// Acties: één functie per endpoint. De HTTP-laag (gen_handler.go) roept ze aan.
// Gebruik env.Store voor opslag, env.Now() voor de tijd en env.Events voor live-events.

// GetOperation — GET /api/v1/operations/{id}.
// Leest een operatie van de eigen tenant met al zijn stappen. Stappen: (1) op, err := loadOwned(ctx, env, who, req.ID)
// (service.go; geeft ErrNotFound bij een onbekend id of een operatie van een andere tenant); fout ongewijzigd teruggeven.
// (2) return loadDetail(ctx, env, op) (service.go; Steps is nooit nil en heeft per stap de laatste logregel in LastLog).
// Fouten: ErrNotFound.
func GetOperation(ctx context.Context, env Env, who platform.Principal, req GetOperationRequest) (OperationDetail, error) {
	op, err := loadOwned(ctx, env, who, req.ID)
	if err != nil {
		return OperationDetail{}, err
	}
	return loadDetail(ctx, env, op)
}

// ListOperationLogs — GET /api/v1/operations/{id}/logs.
// Logregels van een operatie met keyset-cursor op ID, zonder totaal. Stappen: (1) op, err := loadOwned(ctx, env, who,
// req.ID); fout teruggeven (ErrNotFound). (2) logs, err := env.Store.ListLogsByOperation(ctx, op.ID) (staat op ID
// oplopend). (3) return PageLogs(logs, ParseStep(req.Step), req.After, ParseLimit(req.Limit)), nil. Een lege lijst geeft
// Items = [] (nooit nil) en dus 200.
// Fouten: ErrNotFound.
func ListOperationLogs(ctx context.Context, env Env, who platform.Principal, req ListOperationLogsRequest) (LogPage, error) {
	op, err := loadOwned(ctx, env, who, req.ID)
	if err != nil {
		return LogPage{}, err
	}
	logs, err := env.Store.ListLogsByOperation(ctx, op.ID)
	if err != nil {
		return LogPage{}, fmt.Errorf("list logs: %w", err)
	}
	return PageLogs(logs, ParseStep(req.Step), req.After, ParseLimit(req.Limit)), nil
}

// RetryOperation — POST /api/v1/operations/{id}/retry.
// Opnieuw proberen vanaf de mislukte stap, alleen admin. Stappen: (1) op, err := loadOwned(ctx, env, who, req.ID);
// fout teruggeven. (2) steps, err := env.Store.ListStepsByOperation(ctx, op.ID). (3) newOp, newStep, err :=
// PlanRetry(op, steps, env.Now()); ErrInvalidTransition (operatie niet FAILED) ongewijzigd teruggeven, vóór elke
// schrijfactie. (4) defs, err := resolveDefs(op) (runtime.go); fout teruggeven (er is dan nog niets gewijzigd).
// (5) env.Store.UpdateOpStep(ctx, &newStep); env.Store.UpdateOperation(ctx, &newOp); AppendLog(ctx, env.Store,
// env.Now(), op.ID, newStep.Seq, "info", "opnieuw proberen") (service.go). (6) detail, err := loadDetail(ctx, env,
// newOp). (7) pas DAARNA launch(env.Store, env.Now, op.ID, defs) (runtime.go; start de engine op de achtergrond) en
// return detail, nil: de operatie staat in het antwoord op RUNNING, de mislukte stap op PENDING en DONE-stappen blijven
// ongemoeid.
// Fouten: ErrNotFound, ErrInvalidTransition.
func RetryOperation(ctx context.Context, env Env, who platform.Principal, req RetryOperationRequest) (OperationDetail, error) {
	op, err := loadOwned(ctx, env, who, req.ID)
	if err != nil {
		return OperationDetail{}, err
	}

	steps, err := env.Store.ListStepsByOperation(ctx, op.ID)
	if err != nil {
		return OperationDetail{}, err
	}

	newOp, newStep, err := PlanRetry(op, steps, env.Now())
	if err != nil {
		return OperationDetail{}, err
	}

	defs, err := resolveDefs(op)
	if err != nil {
		return OperationDetail{}, err
	}

	if err := env.Store.UpdateOpStep(ctx, &newStep); err != nil {
		return OperationDetail{}, err
	}
	if err := env.Store.UpdateOperation(ctx, &newOp); err != nil {
		return OperationDetail{}, err
	}
	if err := AppendLog(ctx, env.Store, env.Now(), op.ID, newStep.Seq, "info", "opnieuw proberen"); err != nil {
		return OperationDetail{}, err
	}

	detail, err := loadDetail(ctx, env, newOp)
	if err != nil {
		return OperationDetail{}, err
	}

	launch(env.Store, env.Now, op.ID, defs)
	return detail, nil
}
