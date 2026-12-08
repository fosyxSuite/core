package outbox

import (
	"context"
	"fosyx-platform/platform"
)

// GetStats — GET /api/v1/outbox/stats.
// Geeft de tellers van de outbox van de EIGEN tenant, alleen voor admin.
func GetStats(ctx context.Context, env Env, who platform.Principal, req GetStatsRequest) (StatsView, error) {
	tenant := TenantKey(ctx, who)
	c, err := CurrentQueue().Counts(ctx, tenant)
	if err != nil {
		return StatsView{}, err
	}
	return StatsView{TenantID: tenant, Pending: c.Pending, Sent: c.Sent, Dead: c.Dead}, nil
}
