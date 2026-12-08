package hostperms

import (
	"context"
	"errors"
	"fmt"

	"fosyx-platform/features/hosts"
)

// Runtime is wat de acties naast Env nodig hebben. MountWith zet hem per verzoek in de context.
type Runtime struct {
	Hosts   hosts.Store
	HostsRT hosts.Runtime
	Perms   PermSource
	SSH     SSHRunner
	Resume  ResumeFunc // mag nil zijn
	Audit   AuditFunc  // mag nil zijn
	Log     func(string)
}

type runtimeKey struct{}

// WithRuntime geeft een context met rt (ook voor tests).
func WithRuntime(ctx context.Context, rt Runtime) context.Context {
	return context.WithValue(ctx, runtimeKey{}, rt)
}

func needRuntime(ctx context.Context) (Runtime, error) {
	rt, ok := ctx.Value(runtimeKey{}).(Runtime)
	if !ok || rt.Hosts == nil || rt.Perms == nil || rt.SSH == nil {
		return Runtime{}, errors.New("hostperms: runtime ontbreekt")
	}
	return rt, nil
}

// logf schrijft een regel via rt.Log (of nergens). Geef nooit geheimen mee.
func (rt Runtime) logf(format string, args ...any) {
	if rt.Log != nil {
		rt.Log(fmt.Sprintf(format, args...))
	}
}
