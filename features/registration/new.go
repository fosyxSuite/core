package registration

import (
	"context"

	"fosyx-platform/features/audit"
	"fosyx-platform/platform"
)

// New maakt een Registrar voor de CE: gateway op Redis (deps.KV), identiteit, bus en monitoring in het geheugen,
// tenant "default". log mag nil zijn.
func New(deps platform.Deps, log audit.AuditLogger) *Registrar {
	return &Registrar{
		Gateway:  GatewayKV{KV: deps.KV},
		Identity: NewMemIdentity(),
		Bus:      NewMemBus(),
		Monitor:  NewMemMonitor(),
		Audit:    log,
		Tenants: func(context.Context) ([]string, error) {
			return []string{DefaultTenant}, nil
		},
	}
}
