package dbclusters

import (
	"errors"
	"strings"
	"testing"
)

func TestCheckLifecycleRules(t *testing.T) {
	cases := []struct {
		status, op string
		ok         bool
	}{
		{StatusStopped, OpStart, true}, {StatusRunning, OpStart, false}, {StatusDegraded, OpStart, false},
		{StatusRunning, OpStop, true}, {StatusDegraded, OpStop, true}, {StatusStopped, OpStop, false},
		{StatusFailed, OpStop, false}, {StatusFailed, OpDelete, true}, {StatusRunning, OpDelete, true},
		{StatusStopped, OpDelete, true}, {StatusDegraded, OpDelete, true},
		{StatusProvisioning, OpDelete, false}, {StatusDeleting, OpDelete, false}, {StatusRunning, "foo", false},
	}
	for _, c := range cases {
		err := CheckLifecycle(c.status, c.op)
		if c.ok && err != nil || !c.ok && !errors.Is(err, ErrInvalidTransition) {
			t.Errorf("%s %s: %v", c.status, c.op, err)
		}
	}
}

func TestCheckNodeActionRules(t *testing.T) {
	cases := []struct {
		cluster, node, op string
		ok                bool
	}{
		{StatusDegraded, NodeStopped, OpStart, true}, {StatusStopped, NodeStopped, OpStart, true},
		{StatusRunning, NodeStopped, OpStart, false}, {StatusDegraded, NodeRunning, OpStart, false},
		{StatusRunning, NodeRunning, OpStop, true}, {StatusDegraded, "PENDING", OpStop, true},
		{StatusStopped, NodeRunning, OpStop, false}, {StatusRunning, NodeStopped, OpStop, false},
		{StatusRunning, NodeRunning, OpDelete, false},
	}
	for _, c := range cases {
		err := CheckNodeAction(c.cluster, c.node, c.op)
		if c.ok && err != nil || !c.ok && !errors.Is(err, ErrInvalidTransition) {
			t.Errorf("%+v: %v", c, err)
		}
	}
}

func TestClusterStatusFromNodes(t *testing.T) {
	n := func(s ...string) []Node {
		var out []Node
		for _, x := range s {
			out = append(out, Node{Status: x})
		}
		return out
	}
	cases := []struct {
		nodes []Node
		want  string
	}{
		{nil, ""}, {n(NodeStopped, NodeStopped), StatusStopped}, {n(NodeRunning, NodeRunning), StatusRunning},
		{n(NodeRunning, NodeStopped), StatusDegraded}, {n("PENDING", NodeRunning), StatusRunning},
		{n(NodeStopped), StatusStopped},
	}
	for i, c := range cases {
		if got := ClusterStatusFromNodes(c.nodes); got != c.want {
			t.Errorf("case %d: %q, wil %q", i, got, c.want)
		}
	}
}

func TestValidateIdent(t *testing.T) {
	good := []string{"crm", "crm_app", "a", "a1_b2", strings.Repeat("a", 63)}
	bad := []string{"", "1abc", "_abc", "Crm", "crm-app", "crm app", "crm;drop", `a"b`, "postgres", "yugabyte",
		"template0", "template1", "public", "pg_admin", "yb_user", "é", strings.Repeat("a", 64)}
	for _, s := range good {
		if err := ValidateIdent("database", s); err != nil {
			t.Errorf("%q moet geldig zijn: %v", s, err)
		}
	}
	for _, s := range bad {
		if err := ValidateIdent("user", s); !errors.Is(err, ErrBadIdentifier) {
			t.Errorf("%q moet ongeldig zijn: %v", s, err)
		}
	}
}

func TestQuoteIdentOnlyForValidNames(t *testing.T) {
	if q, err := QuoteIdent("crm"); err != nil || q != `"crm"` {
		t.Errorf("%q %v", q, err)
	}
	if q, err := QuoteIdent(`x"; DROP`); err == nil || q != "" {
		t.Errorf("onveilige naam geaccepteerd: %q", q)
	}
}

func TestGenerateDBPassword(t *testing.T) {
	rnd := make([]byte, PasswordLen)
	for i := range rnd {
		rnd[i] = byte(i * 7)
	}
	p := GenerateDBPassword(rnd)
	if len(p) != PasswordLen {
		t.Fatalf("lengte %d", len(p))
	}
	for i := 0; i < len(p); i++ {
		if p[i] != PasswordAlphabet[int(rnd[i])%len(PasswordAlphabet)] {
			t.Fatalf("teken %d", i)
		}
	}
	if GenerateDBPassword(rnd[:PasswordLen-1]) != "" {
		t.Error("te weinig bytes moet leeg geven")
	}
}

func TestDBStatements(t *testing.T) {
	st, err := DBStatements("crm", "crm_app", "Abc234")
	if err != nil || len(st) != 2 {
		t.Fatalf("%v %v", st, err)
	}
	if st[0] != `CREATE ROLE "crm_app" LOGIN PASSWORD 'Abc234'` || st[1] != `CREATE DATABASE "crm" OWNER "crm_app"` {
		t.Errorf("%q", st)
	}
	for _, c := range [][3]string{{"postgres", "u", "Abc234"}, {"db", "pg_x", "Abc234"}, {"db", "u", ""}, {"db", "u", "a'b"}} {
		if st, err := DBStatements(c[0], c[1], c[2]); err == nil || st != nil {
			t.Errorf("%v moet falen", c)
		}
	}
}
