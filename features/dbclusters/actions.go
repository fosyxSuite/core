package dbclusters

import (
	"context"
	"errors"
	"fmt"
	"fosyx-platform/platform"
)

// Acties: één functie per endpoint. De HTTP-laag (gen_handler.go) roept ze aan.
// Gebruik env.Store voor opslag, env.Now() voor de tijd en env.Events voor live-events.

// ListClusters — GET /api/v1/databases/clusters.
// Keyset-lijst van de clusters van de eigen tenant, geen totaal. list, err := env.Store.ListClustersByTenant(ctx, who.TenantID) (staat op ID oplopend; fout ongewijzigd teruggeven). Geef PageOf(list, req.After, ClampLimit(req.Limit)). Items is nooit nil. Geen wachtwoordgegevens in het antwoord.
func ListClusters(ctx context.Context, env Env, who platform.Principal, req ListClustersRequest) (ClusterPage, error) {
	list, err := env.Store.ListClustersByTenant(ctx, who.TenantID)
	if err != nil {
		return ClusterPage{}, err
	}
	page := PageOf(list, req.After, ClampLimit(req.Limit))
	if page.Items == nil {
		page.Items = []ClusterView{}
	}
	return page, nil
}

// GetCluster — GET /api/v1/databases/clusters/{id}.
// Details van een cluster van de eigen tenant. c, err := env.Store.GetCluster(ctx, req.ID) (ErrNotFound doorgeven). Hoort c.TenantID niet bij who.TenantID: ErrNotFound (nooit verklappen dat hij bij een andere tenant bestaat). nodes, err := env.Store.ListNodesByCluster(ctx, c.ID). Geef ClusterDetail{ClusterView: ToClusterView(c), Nodes: ToNodeViews(nodes)}. Nooit PasswordCipher of wachtwoord teruggeven.
// Fouten: ErrNotFound.
func GetCluster(ctx context.Context, env Env, who platform.Principal, req GetClusterRequest) (ClusterDetail, error) {
	c, err := env.Store.GetCluster(ctx, req.ID)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return ClusterDetail{}, ErrNotFound
		}
		return ClusterDetail{}, fmt.Errorf("get cluster: %w", err)
	}
	if c.TenantID != who.TenantID {
		return ClusterDetail{}, fmt.Errorf("%w: cluster %d", ErrNotFound, req.ID)
	}
	nodes, err := env.Store.ListNodesByCluster(ctx, c.ID)
	if err != nil {
		return ClusterDetail{}, fmt.Errorf("list nodes: %w", err)
	}
	return ClusterDetail{
		ClusterView: ToClusterView(c),
		Nodes:       ToNodeViews(nodes),
	}, nil
}

// StartCluster — POST /api/v1/databases/clusters/{id}/start.
// Start alle nodes van een cluster van de eigen tenant.
// Fouten: ErrNotFound, ErrInvalidTransition, ErrHostUnreachable, ErrContainerAction.
func StartCluster(ctx context.Context, env Env, who platform.Principal, req StartClusterRequest) (LifecycleResult, error) {
	c, err := ownCluster(ctx, env, who, req.ID)
	if err != nil {
		return LifecycleResult{}, err
	}
	rt, err := needRuntime(ctx)
	if err != nil {
		return LifecycleResult{}, err
	}
	return changePower(ctx, env, rt, c, OpStart)
}

// StopCluster — POST /api/v1/databases/clusters/{id}/stop.
// Stopt alle nodes van een cluster van de eigen tenant.
// Fouten: ErrNotFound, ErrInvalidTransition, ErrHostUnreachable, ErrContainerAction.
func StopCluster(ctx context.Context, env Env, who platform.Principal, req StopClusterRequest) (LifecycleResult, error) {
	c, err := ownCluster(ctx, env, who, req.ID)
	if err != nil {
		return LifecycleResult{}, err
	}
	rt, err := needRuntime(ctx)
	if err != nil {
		return LifecycleResult{}, err
	}
	return changePower(ctx, env, rt, c, OpStop)
}

// DeleteCluster — DELETE /api/v1/databases/clusters/{id}.
// Verwijdert een cluster van de eigen tenant met zijn containers.
// Fouten: ErrNotFound, ErrInvalidTransition, ErrHostUnreachable, ErrContainerAction.
func DeleteCluster(ctx context.Context, env Env, who platform.Principal, req DeleteClusterRequest) error {
	c, err := ownCluster(ctx, env, who, req.ID)
	if err != nil {
		return err
	}
	rt, err := needRuntime(ctx)
	if err != nil {
		return err
	}
	return removeCluster(ctx, env, rt, c)
}

// StartNode — POST /api/v1/databases/clusters/{id}/nodes/{node}/start.
// Start één node van een cluster van de eigen tenant.
// Fouten: ErrNotFound, ErrInvalidTransition, ErrHostUnreachable, ErrContainerAction.
func StartNode(ctx context.Context, env Env, who platform.Principal, req StartNodeRequest) (NodeLifecycleResult, error) {
	c, err := ownCluster(ctx, env, who, req.ID)
	if err != nil {
		return NodeLifecycleResult{}, err
	}
	rt, err := needRuntime(ctx)
	if err != nil {
		return NodeLifecycleResult{}, err
	}
	return changeNodePower(ctx, env, rt, c, req.Node, OpStart)
}

// StopNode — POST /api/v1/databases/clusters/{id}/nodes/{node}/stop.
// Stopt één node van een cluster van de eigen tenant.
// Fouten: ErrNotFound, ErrInvalidTransition, ErrHostUnreachable, ErrContainerAction.
func StopNode(ctx context.Context, env Env, who platform.Principal, req StopNodeRequest) (NodeLifecycleResult, error) {
	c, err := ownCluster(ctx, env, who, req.ID)
	if err != nil {
		return NodeLifecycleResult{}, err
	}
	rt, err := needRuntime(ctx)
	if err != nil {
		return NodeLifecycleResult{}, err
	}
	return changeNodePower(ctx, env, rt, c, req.Node, OpStop)
}

// CreateClusterDatabase — POST /api/v1/databases/clusters/{id}/databases.
// Maakt een database met eigenaar aan op een cluster van de eigen tenant. Het wachtwoord staat alleen in het antwoord.
// Fouten: ErrNotFound, ErrBadIdentifier, ErrNotRunning, ErrAlreadyExists, ErrDatabaseAdmin.
func CreateClusterDatabase(ctx context.Context, env Env, who platform.Principal, req CreateClusterDatabaseRequest) (DatabaseCredentials, error) {
	c, err := ownCluster(ctx, env, who, req.ID)
	if err != nil {
		return DatabaseCredentials{}, err
	}
	rt, err := needRuntime(ctx)
	if err != nil {
		return DatabaseCredentials{}, err
	}
	return provisionDatabase(ctx, env, rt, c, req.Body)
}
