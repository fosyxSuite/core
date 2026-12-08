package dbclusters

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"

	"fosyx-platform/features/hosts"
)

type fakePower struct {
	calls    []string
	failVMID int
}

func (f *fakePower) Do(_ context.Context, _ hosts.Conn, vmid int, op string) error {
	f.calls = append(f.calls, fmt.Sprintf("%s:%d", op, vmid))
	if vmid == f.failVMID {
		return errors.New("boem")
	}
	return nil
}

type fakeAdapter struct {
	hosts.Adapter
	err error
}

func (a *fakeAdapter) Check(context.Context, hosts.Conn) error { return a.err }

type fakeSQL struct {
	execs        []string
	roles, dbs   map[string]bool
	failExecFrom int // 1-based: vanaf deze Exec een fout; 0 = nooit
}

func (s *fakeSQL) Exec(_ context.Context, _ string, q string) error {
	s.execs = append(s.execs, q)
	if s.failExecFrom > 0 && len(s.execs) >= s.failExecFrom {
		return errors.New("sql-fout")
	}
	return nil
}

func (s *fakeSQL) Exists(_ context.Context, _ string, q string, args ...any) (bool, error) {
	name, _ := args[0].(string)
	if strings.Contains(q, "pg_roles") {
		return s.roles[name], nil
	}
	return s.dbs[name], nil
}

type fx struct {
	env     Env
	ctx     context.Context
	power   *fakePower
	sql     *fakeSQL
	adapter *fakeAdapter
}

func newFx(t *testing.T) fx {
	t.Helper()
	key := bytes.Repeat([]byte{7}, 32)
	enc, err := hosts.EncryptSecret(key, "geheim-token", bytes.Repeat([]byte{1}, 12))
	if err != nil {
		t.Fatal(err)
	}
	hs := hosts.NewMemStore()
	h := hosts.Host{Name: "pve", Address: "https://pve:8006", TokenID: "root@pam!core", TokenSecretEnc: enc,
		Status: "online", CreatedAt: t0, LastSeenAt: t0}
	if err := hs.CreateHost(context.Background(), &h); err != nil {
		t.Fatal(err)
	}
	f := fx{env: NewTestEnv(t0), power: &fakePower{}, sql: &fakeSQL{roles: map[string]bool{}, dbs: map[string]bool{}},
		adapter: &fakeAdapter{}}
	rt := Runtime{Hosts: hs, HostsRT: hosts.Runtime{Adapter: f.adapter, Key: key}, Power: f.power, SQL: f.sql,
		Rand: func(n int) []byte {
			b := make([]byte, n)
			for i := range b {
				b[i] = byte(i)
			}
			return b
		}}
	f.ctx = WithRuntime(context.Background(), rt)
	return f
}

var admin1 = whoOf(1, "admin")

// mk maakt een cluster met één node per opgegeven nodestatus (containers 101, 102, ...; IP 10.0.0.<n>).
func (f fx) mk(t *testing.T, tenant int64, status string, nodeStatuses ...string) (Cluster, []Node) {
	t.Helper()
	name := fmt.Sprintf("c%d", len(f.power.calls)+int(tenant)*100+len(status))
	c := Cluster{TenantID: tenant, Name: name, NameLower: name, Version: "2025.1", NodeCount: len(nodeStatuses),
		Status: status, PasswordCipher: "CIPHER", CreatedAt: t0, UpdatedAt: t0}
	if err := f.env.Store.CreateCluster(f.ctx, &c); err != nil {
		t.Fatal(err)
	}
	var nodes []Node
	for i, s := range nodeStatuses {
		n := Node{ClusterID: c.ID, Seq: i + 1, ContainerID: 101 + i, IP: fmt.Sprintf("10.0.0.%d", i+1), Status: s, CreatedAt: t0}
		if err := f.env.Store.CreateNode(f.ctx, &n); err != nil {
			t.Fatal(err)
		}
		nodes = append(nodes, n)
	}
	return c, nodes
}

func (f fx) status(t *testing.T, id int64) string {
	t.Helper()
	c, err := f.env.Store.GetCluster(f.ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	return c.Status
}

func (f fx) nodeStatuses(t *testing.T, id int64) []string {
	t.Helper()
	ns, _ := f.env.Store.ListNodesByCluster(f.ctx, id)
	var out []string
	for _, n := range ns {
		out = append(out, n.Status)
	}
	return out
}

func TestStartClusterStartsAllNodes(t *testing.T) {
	f := newFx(t)
	c, _ := f.mk(t, 1, StatusStopped, NodeStopped, NodeStopped)
	res, err := StartCluster(f.ctx, f.env, admin1, StartClusterRequest{ID: c.ID})
	if err != nil || res.Status != StatusRunning || res.ClusterID != c.ID {
		t.Fatalf("%+v %v", res, err)
	}
	if strings.Join(f.power.calls, ",") != "start:101,start:102" {
		t.Errorf("calls %v", f.power.calls)
	}
	if got := f.nodeStatuses(t, c.ID); got[0] != NodeRunning || got[1] != NodeRunning || f.status(t, c.ID) != StatusRunning {
		t.Errorf("%v", got)
	}
}

func TestStopClusterFromRunningAndDegraded(t *testing.T) {
	for _, st := range []string{StatusRunning, StatusDegraded} {
		f := newFx(t)
		c, _ := f.mk(t, 1, st, NodeRunning, NodeStopped)
		res, err := StopCluster(f.ctx, f.env, admin1, StopClusterRequest{ID: c.ID})
		if err != nil || res.Status != StatusStopped || f.status(t, c.ID) != StatusStopped {
			t.Fatalf("%s: %+v %v", st, res, err)
		}
		if got := f.nodeStatuses(t, c.ID); got[0] != NodeStopped || got[1] != NodeStopped {
			t.Errorf("%s: %v", st, got)
		}
	}
}

func TestWrongStatusIs409AndChangesNothing(t *testing.T) {
	cases := []struct{ status, action string }{
		{StatusRunning, "start"}, {StatusStopped, "stop"}, {StatusProvisioning, "delete"}, {StatusDeleting, "delete"},
		{StatusProvisioning, "start"}, {StatusFailed, "stop"},
	}
	for _, c := range cases {
		f := newFx(t)
		cl, _ := f.mk(t, 1, c.status, NodeRunning)
		var err error
		switch c.action {
		case "start":
			_, err = StartCluster(f.ctx, f.env, admin1, StartClusterRequest{ID: cl.ID})
		case "stop":
			_, err = StopCluster(f.ctx, f.env, admin1, StopClusterRequest{ID: cl.ID})
		default:
			err = DeleteCluster(f.ctx, f.env, admin1, DeleteClusterRequest{ID: cl.ID})
		}
		if !errors.Is(err, ErrInvalidTransition) || len(f.power.calls) != 0 || f.status(t, cl.ID) != c.status {
			t.Errorf("%+v: err %v calls %v status %s", c, err, f.power.calls, f.status(t, cl.ID))
		}
	}
}

func TestDeleteClusterRemovesContainersNodesAndCluster(t *testing.T) {
	f := newFx(t)
	c, _ := f.mk(t, 1, StatusRunning, NodeRunning, NodeRunning)
	if err := DeleteCluster(f.ctx, f.env, admin1, DeleteClusterRequest{ID: c.ID}); err != nil {
		t.Fatal(err)
	}
	if strings.Join(f.power.calls, ",") != "stop:101,delete:101,stop:102,delete:102" {
		t.Errorf("calls %v", f.power.calls)
	}
	page, _ := ListClusters(f.ctx, f.env, admin1, ListClustersRequest{})
	if len(page.Items) != 0 {
		t.Errorf("cluster staat nog in de lijst: %+v", page.Items)
	}
	if ns, _ := f.env.Store.ListNodesByCluster(f.ctx, c.ID); len(ns) != 0 {
		t.Errorf("nodes over: %v", ns)
	}
}

func TestDeleteFailureMarksFailedAndKeepsCluster(t *testing.T) {
	f := newFx(t)
	c, _ := f.mk(t, 1, StatusRunning, NodeRunning, NodeRunning)
	f.power.failVMID = 102
	err := DeleteCluster(f.ctx, f.env, admin1, DeleteClusterRequest{ID: c.ID})
	if !errors.Is(err, ErrContainerAction) || f.status(t, c.ID) != StatusFailed {
		t.Fatalf("%v %s", err, f.status(t, c.ID))
	}
}

func TestHostUnreachableKeepsOldStatus(t *testing.T) {
	f := newFx(t)
	f.adapter.err = errors.New("timeout")
	c, _ := f.mk(t, 1, StatusStopped, NodeStopped)
	_, err := StartCluster(f.ctx, f.env, admin1, StartClusterRequest{ID: c.ID})
	if !errors.Is(err, ErrHostUnreachable) || f.status(t, c.ID) != StatusStopped || len(f.power.calls) != 0 {
		t.Errorf("start: %v %s %v", err, f.status(t, c.ID), f.power.calls)
	}
	r, _ := f.mk(t, 1, StatusRunning, NodeRunning)
	if err := DeleteCluster(f.ctx, f.env, admin1, DeleteClusterRequest{ID: r.ID}); !errors.Is(err, ErrHostUnreachable) || f.status(t, r.ID) != StatusRunning {
		t.Errorf("delete: %v %s", err, f.status(t, r.ID))
	}
}

func TestStartFailureFirstNodeKeepsStatusLaterNodeGivesFailed(t *testing.T) {
	f := newFx(t)
	c, _ := f.mk(t, 1, StatusStopped, NodeStopped, NodeStopped)
	f.power.failVMID = 101
	if _, err := StartCluster(f.ctx, f.env, admin1, StartClusterRequest{ID: c.ID}); !errors.Is(err, ErrContainerAction) || f.status(t, c.ID) != StatusStopped {
		t.Fatalf("eerste node: %v %s", err, f.status(t, c.ID))
	}
	f.power.failVMID = 102
	if _, err := StartCluster(f.ctx, f.env, admin1, StartClusterRequest{ID: c.ID}); !errors.Is(err, ErrContainerAction) || f.status(t, c.ID) != StatusFailed {
		t.Fatalf("tweede node: %v %s", err, f.status(t, c.ID))
	}
	if got := f.nodeStatuses(t, c.ID); got[0] != NodeRunning || got[1] != NodeStopped {
		t.Errorf("nodestatussen %v", got)
	}
}

func TestOtherTenantOrUnknownClusterIsNotFound(t *testing.T) {
	f := newFx(t)
	c, nodes := f.mk(t, 2, StatusStopped, NodeStopped)
	if _, err := StartCluster(f.ctx, f.env, admin1, StartClusterRequest{ID: c.ID}); !errors.Is(err, ErrNotFound) {
		t.Errorf("start: %v", err)
	}
	if err := DeleteCluster(f.ctx, f.env, admin1, DeleteClusterRequest{ID: 999}); !errors.Is(err, ErrNotFound) {
		t.Errorf("delete: %v", err)
	}
	if _, err := StartNode(f.ctx, f.env, admin1, StartNodeRequest{ID: c.ID, Node: nodes[0].ID}); !errors.Is(err, ErrNotFound) {
		t.Errorf("node: %v", err)
	}
	if _, err := CreateClusterDatabase(f.ctx, f.env, admin1, CreateClusterDatabaseRequest{ID: c.ID, Body: CreateDatabaseInput{Database: "crm", User: "crm_app"}}); !errors.Is(err, ErrNotFound) {
		t.Errorf("db: %v", err)
	}
	if len(f.power.calls) != 0 || len(f.sql.execs) != 0 {
		t.Error("er mag niets uitgevoerd zijn")
	}
}

func TestNodeStopAndStartDeriveClusterStatus(t *testing.T) {
	f := newFx(t)
	c, nodes := f.mk(t, 1, StatusRunning, NodeRunning, NodeRunning)
	r, err := StopNode(f.ctx, f.env, admin1, StopNodeRequest{ID: c.ID, Node: nodes[0].ID})
	if err != nil || r.NodeStatus != NodeStopped || r.ClusterStatus != StatusDegraded || f.status(t, c.ID) != StatusDegraded {
		t.Fatalf("%+v %v", r, err)
	}
	r, err = StopNode(f.ctx, f.env, admin1, StopNodeRequest{ID: c.ID, Node: nodes[1].ID})
	if err != nil || r.ClusterStatus != StatusStopped {
		t.Fatalf("%+v %v", r, err)
	}
	r, err = StartNode(f.ctx, f.env, admin1, StartNodeRequest{ID: c.ID, Node: nodes[0].ID})
	if err != nil || r.NodeStatus != NodeRunning || r.ClusterStatus != StatusDegraded {
		t.Fatalf("%+v %v", r, err)
	}
	r, err = StartNode(f.ctx, f.env, admin1, StartNodeRequest{ID: c.ID, Node: nodes[1].ID})
	if err != nil || r.ClusterStatus != StatusRunning {
		t.Fatalf("%+v %v", r, err)
	}
	if strings.Join(f.power.calls, ",") != "stop:101,stop:102,start:101,start:102" {
		t.Errorf("calls %v", f.power.calls)
	}
}

func TestNodeActionRejectsWrongStateAndForeignNode(t *testing.T) {
	f := newFx(t)
	c, nodes := f.mk(t, 1, StatusDegraded, NodeStopped, NodeRunning)
	if _, err := StopNode(f.ctx, f.env, admin1, StopNodeRequest{ID: c.ID, Node: nodes[0].ID}); !errors.Is(err, ErrInvalidTransition) {
		t.Errorf("stop op gestopte node: %v", err)
	}
	if _, err := StartNode(f.ctx, f.env, admin1, StartNodeRequest{ID: c.ID, Node: nodes[1].ID}); !errors.Is(err, ErrInvalidTransition) {
		t.Errorf("start op draaiende node: %v", err)
	}
	other, onodes := f.mk(t, 1, StatusDegraded, NodeStopped)
	if _, err := StartNode(f.ctx, f.env, admin1, StartNodeRequest{ID: c.ID, Node: onodes[0].ID}); !errors.Is(err, ErrNotFound) {
		t.Errorf("node van ander cluster: %v", err)
	}
	_ = other
	if len(f.power.calls) != 0 {
		t.Errorf("calls %v", f.power.calls)
	}
}

func TestNodeStopFailureChangesNothing(t *testing.T) {
	f := newFx(t)
	c, nodes := f.mk(t, 1, StatusRunning, NodeRunning, NodeRunning)
	f.power.failVMID = 101
	if _, err := StopNode(f.ctx, f.env, admin1, StopNodeRequest{ID: c.ID, Node: nodes[0].ID}); !errors.Is(err, ErrContainerAction) {
		t.Fatal(err)
	}
	if f.status(t, c.ID) != StatusRunning || f.nodeStatuses(t, c.ID)[0] != NodeRunning {
		t.Error("status moet ongewijzigd blijven")
	}
}

func TestCreateClusterDatabaseReturnsCredentialsAndStoresNoPassword(t *testing.T) {
	f := newFx(t)
	c, _ := f.mk(t, 1, StatusRunning, NodeRunning)
	res, err := CreateClusterDatabase(f.ctx, f.env, admin1, CreateClusterDatabaseRequest{ID: c.ID, Body: CreateDatabaseInput{Database: "crm", User: "crm_app"}})
	if err != nil {
		t.Fatal(err)
	}
	if res.Database != "crm" || res.User != "crm_app" || res.Host != "10.0.0.1" || res.Port != YSQLPort || len(res.Password) != PasswordLen {
		t.Fatalf("%+v", res)
	}
	if len(f.sql.execs) != 2 || !strings.HasPrefix(f.sql.execs[0], `CREATE ROLE "crm_app"`) || !strings.HasPrefix(f.sql.execs[1], `CREATE DATABASE "crm" OWNER "crm_app"`) {
		t.Errorf("%q", f.sql.execs)
	}
	stored, _ := f.env.Store.GetCluster(f.ctx, c.ID)
	raw, _ := json.Marshal(stored)
	if strings.Contains(string(raw), res.Password) {
		t.Error("wachtwoord staat in de opslag")
	}
	view, _ := GetCluster(f.ctx, f.env, admin1, GetClusterRequest{ID: c.ID})
	raw, _ = json.Marshal(view)
	if strings.Contains(string(raw), res.Password) {
		t.Error("wachtwoord staat in het clusterantwoord")
	}
}

func TestCreateClusterDatabaseRejectsBadNamesBeforeAnySQL(t *testing.T) {
	f := newFx(t)
	c, _ := f.mk(t, 1, StatusRunning, NodeRunning)
	for _, in := range []CreateDatabaseInput{{"", "u1"}, {"crm", ""}, {"postgres", "u1"}, {"crm", "pg_x"}, {"Crm", "u1"}, {`a"b`, "u1"}} {
		_, err := CreateClusterDatabase(f.ctx, f.env, admin1, CreateClusterDatabaseRequest{ID: c.ID, Body: in})
		if !errors.Is(err, ErrBadIdentifier) {
			t.Errorf("%+v: %v", in, err)
		}
	}
	if len(f.sql.execs) != 0 {
		t.Errorf("er is iets aangemaakt: %q", f.sql.execs)
	}
}

func TestCreateClusterDatabaseConflictsAndNotRunning(t *testing.T) {
	f := newFx(t)
	c, _ := f.mk(t, 1, StatusRunning, NodeRunning)
	in := CreateDatabaseInput{Database: "crm", User: "crm_app"}
	f.sql.dbs["crm"] = true
	if _, err := CreateClusterDatabase(f.ctx, f.env, admin1, CreateClusterDatabaseRequest{ID: c.ID, Body: in}); !errors.Is(err, ErrAlreadyExists) {
		t.Errorf("database bestaat: %v", err)
	}
	delete(f.sql.dbs, "crm")
	f.sql.roles["crm_app"] = true
	if _, err := CreateClusterDatabase(f.ctx, f.env, admin1, CreateClusterDatabaseRequest{ID: c.ID, Body: in}); !errors.Is(err, ErrAlreadyExists) {
		t.Errorf("gebruiker bestaat: %v", err)
	}
	s, _ := f.mk(t, 1, StatusStopped, NodeStopped)
	if _, err := CreateClusterDatabase(f.ctx, f.env, admin1, CreateClusterDatabaseRequest{ID: s.ID, Body: in}); !errors.Is(err, ErrNotRunning) {
		t.Errorf("gestopt cluster: %v", err)
	}
	if len(f.sql.execs) != 0 {
		t.Errorf("niets aanmaken: %q", f.sql.execs)
	}
}

func TestCreateClusterDatabaseSQLFailureIsDatabaseAdminError(t *testing.T) {
	f := newFx(t)
	c, _ := f.mk(t, 1, StatusRunning, NodeRunning)
	f.sql.failExecFrom = 1
	_, err := CreateClusterDatabase(f.ctx, f.env, admin1, CreateClusterDatabaseRequest{ID: c.ID, Body: CreateDatabaseInput{Database: "crm", User: "crm_app"}})
	if !errors.Is(err, ErrDatabaseAdmin) {
		t.Fatal(err)
	}
}
