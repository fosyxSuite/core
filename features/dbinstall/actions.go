package dbinstall

import (
	"context"
	"fmt"
	"fosyx-platform/features/hosts"
	"fosyx-platform/features/operations"
	"fosyx-platform/platform"
)

// Acties: één functie per endpoint. De HTTP-laag (gen_handler.go) roept ze aan.
// Gebruik env.Store voor opslag, env.Now() voor de tijd en env.Events voor live-events.

// CreateCluster — POST /api/v1/databases/clusters.
// Vraagt een YugabyteDB-cluster aan op een geregistreerde Core-host, alleen admin (zie spec.yaml voor de stappen).
// Fouten: ErrValidation, ErrNotFound, ErrClusterExists.
func CreateCluster(ctx context.Context, env Env, who platform.Principal, req CreateClusterRequest) (InstallStarted, error) {
	rt, err := needRuntime(ctx)
	if err != nil {
		return InstallStarted{}, err
	}

	in, fields := PrepareInput(req.Body)
	// Hersteld: de versiecontrole uit de spec ontbrak; een onbekende versie geeft nu 400 vóór opslag of download.
	if fields["version"] == "" {
		if msg := VersionProblem(in.Version, rt.Versions); msg != "" {
			fields["version"] = msg
		}
	}
	if len(fields) > 0 {
		return InstallStarted{}, FieldError{Fields: fields}
	}

	if _, err = rt.Hosts.GetHost(ctx, in.Host); err != nil {
		return InstallStarted{}, err
	}

	res, err := ensureJob(ctx, rt, env.Now(), who, in)
	if err != nil {
		return InstallStarted{}, err
	}
	if res.Existing {
		return res, nil
	}

	defs, err := Catalog{RT: rt}.StepsFor(OpTypeInstall, res.ClusterID)
	if err != nil {
		return InstallStarted{}, err
	}

	startOperation(rt, env.Now, res.ID, defs)
	return res, nil
}

// CleanupOperation — POST /api/v1/databases/operations/{id}/cleanup.
// Ruimt een MISLUKTE installatie op, alleen admin (zie spec.yaml voor de stappen).
// Fouten: ErrNotFound, ErrInvalidState.
func CleanupOperation(ctx context.Context, env Env, who platform.Principal, req CleanupOperationRequest) (OperationOutcome, error) {
	rt, err := needRuntime(ctx)
	if err != nil {
		return OperationOutcome{}, err
	}
	op, err := rt.Ops.GetOperation(ctx, req.ID)
	if err != nil || !operations.OwnedBy(op, who.TenantID) {
		return OperationOutcome{}, ErrNotFound
	}
	if op.Type != OpTypeInstall || op.Status != operations.OpFailed {
		return OperationOutcome{}, ErrInvalidState
	}

	job, err := rt.Jobs.GetJobByOperation(ctx, op.ID)
	if err != nil {
		return OperationOutcome{}, fmt.Errorf("opruimen: installatie-job: %w", err)
	}
	host, err := rt.Hosts.GetHost(ctx, job.HostID)
	if err != nil {
		return OperationOutcome{}, fmt.Errorf("opruimen: host: %w", err)
	}
	conn, err := hosts.ConnFor(rt.HostsRT, host)
	if err != nil {
		return OperationOutcome{}, err
	}

	nodes, err := rt.Clusters.ListNodesByCluster(ctx, op.ClusterID)
	if err != nil {
		return OperationOutcome{}, err
	}
	for _, n := range nodes {
		if n.ContainerID == 0 {
			continue
		}
		if err := rt.Containers.Do(ctx, conn, n.ContainerID, "destroy"); err != nil {
			return OperationOutcome{}, err
		}
		if err := operations.AppendLog(ctx, rt.Ops, env.Now(), op.ID, 0, "info", fmt.Sprintf("container %d verwijderd", n.ContainerID)); err != nil {
			return OperationOutcome{}, err
		}
	}

	for _, n := range nodes {
		if err := rt.Clusters.DeleteNode(ctx, n.ID); err != nil {
			return OperationOutcome{}, err
		}
	}
	if err := rt.Clusters.DeleteCluster(ctx, op.ClusterID); err != nil {
		return OperationOutcome{}, err
	}
	if err := rt.Jobs.DeleteInstallJob(ctx, job.ID); err != nil {
		return OperationOutcome{}, err
	}

	op.Status = OpCleaned
	op.UpdatedAt = env.Now()
	if err := rt.Ops.UpdateOperation(ctx, &op); err != nil {
		return OperationOutcome{}, err
	}
	if err := operations.AppendLog(ctx, rt.Ops, env.Now(), op.ID, 0, "info", "opgeruimd"); err != nil {
		return OperationOutcome{}, err
	}

	return OperationOutcome{ID: op.ID, ClusterID: op.ClusterID, Status: op.Status, Reason: op.Reason}, nil
}

// KeepOperation — POST /api/v1/databases/operations/{id}/keep.
// Kiest 'bewaren' bij een mislukte installatie, alleen admin: de containers blijven staan en de operatie blijft FAILED.
// Fouten: ErrNotFound, ErrInvalidState.
func KeepOperation(ctx context.Context, env Env, who platform.Principal, req KeepOperationRequest) (OperationOutcome, error) {
	rt, err := needRuntime(ctx)
	if err != nil {
		return OperationOutcome{}, err
	}
	op, err := rt.Ops.GetOperation(ctx, req.ID)
	if err != nil {
		return OperationOutcome{}, fmt.Errorf("%w: operatie %s", ErrNotFound, req.ID)
	}
	if op.TenantID != who.TenantID {
		return OperationOutcome{}, fmt.Errorf("%w: operatie %s", ErrNotFound, req.ID)
	}
	if op.Type != OpTypeInstall || op.Status != operations.OpFailed {
		return OperationOutcome{}, fmt.Errorf("%w: operatie %s is niet mislukt", ErrInvalidState, req.ID)
	}
	if err := operations.AppendLog(ctx, rt.Ops, env.Now(), op.ID, 0, "info", "bewaard: containers blijven staan"); err != nil {
		return OperationOutcome{}, err
	}
	return OperationOutcome{ID: op.ID, ClusterID: op.ClusterID, Status: op.Status, Reason: op.Reason}, nil
}
