package dbclusters

import (
	"context"
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	"testing"
	"time"

	"fosyx-platform/platform"
)

var t0 = time.Date(2026, 12, 8, 10, 0, 0, 0, time.UTC)

func whoOf(tenant int64, role string) platform.Principal {
	return platform.Principal{ID: 1, Username: "u", Role: role, TenantID: tenant}
}

func seed(t *testing.T, env Env, tenant int64, name string) Cluster {
	t.Helper()
	c := Cluster{TenantID: tenant, Name: name, NameLower: NameKey(name), Version: "2025.1", NodeCount: 1, ReplicationFactor: 1,
		Status: StatusRunning, OwnerToken: "owner", Database: "db", DBUser: "usr", PasswordCipher: "CIPHER-SECRET", CreatedAt: t0, UpdatedAt: t0}
	if err := env.Store.CreateCluster(context.Background(), &c); err != nil {
		t.Fatal(err)
	}
	return c
}

func list(t *testing.T, env Env, who platform.Principal, limit int, after int64) ClusterPage {
	t.Helper()
	p, err := ListClusters(context.Background(), env, who, ListClustersRequest{Limit: limit, After: after})
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func TestListClustersOnlyOwnTenantAscendingByID(t *testing.T) {
	env := NewTestEnv(t0)
	a1 := seed(t, env, 1, "a1")
	seed(t, env, 2, "b1")
	a2 := seed(t, env, 1, "a2")
	seed(t, env, 2, "b2")
	for _, role := range []string{"admin", "user"} {
		p := list(t, env, whoOf(1, role), 0, 0)
		got := idsOf(p)
		if len(got) != 2 || got[0] != a1.ID || got[1] != a2.ID || p.Next != "" {
			t.Fatalf("%s: %v next %q", role, got, p.Next)
		}
	}
	if p := list(t, env, whoOf(2, "admin"), 0, 0); len(p.Items) != 2 || p.Items[0].Name != "b1" {
		t.Fatalf("tenant 2: %+v", p)
	}
}

func TestListClustersEmptyIsNotNull(t *testing.T) {
	env := NewTestEnv(t0)
	seed(t, env, 2, "other")
	p := list(t, env, whoOf(1, "admin"), 0, 0)
	raw, _ := json.Marshal(p)
	if p.Items == nil || string(raw) != `{"items":[],"next":""}` {
		t.Fatalf("%s", raw)
	}
}

func TestListClustersKeysetPaging(t *testing.T) {
	env := NewTestEnv(t0)
	var ids []int64
	for _, n := range []string{"c1", "c2", "c3", "c4", "c5"} {
		ids = append(ids, seed(t, env, 1, n).ID)
	}
	who := whoOf(1, "user")
	p := list(t, env, who, 2, 0)
	if len(p.Items) != 2 || p.Next != strconv.FormatInt(ids[1], 10) {
		t.Fatalf("page 1: %v %q", idsOf(p), p.Next)
	}
	p = list(t, env, who, 2, ids[1])
	if len(p.Items) != 2 || p.Items[0].ID != ids[2] || p.Next != strconv.FormatInt(ids[3], 10) {
		t.Fatalf("page 2: %v %q", idsOf(p), p.Next)
	}
	p = list(t, env, who, 2, ids[3])
	if len(p.Items) != 1 || p.Items[0].ID != ids[4] || p.Next != "" {
		t.Fatalf("page 3: %v %q", idsOf(p), p.Next)
	}
	if p = list(t, env, who, -1, 0); len(p.Items) != 5 {
		t.Fatalf("limit <= 0 means the default of 50: %d items", len(p.Items))
	}
	if p = list(t, env, who, 100000, 0); len(p.Items) != 5 || p.Next != "" {
		t.Fatalf("huge limit is capped: %d items", len(p.Items))
	}
}

func TestGetClusterWithNodesInOrderAndNoSecrets(t *testing.T) {
	env := NewTestEnv(t0)
	c := seed(t, env, 1, "Prod")
	ctx := context.Background()
	for seq, ip := range []string{"10.0.0.5", "10.0.0.6"} {
		n := Node{ClusterID: c.ID, Seq: seq + 1, ProxmoxNode: "pve", ContainerID: 101 + seq, IP: ip, VCPU: 2, MemoryMB: 4096, DiskGB: 20, Status: "RUNNING", CreatedAt: t0}
		if err := env.Store.CreateNode(ctx, &n); err != nil {
			t.Fatal(err)
		}
	}
	other := Node{ClusterID: c.ID + 100, Seq: 1, Status: "RUNNING", CreatedAt: t0}
	_ = env.Store.CreateNode(ctx, &other)
	d, err := GetCluster(ctx, env, whoOf(1, "user"), GetClusterRequest{ID: c.ID})
	if err != nil {
		t.Fatal(err)
	}
	if d.ID != c.ID || d.Name != "Prod" || d.Version != "2025.1" || d.Owner != "owner" || d.Database != "db" || d.User != "usr" ||
		d.CreatedAt != "2026-12-08T10:00:00Z" || len(d.Nodes) != 2 || d.Nodes[0].Seq != 1 || d.Nodes[1].IP != "10.0.0.6" ||
		d.Nodes[0].ProxmoxNode != "pve" || d.Nodes[0].ContainerID != 101 {
		t.Fatalf("%+v", d)
	}
	raw, _ := json.Marshal(d)
	if strings.Contains(string(raw), "CIPHER-SECRET") || strings.Contains(strings.ToLower(string(raw)), "password") {
		t.Fatalf("secret in %s", raw)
	}
}

func TestGetClusterWithoutNodesHasEmptyList(t *testing.T) {
	env := NewTestEnv(t0)
	c := seed(t, env, 1, "solo")
	d, err := GetCluster(context.Background(), env, whoOf(1, "admin"), GetClusterRequest{ID: c.ID})
	raw, _ := json.Marshal(d)
	if err != nil || d.Nodes == nil || !strings.Contains(string(raw), `"nodes":[]`) {
		t.Fatalf("%s %v", raw, err)
	}
}

func TestGetClusterOtherTenantOrMissingIsNotFound(t *testing.T) {
	env := NewTestEnv(t0)
	c := seed(t, env, 2, "theirs")
	for _, id := range []int64{c.ID, 9999} {
		_, err := GetCluster(context.Background(), env, whoOf(1, "admin"), GetClusterRequest{ID: id})
		if !errors.Is(err, ErrNotFound) {
			t.Errorf("id %d: %v", id, err)
		}
	}
}
