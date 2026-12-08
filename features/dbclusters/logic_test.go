package dbclusters

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"
)

func TestValidateName(t *testing.T) {
	long63 := strings.Repeat("a", 63)
	cases := []struct {
		name string
		ok   bool
	}{
		{"a", true}, {"db1", true}, {"My-Cluster-2", true}, {"9", true}, {long63, true}, {"a-b-c", true},
		{"", false}, {strings.Repeat("a", 64), false}, {"-a", false}, {"a-", false}, {"-", false},
		{"a b", false}, {"a_b", false}, {"a.b", false}, {"é", false}, {"clüster", false}, {"a/b", false}, {"a\n", false},
	}
	for _, c := range cases {
		err := ValidateName(c.name)
		if c.ok && err != nil {
			t.Errorf("%q: %v", c.name, err)
		}
		if !c.ok && !errors.Is(err, ErrInvalidClusterName) {
			t.Errorf("%q: want ErrInvalidClusterName, got %v", c.name, err)
		}
	}
}

func TestNameTakenIgnoresCase(t *testing.T) {
	existing := []Cluster{{ID: 1, Name: "Prod", NameLower: "prod"}, {ID: 2, Name: "Test-DB", NameLower: "test-db"}}
	for name, want := range map[string]bool{"prod": true, "PROD": true, "Test-db": true, "staging": false, "pro": false, "": false} {
		if got := NameTaken(existing, name); got != want {
			t.Errorf("%q: got %v", name, got)
		}
	}
	if NameTaken(nil, "x") {
		t.Error("empty list")
	}
	if NameKey("AbC-1") != "abc-1" {
		t.Error("NameKey")
	}
}

func TestOnlyListedTransitionsAreAllowed(t *testing.T) {
	all := []string{StatusProvisioning, StatusRunning, StatusDegraded, StatusStopped, StatusFailed, StatusDeleting}
	allowed := map[string]bool{}
	for from, tos := range map[string][]string{
		"PROVISIONING": {"RUNNING", "FAILED", "DELETING"},
		"RUNNING":      {"DEGRADED", "STOPPED", "FAILED", "DELETING"},
		"DEGRADED":     {"RUNNING", "STOPPED", "FAILED", "DELETING"},
		"STOPPED":      {"RUNNING", "DEGRADED", "FAILED", "DELETING"},
		"FAILED":       {"PROVISIONING", "DELETING"},
		"DELETING":     {"FAILED"},
	} {
		for _, to := range tos {
			allowed[from+">"+to] = true
		}
	}
	for _, from := range all {
		for _, to := range all {
			want := allowed[from+">"+to]
			if got := CanTransition(from, to); got != want {
				t.Errorf("%s -> %s: got %v want %v", from, to, got, want)
			}
			err := CheckTransition(from, to)
			if want && err != nil || !want && !errors.Is(err, ErrInvalidTransition) {
				t.Errorf("%s -> %s: err %v", from, to, err)
			}
		}
	}
	if CanTransition("BOGUS", "RUNNING") || CanTransition("RUNNING", "BOGUS") || CanTransition("", "") {
		t.Error("unknown statuses are never allowed")
	}
}

func TestClampLimit(t *testing.T) {
	for in, want := range map[int]int{-5: 50, 0: 50, 1: 1, 50: 50, 200: 200, 201: 200, 100000: 200} {
		if got := ClampLimit(in); got != want {
			t.Errorf("%d: got %d want %d", in, got, want)
		}
	}
}

func TestToClusterViewMapsFieldsAndHidesSecrets(t *testing.T) {
	cest := time.FixedZone("CEST", 2*3600)
	c := Cluster{ID: 7, TenantID: 3, Name: "Prod", NameLower: "prod", Version: "2025.1", NodeCount: 3, ReplicationFactor: 3,
		Status: StatusRunning, OwnerToken: "tok-owner", Database: "appdb", DBUser: "appuser", PasswordCipher: "CIPHER-SECRET",
		CreatedAt: time.Date(2026, 12, 8, 12, 30, 0, 0, cest)}
	v := ToClusterView(c)
	if v.ID != 7 || v.Name != "Prod" || v.Version != "2025.1" || v.NodeCount != 3 || v.ReplicationFactor != 3 ||
		v.Status != "RUNNING" || v.Owner != "tok-owner" || v.Database != "appdb" || v.User != "appuser" {
		t.Fatalf("%+v", v)
	}
	if v.CreatedAt != "2026-12-08T10:30:00Z" {
		t.Fatalf("createdAt must be RFC3339 UTC: %s", v.CreatedAt)
	}
	raw, _ := json.Marshal(v)
	for _, bad := range []string{"CIPHER-SECRET", "assword", "cipher"} {
		if strings.Contains(string(raw), bad) {
			t.Fatalf("%q in %s", bad, raw)
		}
	}
	for _, key := range []string{`"nodeCount"`, `"replicationFactor"`, `"createdAt"`, `"owner"`, `"database"`, `"user"`} {
		if !strings.Contains(string(raw), key) {
			t.Errorf("missing %s in %s", key, raw)
		}
	}
}

func TestToNodeViewsKeepsOrderAndIsNeverNil(t *testing.T) {
	if got := ToNodeViews(nil); got == nil || len(got) != 0 {
		t.Fatalf("%#v", got)
	}
	got := ToNodeViews([]Node{
		{ID: 5, Seq: 1, ProxmoxNode: "pve", ContainerID: 101, IP: "10.0.0.5", VCPU: 2, MemoryMB: 4096, DiskGB: 20, Status: "RUNNING"},
		{ID: 6, Seq: 2, ProxmoxNode: "pve", ContainerID: 102, IP: "10.0.0.6", VCPU: 2, MemoryMB: 4096, DiskGB: 20, Status: "STOPPED"},
	})
	if len(got) != 2 || got[0].ID != 5 || got[1].Seq != 2 || got[0].ProxmoxNode != "pve" || got[0].ContainerID != 101 ||
		got[0].IP != "10.0.0.5" || got[0].MemoryMB != 4096 || got[1].Status != "STOPPED" {
		t.Fatalf("%+v", got)
	}
}

func clusters(ids ...int64) []Cluster {
	out := make([]Cluster, 0, len(ids))
	for _, id := range ids {
		out = append(out, Cluster{ID: id, Name: "c", CreatedAt: time.Unix(0, 0)})
	}
	return out
}

func idsOf(p ClusterPage) []int64 {
	out := []int64{}
	for _, it := range p.Items {
		out = append(out, it.ID)
	}
	return out
}

func TestPageOfKeyset(t *testing.T) {
	list := clusters(1, 2, 3, 4, 5)
	cases := []struct {
		name  string
		after int64
		limit int
		ids   []int64
		next  string
	}{
		{"first page", 0, 2, []int64{1, 2}, "2"},
		{"second page", 2, 2, []int64{3, 4}, "4"},
		{"last page", 4, 2, []int64{5}, ""},
		{"exact end has no next", 3, 2, []int64{4, 5}, ""},
		{"all fit", 0, 50, []int64{1, 2, 3, 4, 5}, ""},
		{"after between ids", 2, 10, []int64{3, 4, 5}, ""},
		{"after the end", 9, 10, []int64{}, ""},
		{"limit zero", 0, 0, []int64{}, ""},
		{"negative limit", 0, -3, []int64{}, ""},
	}
	for _, c := range cases {
		p := PageOf(list, c.after, c.limit)
		if p.Items == nil {
			t.Errorf("%s: items nil", c.name)
		}
		if got := idsOf(p); len(got) != len(c.ids) || (len(got) > 0 && !equal(got, c.ids)) || p.Next != c.next {
			t.Errorf("%s: ids %v next %q", c.name, got, p.Next)
		}
	}
	if p := PageOf(nil, 0, 5); p.Items == nil || len(p.Items) != 0 || p.Next != "" {
		t.Errorf("empty list: %+v", p)
	}
}

func equal(a, b []int64) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func TestSchemaStatementsAreIdempotentAndCaseInsensitive(t *testing.T) {
	joined := strings.Join(schemaStatements, "\n")
	if !strings.Contains(joined, `lower("name")`) || !strings.Contains(joined, `"tenant_id"`) || !strings.Contains(joined, "UNIQUE INDEX") {
		t.Fatalf("name index missing: %s", joined)
	}
	for _, s := range schemaStatements {
		if !strings.Contains(s, "IF NOT EXISTS") || strings.Contains(s, "`") {
			t.Errorf("not idempotent PostgreSQL: %s", s)
		}
	}
}
