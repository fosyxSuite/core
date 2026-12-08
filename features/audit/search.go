package audit

import (
	"context"
)

// SearchEvents geeft de regels van één tenant, nieuwste eerst, hoogstens q.Limit+1 (voor de Next-cursor).
// Met database: BuildEventQuery met LIMIT limit+1. Zonder (unit-tests): finder uit de opslag + FilterEvents.
func SearchEvents(ctx context.Context, env Env, tenantID string, q EventQuery) ([]AuditEvent, error) {
	limit := NormalizeLimit(q.Limit)
	if env.Deps.DB == nil {
		all, err := env.Store.ListAuditEventsByTenant(ctx, tenantID)
		if err != nil {
			return nil, err
		}
		return FilterEvents(all, q), nil
	}
	sql, args := BuildEventQuery(tenantID, q)
	args[len(args)-1] = limit + 1
	out := []AuditEvent{}
	if err := env.Deps.DB.SelectContext(ctx, &out, env.Deps.DB.Rebind(sql), args...); err != nil {
		return nil, err
	}
	return out, nil
}
