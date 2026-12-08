package dbhealth

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"

	"fosyx-platform/features/dbclusters"
	"fosyx-platform/features/events"
	"fosyx-platform/features/hosts"
)

type fakeHosts struct {
	mu         sync.Mutex
	cs         []hosts.Container
	err        error
	blockFirst bool
	calls      int
}

func (f *fakeHosts) Containers(ctx context.Context) ([]hosts.Container, error) {
	f.mu.Lock()
	f.calls++
	first, cs, err, block := f.calls == 1, f.cs, f.err, f.blockFirst
	f.mu.Unlock()
	if block && first {
		<-ctx.Done()
		return nil, ctx.Err()
	}
	return cs, err
}

func (f *fakeHosts) set(cs []hosts.Container) { f.mu.Lock(); f.cs = cs; f.mu.Unlock() }

type fakeHTTP map[string][]byte

func (f fakeHTTP) Get(_ context.Context, url string) ([]byte, error) {
	if b, ok := f[url]; ok {
		return b, nil
	}
	return nil, errors.New("geen antwoord")
}

type msg struct {
	tenant, topic string
	payload       []byte
}

type fakeEmit struct {
	mu   sync.Mutex
	msgs []msg
	err  error
}

func (f *fakeEmit) Emit(_ context.Context, tenant, topic string, payload []byte) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.err != nil {
		return f.err
	}
	f.msgs = append(f.msgs, msg{tenant, topic, payload})
	return nil
}

func (f *fakeEmit) topics() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	var out []string
	for _, m := range f.msgs {
		out = append(out, m.topic)
	}
	return out
}

type colScene struct {
	env   Env
	rt    Runtime
	hosts *fakeHosts
	em    *fakeEmit
}

func running(vmid int) hosts.Container {
	return hosts.Container{ID: int64(vmid), Name: "n", Status: "running", CPUPct: 10, MemUsed: 1, MemTotal: 2, DiskUsed: 3, DiskTotal: 4}
}

// httpFor maakt antwoorden voor een cluster met nodes 10.0.0.1..n: master op node 1, alle tservers ALIVE.
func httpFor(n int) fakeHTTP {
	h := fakeHTTP{}
	ts := "{\"\":{"
	for i := 1; i <= n; i++ {
		if i > 1 {
			ts += ","
		}
		ts += fmt.Sprintf(`"10.0.0.%d:9100":{"status":"ALIVE","user_tablets_leaders":2,"system_tablets_leaders":1}`, i)
		h[fmt.Sprintf("http://10.0.0.%d:9000/metrics", i)] = []byte(`[{"type":"tablet"},{"type":"tablet"}]`)
	}
	ts += "}}"
	h["http://10.0.0.1:7000/api/v1/tablet-servers"] = []byte(ts)
	h["http://10.0.0.1:7000/api/v1/masters"] = []byte(`{"masters":[{"registration":{"private_rpc_addresses":[{"host":"10.0.0.1"}]},"role":"LEADER"}]}`)
	return h
}

func newColScene(t *testing.T, nodes int) (*colScene, dbclusters.Cluster) {
	t.Helper()
	cs := dbclusters.NewMemStore()
	c, ns := seedCluster(t, cs, 7, "c1", "RUNNING", nodes)
	fh := &fakeHosts{}
	var all []hosts.Container
	for _, n := range ns {
		all = append(all, running(n.ContainerID))
	}
	fh.set(all)
	s := &colScene{env: NewTestEnv(tNow), hosts: fh, em: &fakeEmit{}}
	s.rt = Runtime{Clusters: cs, Hosts: fh, HTTP: httpFor(nodes), Emit: s.em}
	return s, c
}

func (s *colScene) run(t *testing.T) int {
	t.Helper()
	n, err := (&Collector{Env: s.env, RT: s.rt}).RunOnce(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	return n
}

func (s *colScene) stop(vmids ...int) {
	var all []hosts.Container
	for _, c := range s.hosts.cs {
		for _, v := range vmids {
			if c.ID == int64(v) {
				c.Status = "stopped"
			}
		}
		all = append(all, c)
	}
	s.hosts.set(all)
}

func (s *colScene) status(t *testing.T, id int64) string {
	t.Helper()
	c, err := s.rt.Clusters.GetCluster(context.Background(), id)
	if err != nil {
		t.Fatal(err)
	}
	return c.Status
}

func TestCollectorStoresOneSamplePerNodeWithAllFields(t *testing.T) {
	s, c := newColScene(t, 3)
	if n := s.run(t); n != 1 {
		t.Fatalf("gestart: %d", n)
	}
	list, err := s.env.Store.ListSample(context.Background(), 100, 0)
	if err != nil || len(list) != 3 {
		t.Fatalf("%d %v", len(list), err)
	}
	first := list[0]
	if first.TenantID != 7 || first.ClusterID != c.ID || first.Status != NodeUp || first.Bucket != "2026-12-08T10" ||
		first.CPU != 10 || first.MemUsed != 1 || first.MemMax != 2 || first.DiskUsed != 3 || first.DiskMax != 4 ||
		first.Leaders != 3 || first.Tablets != 2 || !first.At.Equal(tNow) {
		t.Errorf("%+v", first)
	}
	if first.MasterRole != "LEADER" || list[1].MasterRole != "" {
		t.Errorf("rollen: %q %q", first.MasterRole, list[1].MasterRole)
	}
	if s.status(t, c.ID) != "RUNNING" || len(s.em.topics()) != 0 {
		t.Error("alles UP: geen statuswijziging en geen event")
	}
}

func TestOnlyCollectableClustersAreMeasured(t *testing.T) {
	s, _ := newColScene(t, 1)
	seedCluster(t, s.rt.Clusters, 7, "nieuw", "PROVISIONING", 1)
	if n := s.run(t); n != 1 {
		t.Errorf("gestart: %d", n)
	}
}

func TestStoppedContainerGivesDegradedAndExactlyOneEventPerChange(t *testing.T) {
	s, c := newColScene(t, 3)
	s.run(t)
	s.stop(102)
	s.run(t)
	if st := s.status(t, c.ID); st != "DEGRADED" {
		t.Fatalf("status %s", st)
	}
	topics := s.em.topics()
	if len(topics) != 2 || topics[0] != "fosyx.7.core.dbhealth.node-changed" || topics[1] != "fosyx.7.core.dbhealth.cluster-changed" {
		t.Fatalf("events: %v", topics)
	}
	s.run(t) // niets verandert
	if len(s.em.topics()) != 2 {
		t.Errorf("ongewijzigde status mag geen event geven: %v", s.em.topics())
	}
	e, _ := events.UnmarshalEvent(s.em.msgs[0].payload)
	var d ChangeData
	if err := json.Unmarshal(e.Data, &d); err != nil || d.Tenant != "7" || d.ClusterID != c.ID || d.Node != 2 || d.OldStatus != "UP" || d.NewStatus != "DOWN" {
		t.Errorf("%+v %v", d, err)
	}
	if s.em.msgs[0].tenant != "7" {
		t.Errorf("tenant %s", s.em.msgs[0].tenant)
	}
}

func TestAllNodesDownStopsClusterAndRecoveryRunsAgain(t *testing.T) {
	s, c := newColScene(t, 2)
	s.run(t)
	s.stop(101, 102)
	s.run(t)
	if s.status(t, c.ID) != "STOPPED" {
		t.Fatal("alle nodes DOWN: STOPPED")
	}
	all := []hosts.Container{running(101), running(102)}
	s.hosts.set(all)
	s.run(t)
	if s.status(t, c.ID) != "RUNNING" {
		t.Error("alle nodes UP: terug naar RUNNING")
	}
}

func TestMasterUnreachableIsUnhealthy(t *testing.T) {
	s, c := newColScene(t, 2)
	s.rt.HTTP = fakeHTTP{}
	s.run(t)
	list, _ := s.env.Store.ListSample(context.Background(), 10, 0)
	if len(list) != 2 || list[0].Status != NodeUnhealthy || s.status(t, c.ID) != "DEGRADED" {
		t.Errorf("%+v %s", list, s.status(t, c.ID))
	}
}

func TestSlowClusterGivesUnknownAndOtherClustersAreStillMeasured(t *testing.T) {
	s, c1 := newColScene(t, 3)
	c2, _ := seedCluster(t, s.rt.Clusters, 7, "c2", "RUNNING", 1)
	s.rt.Timeout = 80 * time.Millisecond
	s.hosts.blockFirst = true
	s.run(t)
	list, _ := s.env.Store.ListSample(context.Background(), 100, 0)
	count := map[string]int{}
	for _, x := range list {
		count[fmt.Sprintf("%d/%s", x.ClusterID, x.Status)]++
	}
	unknown := count[fmt.Sprintf("%d/UNKNOWN", c1.ID)] + count[fmt.Sprintf("%d/UNKNOWN", c2.ID)]
	if len(list) != 4 || (unknown != 3 && unknown != 1) {
		t.Fatalf("%v", count)
	}
	if s.status(t, c1.ID) != "RUNNING" || s.status(t, c2.ID) != "RUNNING" {
		t.Error("clusterstatus blijft ongewijzigd bij UNKNOWN")
	}
}

func TestFailedPublishKeepsStateSoNextRunRetries(t *testing.T) {
	s, c := newColScene(t, 2)
	s.run(t)
	s.stop(101)
	s.em.err = errors.New("outbox stuk")
	s.run(t)
	if s.status(t, c.ID) != "RUNNING" || len(s.em.topics()) != 0 {
		t.Fatal("zonder gelukte publicatie geen statuswijziging")
	}
	s.em.err = nil
	s.run(t)
	if s.status(t, c.ID) != "DEGRADED" || len(s.em.topics()) != 2 {
		t.Errorf("%s %v", s.status(t, c.ID), s.em.topics())
	}
}

func TestPurgeRemovesOnlySamplesOlderThan24Hours(t *testing.T) {
	env := NewTestEnv(tNow)
	ctx := context.Background()
	for _, age := range []time.Duration{25 * time.Hour, 30 * time.Hour, 23 * time.Hour} {
		s := Sample{ClusterID: 1, NodeID: 1, At: tNow.Add(-age), Bucket: BucketOf(tNow.Add(-age)), Status: NodeUp}
		if err := env.Store.CreateSample(ctx, &s); err != nil {
			t.Fatal(err)
		}
	}
	n, err := PurgeOld(ctx, env.Store, tNow)
	left, _ := env.Store.ListSample(ctx, 100, 0)
	if err != nil || n != 2 || len(left) != 1 || !left[0].At.Equal(tNow.Add(-23*time.Hour)) {
		t.Errorf("%d %v %+v", n, err, left)
	}
}

func TestPurgeWorksInBatches(t *testing.T) {
	env := NewTestEnv(tNow)
	ctx := context.Background()
	for i := 0; i < PurgeBatch+5; i++ {
		s := Sample{ClusterID: 1, NodeID: 1, At: tNow.Add(-48 * time.Hour), Bucket: "x", Status: NodeUp}
		_ = env.Store.CreateSample(ctx, &s)
	}
	fresh := Sample{ClusterID: 1, NodeID: 1, At: tNow, Bucket: "y", Status: NodeUp}
	_ = env.Store.CreateSample(ctx, &fresh)
	n, err := PurgeOld(ctx, env.Store, tNow)
	left, _ := env.Store.ListSample(ctx, 10, 0)
	if err != nil || n != PurgeBatch+5 || len(left) != 1 {
		t.Errorf("%d %v %d", n, err, len(left))
	}
}
