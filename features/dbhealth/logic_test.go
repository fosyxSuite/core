package dbhealth

import (
	"encoding/json"
	"errors"
	"testing"
	"time"

	"fosyx-platform/features/dbclusters"
	"fosyx-platform/features/events"
	"fosyx-platform/features/hosts"
)

var tNow = time.Date(2026, 12, 8, 10, 30, 0, 0, time.UTC)

func TestBucketsAreUTCHours(t *testing.T) {
	loc := time.FixedZone("x", 3600)
	if got := BucketOf(time.Date(2026, 12, 8, 0, 30, 0, 0, loc)); got != "2026-12-07T23" {
		t.Errorf("bucket %s", got)
	}
	if NextBucket("2026-12-07T23") != "2026-12-08T00" || NextBucket("kapot") != "" {
		t.Error("NextBucket")
	}
}

func TestIsExpiredIsStrictlyOlderThan24h(t *testing.T) {
	if IsExpired(tNow.Add(-24*time.Hour), tNow) {
		t.Error("precies 24 uur is nog niet verlopen")
	}
	if !IsExpired(tNow.Add(-24*time.Hour-time.Second), tNow) {
		t.Error("ouder dan 24 uur is verlopen")
	}
}

func TestCollectableStatuses(t *testing.T) {
	for st, want := range map[string]bool{"RUNNING": true, "DEGRADED": true, "STOPPED": true, "PROVISIONING": false, "FAILED": false, "DELETING": false} {
		if Collectable(st) != want {
			t.Errorf("%s", st)
		}
	}
}

func TestNodeStateFor(t *testing.T) {
	run := hosts.Container{Status: "running"}
	stop := hosts.Container{Status: "stopped"}
	cases := []struct {
		name         string
		p            NodeProbe
		reach, alive bool
		want         string
	}{
		{"proxmox zwijgt", NodeProbe{PVEErr: true, Container: run}, true, true, NodeUnknown},
		{"gestopt", NodeProbe{Container: stop}, true, true, NodeDown},
		{"niet gevonden", NodeProbe{}, true, true, NodeDown},
		{"alles goed", NodeProbe{Container: run}, true, true, NodeUp},
		{"tserver niet alive", NodeProbe{Container: run}, true, false, NodeUnhealthy},
		{"master onbereikbaar", NodeProbe{Container: run}, false, true, NodeUnhealthy},
	}
	for _, c := range cases {
		if got := NodeStateFor(c.p, c.reach, c.alive); got != c.want {
			t.Errorf("%s: %s", c.name, got)
		}
	}
}

func TestDeriveClusterStatus(t *testing.T) {
	cases := []struct {
		cur    string
		states []string
		want   string
	}{
		{"RUNNING", []string{"DOWN", "DOWN", "DOWN"}, "STOPPED"},
		{"RUNNING", []string{"UP", "DOWN", "UP"}, "DEGRADED"},
		{"RUNNING", []string{"UP", "UNHEALTHY", "UP"}, "DEGRADED"},
		{"DEGRADED", []string{"UP", "UP", "UP"}, "RUNNING"},
		{"STOPPED", []string{"UP", "UP"}, "RUNNING"},
		{"RUNNING", []string{"UNKNOWN", "UNKNOWN"}, "RUNNING"},
		{"DEGRADED", []string{"UNKNOWN", "UP"}, "DEGRADED"},
		{"FAILED", []string{"UP", "UP"}, "FAILED"},
		{"RUNNING", nil, "RUNNING"},
	}
	for _, c := range cases {
		if got := DeriveClusterStatus(c.cur, c.states); got != c.want {
			t.Errorf("%s %v: %s", c.cur, c.states, got)
		}
	}
}

func TestParseTserverStats(t *testing.T) {
	body := []byte(`{"":{"10.0.0.1:9100":{"status":"ALIVE","user_tablets_leaders":3,"system_tablets_leaders":1},"10.0.0.2:9100":{"status":"DEAD","user_tablets_leaders":0,"system_tablets_leaders":0}}}`)
	got, err := ParseTserverStats(body)
	if err != nil {
		t.Fatal(err)
	}
	if !got["10.0.0.1"].Alive || got["10.0.0.1"].Leaders != 4 || got["10.0.0.2"].Alive {
		t.Errorf("%+v", got)
	}
	if _, err := ParseTserverStats([]byte("geen json")); err == nil {
		t.Error("ongeldige JSON moet falen")
	}
}

func TestParseMasterRoles(t *testing.T) {
	body := []byte(`{"masters":[{"registration":{"private_rpc_addresses":[{"host":"10.0.0.1","port":7100}]},"role":"LEADER"},{"registration":{"private_rpc_addresses":[{"host":"10.0.0.2"}]},"role":"FOLLOWER"}]}`)
	got, err := ParseMasterRoles(body)
	if err != nil || got["10.0.0.1"] != "LEADER" || got["10.0.0.2"] != "FOLLOWER" {
		t.Errorf("%v %v", got, err)
	}
	if _, err := ParseMasterRoles([]byte("[")); err == nil {
		t.Error("ongeldige JSON moet falen")
	}
}

func TestParseTabletCount(t *testing.T) {
	n, err := ParseTabletCount([]byte(`[{"type":"server"},{"type":"tablet"},{"type":"tablet"}]`))
	if err != nil || n != 2 {
		t.Errorf("%d %v", n, err)
	}
	if _, err := ParseTabletCount([]byte("x")); err == nil {
		t.Error("ongeldige JSON moet falen")
	}
}

func TestNewSampleMapsContainerAndClampsCPU(t *testing.T) {
	in := SampleInput{TenantID: 7, ClusterID: 3, NodeID: 9, At: tNow, State: NodeUp, Role: "LEADER", Leaders: 4, Tablets: 12,
		Container: hosts.Container{CPUPct: 12.34, MemUsed: 100, MemTotal: 200, DiskUsed: 1000, DiskTotal: 5000}}
	s := NewSample(in)
	if s.TenantID != 7 || s.ClusterID != 3 || s.NodeID != 9 || s.Bucket != "2026-12-08T10" || !s.At.Equal(tNow) ||
		s.Status != NodeUp || s.MasterRole != "LEADER" || s.CPU != 12.3 || s.MemUsed != 100 || s.MemMax != 200 ||
		s.DiskUsed != 1000 || s.DiskMax != 5000 || s.Leaders != 4 || s.Tablets != 12 {
		t.Errorf("%+v", s)
	}
	in.Container.CPUPct = 250
	if NewSample(in).CPU != 100 {
		t.Error("CPU boven 100 begrenzen")
	}
	in.Container.CPUPct = -3
	if NewSample(in).CPU != 0 {
		t.Error("negatieve CPU wordt 0")
	}
}

func TestToNodeHealth(t *testing.T) {
	n := dbclusters.Node{ID: 5, Seq: 2, IP: "10.0.0.2/24", ProxmoxNode: "pve", ContainerID: 102}
	empty := ToNodeHealth(n, Sample{}, false)
	if empty.Status != NodeUnknown || empty.SampledAt != "" || empty.NodeID != 5 || empty.Seq != 2 || empty.ContainerID != 102 {
		t.Errorf("%+v", empty)
	}
	s := Sample{NodeID: 5, At: tNow, Status: NodeUp, MasterRole: "LEADER", CPU: 12.5, MemUsed: 300, MemMax: 200, DiskUsed: 10, DiskMax: 40, Leaders: 2, Tablets: 8}
	h := ToNodeHealth(n, s, true)
	if h.Status != NodeUp || h.CPUPercent != 12.5 || h.MemFree != 0 || h.MemTotal != 200 || h.DiskFree != 30 ||
		h.SampledAt != "2026-12-08T10:30:00Z" || h.MasterRole != "LEADER" || h.Leaders != 2 || h.Tablets != 8 {
		t.Errorf("%+v", h)
	}
}

func TestToTrendPointsFiltersAndSorts(t *testing.T) {
	cut := tNow.Add(-24 * time.Hour)
	ss := []Sample{
		{NodeID: 2, At: tNow.Add(-time.Minute)}, {NodeID: 1, At: tNow.Add(-time.Minute)},
		{NodeID: 1, At: tNow.Add(-2 * time.Minute), CPU: 5}, {NodeID: 1, At: cut.Add(-time.Second)},
	}
	pts := ToTrendPoints(ss, "", cut)
	if len(pts) != 3 || pts[0].CPUPercent != 5 || pts[1].NodeID != 1 || pts[2].NodeID != 2 {
		t.Errorf("%+v", pts)
	}
	if got := ToTrendPoints(ss, "2", cut); len(got) != 1 || got[0].NodeID != 2 {
		t.Errorf("%+v", got)
	}
	if got := ToTrendPoints(ss, "99", cut); got == nil || len(got) != 0 {
		t.Errorf("onbekende node: %+v", got)
	}
}

func TestTrendStart(t *testing.T) {
	first := "2026-12-07T10"
	cases := []struct{ after, want string }{{"", first}, {"2026-12-07T05", first}, {"2026-12-08T08", "2026-12-08T09"}}
	for _, c := range cases {
		got, err := TrendStart(c.after, tNow)
		if err != nil || got != c.want {
			t.Errorf("%q: %q %v", c.after, got, err)
		}
	}
	if _, err := TrendStart("morgen", tNow); !errors.Is(err, ErrInvalidCursor) {
		t.Errorf("ongeldige cursor: %v", err)
	}
}

func TestBuildStatusEventNodeAndCluster(t *testing.T) {
	ch := StatusChange{Tenant: "7", ClusterID: 3, ClusterName: "c1", NodeID: 9, NodeSeq: 2, Scope: ScopeNode, Old: NodeUp, New: NodeDown, At: tNow}
	topic, payload, err := BuildStatusEvent(ch, "abc123")
	if err != nil || topic != "fosyx.7.core.dbhealth.node-changed" {
		t.Fatalf("%s %v", topic, err)
	}
	e, err := events.UnmarshalEvent(payload)
	if err != nil || e.ID != "abc123" || e.TenantID != "7" || e.Source != EventSource {
		t.Fatalf("%+v %v", e, err)
	}
	var d ChangeData
	if err := json.Unmarshal(e.Data, &d); err != nil || d.Tenant != "7" || d.ClusterID != 3 || d.NodeID != 9 ||
		d.OldStatus != "UP" || d.NewStatus != "DOWN" || d.Scope != ScopeNode {
		t.Errorf("%+v %v", d, err)
	}
	ch = StatusChange{Tenant: "Ongeldig Tenant", ClusterID: 3, Scope: ScopeCluster, Old: "RUNNING", New: "DEGRADED", At: tNow}
	topic, _, err = BuildStatusEvent(ch, "x1")
	if err != nil || topic != "fosyx.default.core.dbhealth.cluster-changed" {
		t.Errorf("%s %v", topic, err)
	}
}
