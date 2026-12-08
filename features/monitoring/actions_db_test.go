package monitoring

import (
	"context"
	"errors"
	"testing"

	"fosyx-platform/features/dbhealth"
	"fosyx-platform/platform"
)

type fakeDB struct {
	tenant int64
	list   []dbhealth.ClusterStatus
	err    error
}

func (f *fakeDB) DBClusters(_ context.Context, tenantID int64) ([]dbhealth.ClusterStatus, error) {
	f.tenant = tenantID
	return f.list, f.err
}

func dbScene(db DBSource) *scene {
	s := newScene()
	s.ctx = WithRuntime(context.Background(), Runtime{Source: s.src, Prober: s.pr, Emit: s.em, DB: db})
	return s
}

func TestMonitoringShowsDatabaseClusterAndNodeStatus(t *testing.T) {
	db := &fakeDB{list: []dbhealth.ClusterStatus{{ID: 3, Name: "c1", Status: "DEGRADED", Nodes: []dbhealth.NodeBrief{
		{NodeID: 1, Seq: 1, Status: "UP"}, {NodeID: 2, Seq: 2, Status: "DOWN"}}}}}
	s := dbScene(db)
	who := platform.Principal{ID: 1, Role: "admin", TenantID: 7}
	out, err := GetMonitoring(s.ctx, s.env, who, GetMonitoringRequest{})
	if err != nil || len(out) != 1 {
		t.Fatalf("%+v %v", out, err)
	}
	if db.tenant != 7 || len(out[0].Databases) != 1 || out[0].Databases[0].Status != "DEGRADED" || out[0].Databases[0].Nodes[1].Status != "DOWN" {
		t.Errorf("tenant %d: %+v", db.tenant, out[0].Databases)
	}
}

func TestMonitoringDatabasesNeverNullWithoutSourceOrOnError(t *testing.T) {
	for _, db := range []DBSource{nil, &fakeDB{err: errors.New("stuk")}} {
		s := dbScene(db)
		out, err := GetMonitoring(s.ctx, s.env, admin, GetMonitoringRequest{})
		if err != nil || len(out) != 1 || out[0].Databases == nil || len(out[0].Databases) != 0 {
			t.Errorf("%+v %v", out, err)
		}
	}
}

func TestAttachDatabasesSetsListOnEveryHost(t *testing.T) {
	db := &fakeDB{list: []dbhealth.ClusterStatus{{ID: 1, Name: "x", Status: "RUNNING", Nodes: []dbhealth.NodeBrief{}}}}
	got := AttachDatabases(context.Background(), Runtime{DB: db}, 4, []HostMonitor{{ID: 1}, {ID: 2}})
	if len(got[0].Databases) != 1 || len(got[1].Databases) != 1 || db.tenant != 4 {
		t.Errorf("%+v", got)
	}
}
