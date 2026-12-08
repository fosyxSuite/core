package dbhealth

import (
	"context"
	"fosyx-platform/platform"
	"sort"
	"time"
)

// Acties: één functie per endpoint. De HTTP-laag (gen_handler.go) roept ze aan.
// Gebruik env.Store voor opslag, env.Now() voor de tijd en env.Events voor live-events.

// GetClusterHealth — GET /api/v1/databases/clusters/{id}/health.
// Laatste meting per node van een cluster van de eigen tenant. (1) rt, err := needRuntime(ctx); cl, err :=
// ownCluster(ctx, rt, who, req.ID) (runtime.go; andere tenant of onbekend = ErrNotFound; fout ongewijzigd teruggeven).
// (2) nodes, err := rt.Clusters.ListNodesByCluster(ctx, cl.ID) (staat op Seq). (3) latest, err :=
// LatestSamples(ctx, env.Store, cl.ID, env.Now(), len(nodes)). (4) Per node: s, has := latest[n.ID]; ToNodeHealth(n, s, has).
// (5) return ClusterHealth{ClusterID: cl.ID, Status: cl.Status, Nodes: (nooit nil, op Seq), SampledAt: de nieuwste At van
// de gevonden metingen als RFC3339 UTC, leeg als er geen enkele meting is}. Een node zonder meting heeft status UNKNOWN.
// Fouten: ErrNotFound.
func GetClusterHealth(ctx context.Context, env Env, who platform.Principal, req GetClusterHealthRequest) (ClusterHealth, error) {
	rt, err := needRuntime(ctx)
	if err != nil {
		return ClusterHealth{}, err
	}
	cl, err := ownCluster(ctx, rt, who, req.ID)
	if err != nil {
		return ClusterHealth{}, err
	}
	nodes, err := rt.Clusters.ListNodesByCluster(ctx, cl.ID)
	if err != nil {
		return ClusterHealth{}, err
	}
	latest, err := LatestSamples(ctx, env.Store, cl.ID, env.Now(), len(nodes))
	if err != nil {
		return ClusterHealth{}, err
	}
	out := ClusterHealth{
		ClusterID: cl.ID,
		Status:    cl.Status,
		Nodes:     make([]NodeHealth, 0, len(nodes)),
	}
	var newest time.Time
	found := false
	for _, n := range nodes {
		s, has := latest[n.ID]
		out.Nodes = append(out.Nodes, ToNodeHealth(n, s, has))
		if has && (!found || s.At.After(newest)) {
			newest, found = s.At, true
		}
	}
	sort.SliceStable(out.Nodes, func(i, j int) bool { return out.Nodes[i].Seq < out.Nodes[j].Seq })
	if found {
		out.SampledAt = newest.UTC().Format(time.RFC3339)
	}
	return out, nil
}

// GetClusterTrend — GET /api/v1/databases/clusters/{id}/health/trend.
// Trend van de laatste 24 uur, één uurbucket per pagina. Cluster ophalen en tenant controleren zoals GetClusterHealth
// (ErrNotFound). now := env.Now(); cutoff := now.Add(-Retention); b, err := TrendStart(req.After, now) (fout ongewijzigd:
// ErrInvalidCursor). last := BucketOf(now). Herhaal hoogstens MaxTrendBuckets keer: samples, err :=
// env.Store.ListSamplesByBucket(ctx, cl.ID, b); pts := ToTrendPoints(samples, req.Node, cutoff). Is len(pts) > 0 of b >= last:
// return TrendPage{Items: pts, Next: b als b < last, anders ""}. Anders b = NextBucket(b) en door. Na de lus:
// TrendPage{Items: []TrendPoint{}, Next: ""}. Items is nooit nil. Een onbekende node geeft 200 met lege Items.
// Fouten: ErrNotFound, ErrInvalidCursor.
func GetClusterTrend(ctx context.Context, env Env, who platform.Principal, req GetClusterTrendRequest) (TrendPage, error) {
	rt, err := needRuntime(ctx)
	if err != nil {
		return TrendPage{}, err
	}
	cl, err := ownCluster(ctx, rt, who, req.ID)
	if err != nil {
		return TrendPage{}, err
	}
	now := env.Now()
	cutoff := now.Add(-Retention)
	b, err := TrendStart(req.After, now)
	if err != nil {
		return TrendPage{}, err
	}
	last := BucketOf(now)
	for i := 0; i < MaxTrendBuckets; i++ {
		samples, err := env.Store.ListSamplesByBucket(ctx, cl.ID, b)
		if err != nil {
			return TrendPage{}, err
		}
		pts := ToTrendPoints(samples, req.Node, cutoff)
		if len(pts) > 0 || b >= last {
			next := ""
			if b < last {
				next = b
			}
			return TrendPage{Items: pts, Next: next}, nil
		}
		b = NextBucket(b)
	}
	return TrendPage{Items: []TrendPoint{}, Next: ""}, nil
}
