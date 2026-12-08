package dbpct

import (
	"context"
	"errors"

	"fosyx-platform/features/hosts"
)

// Runtime is wat de acties naast Env nodig hebben: de hostopslag, de Proxmox-koppeling van hosts en de uitvoerder.
// MountWith zet hem per verzoek in de context.
type Runtime struct {
	Hosts   hosts.Store
	HostsRT hosts.Runtime
	Exec    *Executor
}

type runtimeKey struct{}

// WithRuntime geeft een context met rt (ook voor tests).
func WithRuntime(ctx context.Context, rt Runtime) context.Context {
	return context.WithValue(ctx, runtimeKey{}, rt)
}

// needRuntime haalt de Runtime uit ctx; ontbreekt er iets, dan volgt een interne fout (500).
func needRuntime(ctx context.Context) (Runtime, error) {
	rt, ok := ctx.Value(runtimeKey{}).(Runtime)
	if !ok || rt.Hosts == nil || rt.HostsRT.Adapter == nil || rt.Exec == nil || rt.Exec.Runner == nil {
		return Runtime{}, errors.New("dbpct: runtime ontbreekt")
	}
	return rt, nil
}
