package dbhealth

import (
	"context"
	"errors"
	"testing"
	"time"

	"fosyx-platform/features/dbclusters"
	"fosyx-platform/platform"
)

var who7 = platform.Principal{ID: 1, Username: "root", Role: "admin", TenantID: 7}

// seedCluster maakt een cluster met n nodes (IP 10.0.0.<i>/24, container 100+i) in een nieuwe clusteropslag.
func seedCluster(t *testing.T, cs dbclusters.Store, tenant int64, name, status string, n int) (dbclusters.Cluster, []dbclusters.Node) {
	t.Helper()
	ctx := context.Background()
	c := dbclusters.Cluster{TenantID: tenant, Name: name, NameLower: name, Status: status, NodeCount: n, CreatedAt: tNow, UpdatedAt: tNow}
	if err := cs.CreateCluster(ctx, &c); err != nil {
		t.Fatal(err)
	}
	var nodes []dbclusters.Node
	for i := 1; i <= n; i++ {
		nd := dbclusters.Node{ClusterID: c.ID, Seq: i, ContainerID: 100 + i, IP: "10.0.0." + string(rune('0'+i)) + "/24", Status: "RUNNING", CreatedAt: tNow}
		if err := cs.CreateNode(ctx, &nd); err != nil {
			t.Fatal(err)
		}
		nodes = append(nodes, nd)
	}
	return c, nodes
}

func apiScene(t *testing.T) (context.Context, Env, Runtime) {
	t.Helper()
	rt := Runtime{Clusters: dbclusters.NewMemStore()}
	return WithRuntime(context.Background(), rt), NewTestEnv(tNow), rt
}

func addSample(t *testing.T, env Env, c dbclusters.Cluster, n dbclusters.Node, at time.Time, status string, cpu float64) {
	t.Helper()
	s := NewSample(SampleInput{TenantID: c.TenantID, ClusterID: c.ID, NodeID: n.ID, At: at, State: status})
	s.CPU = cpu
	if err := env.Store.CreateSample(context.Background(), &s); err != nil {
		t.Fatal(err)
	}
}

func TestHealthReturnsLatestPerNodeInOrderAndUnknownWithoutSample(t *testing.T) {
	ctx, env, rt := apiScene(t)
	c, nodes := seedCluster(t, rt.Clusters, 7, "c1", "RUNNING", 3)
	addSample(t, env, c, nodes[0], tNow.Add(-40*time.Second), NodeUp, 10)
	addSample(t, env, c, nodes[0], tNow.Add(-10*time.Second), NodeDown, 20)
	addSample(t, env, c, nodes[1], tNow.Add(-70*time.Minute), NodeUp, 30) // vorige uurbucket
	h, err := GetClusterHealth(ctx, env, who7, GetClusterHealthRequest{ID: c.ID})
	if err != nil {
		t.Fatal(err)
	}
	if h.ClusterID != c.ID || h.Status != "RUNNING" || len(h.Nodes) != 3 {
		t.Fatalf("%+v", h)
	}
	if h.Nodes[0].Seq != 1 || h.Nodes[0].Status != NodeDown || h.Nodes[0].CPUPercent != 20 {
		t.Errorf("node 1: %+v", h.Nodes[0])
	}
	if h.Nodes[1].Status != NodeUp || h.Nodes[1].CPUPercent != 30 {
		t.Errorf("node 2: %+v", h.Nodes[1])
	}
	if h.Nodes[2].Status != NodeUnknown || h.Nodes[2].SampledAt != "" {
		t.Errorf("node 3: %+v", h.Nodes[2])
	}
	if h.SampledAt != tNow.Add(-10*time.Second).Format(time.RFC3339) {
		t.Errorf("SampledAt %s", h.SampledAt)
	}
}

func TestHealthWithoutNodesHasEmptyNonNilNodes(t *testing.T) {
	ctx, env, rt := apiScene(t)
	c, _ := seedCluster(t, rt.Clusters, 7, "leeg", "STOPPED", 0)
	h, err := GetClusterHealth(ctx, env, who7, GetClusterHealthRequest{ID: c.ID})
	if err != nil || h.Nodes == nil || len(h.Nodes) != 0 || h.SampledAt != "" {
		t.Errorf("%+v %v", h, err)
	}
}

func TestOtherTenantOrMissingClusterIsNotFoundForBothEndpoints(t *testing.T) {
	ctx, env, rt := apiScene(t)
	c, _ := seedCluster(t, rt.Clusters, 8, "vreemd", "RUNNING", 1)
	for _, id := range []int64{c.ID, 9999} {
		if _, err := GetClusterHealth(ctx, env, who7, GetClusterHealthRequest{ID: id}); !errors.Is(err, ErrNotFound) {
			t.Errorf("health %d: %v", id, err)
		}
		if _, err := GetClusterTrend(ctx, env, who7, GetClusterTrendRequest{ID: id}); !errors.Is(err, ErrNotFound) {
			t.Errorf("trend %d: %v", id, err)
		}
	}
}

func TestTrendPagesPerHourBucketWithCursor(t *testing.T) {
	ctx, env, rt := apiScene(t)
	c, nodes := seedCluster(t, rt.Clusters, 7, "c1", "RUNNING", 2)
	addSample(t, env, c, nodes[0], time.Date(2026, 12, 7, 9, 50, 0, 0, time.UTC), NodeUp, 1)  // ouder dan 24 uur
	addSample(t, env, c, nodes[0], time.Date(2026, 12, 7, 10, 10, 0, 0, time.UTC), NodeUp, 2) // bucket ok, maar voor cutoff
	addSample(t, env, c, nodes[0], time.Date(2026, 12, 8, 8, 10, 0, 0, time.UTC), NodeUp, 3)
	addSample(t, env, c, nodes[1], time.Date(2026, 12, 8, 8, 50, 0, 0, time.UTC), NodeDown, 4)
	addSample(t, env, c, nodes[0], time.Date(2026, 12, 8, 10, 20, 0, 0, time.UTC), NodeUp, 5)

	p1, err := GetClusterTrend(ctx, env, who7, GetClusterTrendRequest{ID: c.ID})
	if err != nil || len(p1.Items) != 2 || p1.Next != "2026-12-08T08" || p1.Items[0].CPUPercent != 3 {
		t.Fatalf("pagina 1: %+v %v", p1, err)
	}
	p2, err := GetClusterTrend(ctx, env, who7, GetClusterTrendRequest{ID: c.ID, After: p1.Next})
	if err != nil || len(p2.Items) != 1 || p2.Next != "" || p2.Items[0].CPUPercent != 5 {
		t.Fatalf("pagina 2: %+v %v", p2, err)
	}
}

func TestTrendFiltersNodeAndUnknownNodeIsEmpty(t *testing.T) {
	ctx, env, rt := apiScene(t)
	c, nodes := seedCluster(t, rt.Clusters, 7, "c1", "RUNNING", 2)
	addSample(t, env, c, nodes[0], tNow.Add(-time.Minute), NodeUp, 1)
	addSample(t, env, c, nodes[1], tNow.Add(-time.Minute), NodeUp, 2)
	one, err := GetClusterTrend(ctx, env, who7, GetClusterTrendRequest{ID: c.ID, Node: itoa(nodes[1].ID)})
	if err != nil || len(one.Items) != 1 || one.Items[0].NodeID != nodes[1].ID {
		t.Errorf("%+v %v", one, err)
	}
	none, err := GetClusterTrend(ctx, env, who7, GetClusterTrendRequest{ID: c.ID, Node: "424242"})
	if err != nil || none.Items == nil || len(none.Items) != 0 || none.Next != "" {
		t.Errorf("%+v %v", none, err)
	}
}

func TestTrendInvalidCursorIsErrInvalidCursor(t *testing.T) {
	ctx, env, rt := apiScene(t)
	c, _ := seedCluster(t, rt.Clusters, 7, "c1", "RUNNING", 1)
	_, err := GetClusterTrend(ctx, env, who7, GetClusterTrendRequest{ID: c.ID, After: "kapot"})
	if !errors.Is(err, ErrInvalidCursor) || err.Error() != "invalid trend cursor" {
		t.Errorf("%v", err)
	}
}

func TestTenantStatusesListsClustersWithNodeStatus(t *testing.T) {
	_, env, rt := apiScene(t)
	c, nodes := seedCluster(t, rt.Clusters, 7, "c1", "DEGRADED", 2)
	seedCluster(t, rt.Clusters, 8, "vreemd", "RUNNING", 1)
	addSample(t, env, c, nodes[0], tNow.Add(-time.Second), NodeDown, 1)
	got, err := TenantStatuses(context.Background(), env, rt, 7)
	if err != nil || len(got) != 1 || got[0].Status != "DEGRADED" || len(got[0].Nodes) != 2 {
		t.Fatalf("%+v %v", got, err)
	}
	if got[0].Nodes[0].Status != NodeDown || got[0].Nodes[1].Status != NodeUnknown {
		t.Errorf("%+v", got[0].Nodes)
	}
	none, err := TenantStatuses(context.Background(), env, rt, 99)
	if err != nil || none == nil || len(none) != 0 {
		t.Errorf("%+v %v", none, err)
	}
}

func itoa(n int64) string { return BucketlessItoa(n) }
