package dbclusters

import (
	"context"
	"errors"
	"fmt"

	"fosyx-platform/features/hosts"
	"fosyx-platform/platform"
)

// PowerController voert een containeractie (OpStart, OpStop, OpDelete) uit op container vmid van de Core-host.
type PowerController interface {
	Do(ctx context.Context, conn hosts.Conn, vmid int, op string) error
}

// SQLAdmin voert beheer-SQL uit op een YSQL-adres "ip:poort".
type SQLAdmin interface {
	Exec(ctx context.Context, addr, query string) error
	Exists(ctx context.Context, addr, query string, args ...any) (bool, error)
}

// Runtime is wat de acties naast Env nodig hebben. MountWith zet hem per verzoek in de context.
type Runtime struct {
	Hosts   hosts.Store
	HostsRT hosts.Runtime
	Power   PowerController
	SQL     SQLAdmin
	Rand    func(n int) []byte
}

type runtimeKey struct{}

// WithRuntime geeft een context met rt (ook voor tests).
func WithRuntime(ctx context.Context, rt Runtime) context.Context {
	return context.WithValue(ctx, runtimeKey{}, rt)
}

// needRuntime haalt de Runtime uit ctx; ontbreekt er iets, dan volgt een interne fout (500).
func needRuntime(ctx context.Context) (Runtime, error) {
	rt, ok := ctx.Value(runtimeKey{}).(Runtime)
	if !ok || rt.Hosts == nil || rt.HostsRT.Adapter == nil || rt.Power == nil || rt.SQL == nil || rt.Rand == nil {
		return Runtime{}, errors.New("dbclusters: runtime ontbreekt")
	}
	return rt, nil
}

// ownCluster haalt cluster id op; een cluster van een andere tenant is ErrNotFound (nooit verklappen dat hij bestaat).
func ownCluster(ctx context.Context, env Env, who platform.Principal, id int64) (Cluster, error) {
	c, err := env.Store.GetCluster(ctx, id)
	if err != nil {
		return Cluster{}, err
	}
	if c.TenantID != who.TenantID {
		return Cluster{}, fmt.Errorf("%w: cluster %d", ErrNotFound, id)
	}
	return c, nil
}
