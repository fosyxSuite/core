package audit

import (
	"reflect"
	"strings"
	"testing"
	"time"
)

var t0 = time.Date(2026, 12, 7, 10, 0, 0, 0, time.UTC)

func TestNormalizeLimit(t *testing.T) {
	for _, c := range []struct{ in, want int }{{0, 50}, {-3, 50}, {1, 1}, {50, 50}, {200, 200}, {201, 200}, {9999, 200}} {
		if got := NormalizeLimit(c.in); got != c.want {
			t.Errorf("NormalizeLimit(%d) = %d, wil %d", c.in, got, c.want)
		}
	}
}

func TestIsUUID(t *testing.T) {
	for s, want := range map[string]bool{
		"0192f5a0-7b1c-7abc-8def-0123456789ab": true,
		"0192F5A0-7B1C-7ABC-8DEF-0123456789AB": true,
		"":                                     false, "42": false,
		"0192f5a0-7b1c-7abc-8def-0123456789a":  false,
		"0192f5a07b1c-7abc-8def-0123456789abx": false,
		"0192f5a0-7b1c-7abc-8def-0123456789zz": false,
	} {
		if got := IsUUID(s); got != want {
			t.Errorf("IsUUID(%q) = %v", s, got)
		}
	}
}

func TestParseTime(t *testing.T) {
	got, err := ParseTime("2026-12-07T12:00:00+02:00")
	if err != nil || !got.Equal(t0) || got.Location() != time.UTC {
		t.Fatalf("got %v, %v", got, err)
	}
	for _, bad := range []string{"onzin", "2026-12-07", ""} {
		if _, err := ParseTime(bad); err == nil {
			t.Errorf("%q moet falen", bad)
		}
	}
}

func TestBuildEventQueryExactWithAllFilters(t *testing.T) {
	from, to := t0, t0.Add(time.Hour)
	q := EventQuery{Limit: 10, After: "A", Actor: "7", Action: "x", Entity: "document", EntityID: "42", From: from, To: to}
	sql, args := BuildEventQuery("1", q)
	want := "SELECT id, tenant_id, actor, action, entity, entity_id, occurred_at, request_id, ip FROM audit_events WHERE " +
		"tenant_id = ? AND id < ? AND actor = ? AND action = ? AND entity = ? AND entity_id = ? AND occurred_at >= ? AND occurred_at <= ? " +
		"ORDER BY id DESC LIMIT ?"
	if sql != want {
		t.Fatalf("sql:\n%s\nwil:\n%s", sql, want)
	}
	wantArgs := []any{"1", "A", "7", "x", "document", "42", from, to, 10}
	if !reflect.DeepEqual(args, wantArgs) {
		t.Fatalf("args %v, wil %v", args, wantArgs)
	}
}

func TestBuildEventQueryEmptyHasOnlyTenantAndDefaultLimit(t *testing.T) {
	sql, args := BuildEventQuery("t", EventQuery{})
	if !strings.Contains(sql, "WHERE tenant_id = ? ORDER BY id DESC LIMIT ?") || !reflect.DeepEqual(args, []any{"t", 50}) {
		t.Fatalf("%s %v", sql, args)
	}
	_, args = BuildEventQuery("t", EventQuery{Limit: 5000})
	if args[len(args)-1] != 200 {
		t.Fatalf("limiet niet begrensd: %v", args)
	}
}

func TestBuildEventQueryEveryFilterCombination(t *testing.T) {
	for mask := 0; mask < 128; mask++ {
		q := EventQuery{Limit: mask}
		n := 2 // tenant + limit
		set := []func(){
			func() { q.After = "a" }, func() { q.Actor = "b" }, func() { q.Action = "c" }, func() { q.Entity = "d" },
			func() { q.EntityID = "e" }, func() { q.From = t0 }, func() { q.To = t0 },
		}
		for i, f := range set {
			if mask&(1<<i) != 0 {
				f()
				n++
			}
		}
		sql, args := BuildEventQuery("tenant", q)
		if c := strings.Count(sql, "?"); c != len(args) || c != n {
			t.Fatalf("mask %d: %d placeholders, %d args, verwacht %d", mask, c, len(args), n)
		}
		if !strings.Contains(sql, "WHERE tenant_id = ?") || !strings.HasSuffix(sql, "LIMIT ?") || args[0] != "tenant" {
			t.Fatalf("mask %d: %s", mask, sql)
		}
	}
}

func TestValidateEventInput(t *testing.T) {
	long := strings.Repeat("x", 101)
	cases := []struct {
		name   string
		in     AuditEventInput
		fields []string
	}{
		{"ok", AuditEventInput{Action: "document.read", Entity: "document", EntityID: "42"}, nil},
		{"alleen action", AuditEventInput{Action: "login"}, nil},
		{"geen action", AuditEventInput{Entity: "document"}, []string{"action"}},
		{"spaties", AuditEventInput{Action: "   "}, []string{"action"}},
		{"te lang", AuditEventInput{Action: long, Entity: long, EntityID: strings.Repeat("y", 201)}, []string{"action", "entity", "entity_id"}},
	}
	for _, c := range cases {
		got := ValidateEventInput(c.in)
		if len(got) != len(c.fields) {
			t.Errorf("%s: %v", c.name, got)
		}
		for _, f := range c.fields {
			if got[f] == "" {
				t.Errorf("%s: uitleg bij %s ontbreekt: %v", c.name, f, got)
			}
		}
	}
}

func TestValidateEventQuery(t *testing.T) {
	good := "0192f5a0-7b1c-7abc-8def-0123456789ab"
	q, f := ValidateEventQuery(10, good, " 7 ", "a", "document", "42", "2026-12-07T10:00:00Z", "2026-12-08T10:00:00Z")
	if len(f) != 0 || q.Limit != 10 || q.After != good || q.Actor != "7" || q.Entity != "document" ||
		!q.From.Equal(t0) || !q.To.Equal(t0.Add(24*time.Hour)) {
		t.Fatalf("%+v %v", q, f)
	}
	if q, f = ValidateEventQuery(0, "", "", "", "", "", "", ""); len(f) != 0 || q.Limit != 50 || !q.From.IsZero() {
		t.Fatalf("leeg: %+v %v", q, f)
	}
	if q, _ = ValidateEventQuery(999, "", "", "", "", "", "", ""); q.Limit != 200 {
		t.Fatalf("limiet %d", q.Limit)
	}
	for name, args := range map[string][]any{
		"limit": {-1, "", "", "", "", "", "", ""},
		"after": {0, "42", "", "", "", "", "", ""},
		"from":  {0, "", "", "", "", "", "onzin", ""},
		"tot":   {0, "", "", "", "", "", "", "2026-13-45"},
	} {
		_, f := ValidateEventQuery(args[0].(int), args[1].(string), args[2].(string), args[3].(string), args[4].(string),
			args[5].(string), args[6].(string), args[7].(string))
		if f[name] == "" {
			t.Errorf("uitleg bij %s ontbreekt: %v", name, f)
		}
	}
	_, f = ValidateEventQuery(0, "", "", "", "", "", "2026-12-08T00:00:00Z", "2026-12-07T00:00:00Z")
	if f["tot"] == "" {
		t.Errorf("tot voor from: %v", f)
	}
	_, f = ValidateEventQuery(0, "", strings.Repeat("a", 201), "", "", "", "", "")
	if f["actor"] == "" {
		t.Errorf("te lange actor: %v", f)
	}
}

func evs() []AuditEvent {
	return []AuditEvent{
		{ID: "b", Actor: "1", Action: "read", Entity: "document", EntityID: "1", OccurredAt: t0.Add(time.Hour)},
		{ID: "a", Actor: "2", Action: "read", Entity: "user", EntityID: "9", OccurredAt: t0},
		{ID: "c", Actor: "1", Action: "write", Entity: "document", EntityID: "2", OccurredAt: t0.Add(2 * time.Hour)},
	}
}

func ids(es []AuditEvent) string {
	s := ""
	for _, e := range es {
		s += e.ID
	}
	return s
}

func TestFilterEvents(t *testing.T) {
	in := evs()
	cases := []struct {
		name string
		q    EventQuery
		want string
	}{
		{"alles, id aflopend", EventQuery{}, "cba"},
		{"entity", EventQuery{Entity: "document"}, "cb"},
		{"actor+action", EventQuery{Actor: "1", Action: "read"}, "b"},
		{"entity_id", EventQuery{EntityID: "9"}, "a"},
		{"cursor", EventQuery{After: "c"}, "ba"},
		{"from", EventQuery{From: t0.Add(time.Hour)}, "cb"},
		{"tot", EventQuery{To: t0.Add(time.Hour)}, "ba"},
		{"niets", EventQuery{Actor: "99"}, ""},
	}
	for _, c := range cases {
		got := FilterEvents(in, c.q)
		if got == nil || ids(got) != c.want {
			t.Errorf("%s: %q (nil=%v), wil %q", c.name, ids(got), got == nil, c.want)
		}
	}
	if ids(in) != "bac" {
		t.Errorf("invoer gewijzigd: %s", ids(in))
	}
}

func TestPageEvents(t *testing.T) {
	desc := []AuditEvent{{ID: "d"}, {ID: "c"}, {ID: "b"}}
	p := PageEvents(desc, 2)
	if ids(p.Items) != "dc" || p.Next != "c" {
		t.Fatalf("%+v", p)
	}
	p = PageEvents(desc, 3)
	if ids(p.Items) != "dcb" || p.Next != "" {
		t.Fatalf("%+v", p)
	}
	p = PageEvents(nil, 5)
	if p.Items == nil || len(p.Items) != 0 || p.Next != "" {
		t.Fatalf("%+v", p)
	}
}
