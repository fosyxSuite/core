package dbinstall

import (
	"context"
	"errors"
	"strings"
	"time"

	"fosyx-platform/features/dbclusters"
	"fosyx-platform/features/hosts"
	"fosyx-platform/features/operations"
	"fosyx-platform/platform"
)

// ensureJob geeft de bestaande operatie terug of maakt een nieuwe installatie aan (alleen opslag, niets starten).
// Stappen: (1) bestaande job zoeken: bij in.IdempotencyKey != "" rt.Jobs.GetJobByKey(ctx, who.TenantID, key); gevonden =
// dezelfde operatie terug (altijd, ook bij FAILED), ErrNotFound = niet gevonden, andere fout teruggeven. Anders (of niet gevonden)
// rt.Jobs.GetJobByName(ctx, who.TenantID, in.Host, strings.ToLower(in.Name)): gevonden EN operatie (rt.Ops.GetOperation(job.OperationID))
// heeft status PENDING, RUNNING of DONE = dezelfde operatie terug; gevonden maar FAILED = ErrClusterExists. Teruggeven als
// InstallStarted{ID: operatie-id, ClusterID, Status: operatiestatus, Existing: true}.
// (2) Staat de naam al als cluster van deze tenant (rt.Clusters.ListClustersByTenant + dbclusters.NameTaken): ErrClusterExists.
// (3) BaseVMID = in.BaseVMID, of anders max(DefaultBaseVMID, hoogste container-ID op de host + 1) via rt.HostsRT.Adapter.Containers
// met de verbinding van de host (hosts.ConnFor); een fout daarbij is geen reden om te stoppen (gebruik DefaultBaseVMID).
// (4) rf := ReplicationFactor(in.Nodes); plan := NodePlan(in.Name, in.Nodes, base, in.IPs) (fout teruggeven; NodePlan en rf horen al
// door PrepareInput gevalideerd te zijn). (5) Cluster aanmaken: dbclusters.Cluster{TenantID: who.TenantID, Name, NameLower:
// dbclusters.NameKey(Name), Version, NodeCount, ReplicationFactor: rf, Status: dbclusters.StatusProvisioning, OwnerToken:
// who.Username, Database, DBUser: in.User, CreatedAt/UpdatedAt: now} via rt.Clusters.CreateCluster; per plan-item een
// dbclusters.Node{ClusterID, Seq, VCPU, MemoryMB, DiskGB uit in, Status: dbclusters.StatusProvisioning, CreatedAt: now} via
// CreateNode. (6) Operatie: operations.NewOperation(ctx, rt.Ops, now, who.TenantID, cluster.ID, OpTypeInstall, Steps(Params{}))
// (de stapnamen komen zo uit Steps). (7) InstallJob{TenantID, HostID: in.Host, ClusterID, OperationID: op.ID, IdemKey, NameLower,
// Storage, Bridge, Gateway, IPs: strings.Join(in.IPs, ","), BaseVMID, CreatedAt: now} via rt.Jobs.CreateInstallJob. Bij een
// fout na het aanmaken van het cluster: ruim cluster en nodes weer op (DeleteNode/DeleteCluster) zodat er niets half achterblijft.
// (8) return InstallStarted{ID: op.ID, ClusterID: cluster.ID, Status: op.Status (PENDING), Existing: false}.
func ensureJob(ctx context.Context, rt Runtime, now time.Time, who platform.Principal, in ClusterInput) (InstallStarted, error) {
	// startedFor bouwt het antwoord voor een bestaande job; de operatie bepaalt de status.
	startedFor := func(job InstallJob) (InstallStarted, error) {
		op, err := rt.Ops.GetOperation(ctx, job.OperationID)
		if err != nil {
			return InstallStarted{}, err
		}
		return InstallStarted{ID: op.ID, ClusterID: job.ClusterID, Status: op.Status, Existing: true}, nil
	}

	// (1) Bestaande job zoeken op idempotentiesleutel.
	if in.IdempotencyKey != "" {
		job, err := rt.Jobs.GetJobByKey(ctx, who.TenantID, in.IdempotencyKey)
		switch {
		case err == nil:
			return startedFor(job)
		case !errors.Is(err, ErrNotFound):
			return InstallStarted{}, err
		}
	}

	// (1) Bestaande job zoeken op naam bij dezelfde host.
	job, err := rt.Jobs.GetJobByName(ctx, who.TenantID, in.Host, strings.ToLower(in.Name))
	switch {
	case err == nil:
		op, err := rt.Ops.GetOperation(ctx, job.OperationID)
		if err != nil {
			return InstallStarted{}, err
		}
		switch op.Status {
		case operations.OpPending, operations.OpRunning, operations.OpDone:
			return InstallStarted{ID: op.ID, ClusterID: job.ClusterID, Status: op.Status, Existing: true}, nil
		case operations.OpFailed:
			return InstallStarted{}, ErrClusterExists
		}
	case !errors.Is(err, ErrNotFound):
		return InstallStarted{}, err
	}

	// (2) Naam al in gebruik binnen deze tenant.
	list, err := rt.Clusters.ListClustersByTenant(ctx, who.TenantID)
	if err != nil {
		return InstallStarted{}, err
	}
	if dbclusters.NameTaken(list, in.Name) {
		return InstallStarted{}, ErrClusterExists
	}

	// (3) Basis-VMID: vaste waarde of automatisch op basis van de hoogste container-ID op de host.
	base := in.BaseVMID
	if base == 0 {
		base = DefaultBaseVMID
		if h, err := rt.Hosts.GetHost(ctx, in.Host); err == nil {
			if conn, err := hosts.ConnFor(rt.HostsRT, h); err == nil {
				if cs, err := rt.HostsRT.Adapter.Containers(ctx, conn); err == nil {
					for _, c := range cs {
						if next := int(c.ID) + 1; next > base {
							base = next
						}
					}
				}
			}
		}
	}

	// (4) Replicatiefactor en plaatsing van de nodes.
	rf, err := ReplicationFactor(in.Nodes)
	if err != nil {
		return InstallStarted{}, err
	}
	plan, err := NodePlan(in.Name, in.Nodes, base, in.IPs)
	if err != nil {
		return InstallStarted{}, err
	}

	// (5) Cluster en nodes aanmaken; bij een fout wordt alles weer opgeruimd.
	cluster := dbclusters.Cluster{
		TenantID:          who.TenantID,
		Name:              in.Name,
		NameLower:         dbclusters.NameKey(in.Name),
		Version:           in.Version,
		NodeCount:         in.Nodes,
		ReplicationFactor: rf,
		Status:            dbclusters.StatusProvisioning,
		OwnerToken:        who.Username,
		Database:          in.Database,
		DBUser:            in.User,
		CreatedAt:         now,
		UpdatedAt:         now,
	}
	if err := rt.Clusters.CreateCluster(ctx, &cluster); err != nil {
		return InstallStarted{}, err
	}
	nodes := make([]dbclusters.Node, 0, len(plan))
	undo := func() {
		for _, n := range nodes {
			_ = rt.Clusters.DeleteNode(ctx, n.ID)
		}
		_ = rt.Clusters.DeleteCluster(ctx, cluster.ID)
	}
	for _, it := range plan {
		n := dbclusters.Node{
			ClusterID: cluster.ID,
			Seq:       it.Seq,
			VCPU:      in.VCPU,
			MemoryMB:  in.MemoryMB,
			DiskGB:    in.DiskGB,
			Status:    dbclusters.StatusProvisioning,
			CreatedAt: now,
		}
		if err := rt.Clusters.CreateNode(ctx, &n); err != nil {
			undo()
			return InstallStarted{}, err
		}
		nodes = append(nodes, n)
	}

	// (6) Operatie met de stappen aanmaken (niets starten).
	op, err := operations.NewOperation(ctx, rt.Ops, now, who.TenantID, cluster.ID, OpTypeInstall, Steps(Params{}))
	if err != nil {
		undo()
		return InstallStarted{}, err
	}

	// (7) Installatiejob opslaan.
	ij := InstallJob{
		TenantID:    who.TenantID,
		HostID:      in.Host,
		ClusterID:   cluster.ID,
		OperationID: op.ID,
		IdemKey:     in.IdempotencyKey,
		NameLower:   strings.ToLower(in.Name),
		Storage:     in.Storage,
		Bridge:      in.Bridge,
		Gateway:     in.Gateway,
		IPs:         strings.Join(in.IPs, ","),
		BaseVMID:    base,
		CreatedAt:   now,
	}
	if err := rt.Jobs.CreateInstallJob(ctx, &ij); err != nil {
		undo()
		return InstallStarted{}, err
	}

	// (8) Resultaat.
	return InstallStarted{ID: op.ID, ClusterID: cluster.ID, Status: op.Status, Existing: false}, nil
}

// BuildParams bouwt Params voor het cluster van een installatie (ook bij hervatten na een herstart): job :=
// rt.Jobs.GetJobByCluster(ctx, clusterID); host := rt.Hosts.GetHost(ctx, job.HostID); conn := hosts.ConnFor(rt.HostsRT, host)
// (hosts.ErrNoKey en andere fouten ongewijzigd teruggeven). Params{Runtime: rt, Conn: conn, Job: job, ClusterID: clusterID}.
// Het token_secret komt nooit in een foutmelding.
func BuildParams(ctx context.Context, rt Runtime, clusterID int64) (Params, error) {
	job, err := rt.Jobs.GetJobByCluster(ctx, clusterID)
	if err != nil {
		return Params{}, err
	}
	host, err := rt.Hosts.GetHost(ctx, job.HostID)
	if err != nil {
		return Params{}, err
	}
	conn, err := hosts.ConnFor(rt.HostsRT, host)
	if err != nil {
		return Params{}, err
	}
	return Params{Runtime: rt, Conn: conn, Job: job, ClusterID: clusterID}, nil
}
