package monitoring

import (
	"context"
	"fmt"
	"fosyx-platform/features/outbox"
	"fosyx-platform/platform"
	"log"
)

// GetMonitoring — GET /api/v1/monitoring.
// Hersteld: het resultaat gaat nu via AttachDatabases (databaseclusters per host, nooit null), zoals de spec-doc zegt.
func GetMonitoring(ctx context.Context, env Env, who platform.Principal, req GetMonitoringRequest) ([]HostMonitor, error) {
	rt, err := needRuntime(ctx)
	if err != nil {
		return nil, err
	}

	refs, err := rt.Source.Hosts(ctx)
	if err != nil {
		return nil, fmt.Errorf("hosts ophalen: %w", err)
	}

	mods, err := rt.Source.Modules(ctx)
	if err != nil {
		log.Printf("monitoring: gateway-register niet beschikbaar, meting gaat door zonder modules")
		mods = nil
	}

	tenant := outbox.TenantKey(ctx, who)

	out := []HostMonitor{}
	for _, ref := range refs {
		hm := MeasureHost(ctx, rt, ref, mods)
		if hm.Status == HostOnline {
			if err := RecordTransitions(ctx, env, rt, tenant, ref, hm.Applicaties); err != nil {
				log.Printf("monitoring: transities vastleggen mislukt voor host %d", ref.ID)
			}
		}
		out = append(out, hm)
	}

	return AttachDatabases(ctx, rt, who.TenantID, out), nil
}
