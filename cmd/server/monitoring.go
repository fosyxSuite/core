package main

import (
	"context"

	"fosyx-platform/features/edition"
	"fosyx-platform/features/outbox"
	"fosyx-platform/platform"
)

// newMonitor maakt de Monitor: Redis (deps.KV) achter de Pinger-interface, de bus is beschikbaar als
// deps.Events gezet is, en de collectors voor editie en outbox.
func newMonitor(deps platform.Deps) *platform.Monitor {
	var redis platform.Pinger
	if deps.KV != nil {
		redis = deps.KV
	}
	mon := platform.NewMonitor(redis, func() bool { return deps.Events != nil }, deps.Now)
	mon.Collectors = append(mon.Collectors, collectEdition, collectOutbox)
	return mon
}

// collectEdition zet fosyx_edition_info (CE en EE, de actieve = 1) en fosyx_nodes_max (CE = 1).
func collectEdition(ctx context.Context, reg *platform.Registry) {
	v, err := edition.GetEdition(ctx, edition.Env{}, platform.Principal{}, edition.GetEditionRequest{})
	if err != nil {
		return
	}
	for _, name := range []string{edition.EditionCE, edition.EditionEE} {
		val := 0.0
		if v.Edition == name {
			val = 1
		}
		reg.SetGauge(platform.MetricEdition, platform.Labels{"edition": name}, val)
	}
	nodes := v.MaxNodes
	if nodes < 1 {
		nodes = 1
	}
	reg.SetGauge(platform.MetricNodes, platform.Labels{}, float64(nodes))
}

// collectOutbox zet fosyx_outbox_items per status (pending, sent, dead), opgeteld over alle tenants.
func collectOutbox(ctx context.Context, reg *platform.Registry) {
	var pending, sent, dead int64
	if q := outbox.CurrentQueue(); q != nil {
		tenants, _ := q.Tenants(ctx)
		for _, t := range tenants {
			if c, err := q.Counts(ctx, t); err == nil {
				pending, sent, dead = pending+c.Pending, sent+c.Sent, dead+c.Dead
			}
		}
	}
	for state, n := range map[string]int64{"pending": pending, "sent": sent, "dead": dead} {
		reg.SetGauge(platform.MetricOutbox, platform.Labels{"state": state}, float64(n))
	}
}
