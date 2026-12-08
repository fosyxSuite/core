package sqlconsole

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"fosyx-platform/features/dbclusters"
)

func TestNormalizeLimitAndTimeout(t *testing.T) {
	for in, want := range map[int]int{-1: 1000, 0: 1000, 5: 5, 1000: 1000, 5000: 1000} {
		if got := NormalizeLimit(in); got != want {
			t.Errorf("limit %d: %d", in, got)
		}
	}
	for in, want := range map[int]time.Duration{-3: 30 * time.Second, 0: 30 * time.Second, 7: 7 * time.Second, 300: 300 * time.Second, 301: 300 * time.Second} {
		if got := NormalizeTimeout(in); got != want {
			t.Errorf("timeout %d: %v", in, got)
		}
	}
}

func TestParseIdleTTL(t *testing.T) {
	for in, want := range map[string]time.Duration{"": 15 * time.Minute, "x": 15 * time.Minute, "0": 15 * time.Minute, "-2": 15 * time.Minute,
		"5": 5 * time.Minute, "240": 240 * time.Minute, "999": 240 * time.Minute} {
		if got := ParseIdleTTL(in); got != want {
			t.Errorf("%q: %v", in, got)
		}
	}
}

func TestIsReadOnlySQL(t *testing.T) {
	yes := []string{"SELECT 1", " select 1;", "WITH a AS (SELECT 1) SELECT * FROM a", "-- c\nSHOW all", "/* x */ EXPLAIN SELECT 1", "VALUES (1)", "SELECT ';'"}
	no := []string{"", "  ", "INSERT INTO t VALUES (1)", "SELECT 1; DROP TABLE t", "-- SELECT\nDELETE FROM t", "CREATE TABLE t(a int)"}
	for _, q := range yes {
		if !IsReadOnlySQL(q) {
			t.Errorf("moet leesstatement zijn: %q", q)
		}
	}
	for _, q := range no {
		if IsReadOnlySQL(q) {
			t.Errorf("mag geen leesstatement zijn: %q", q)
		}
	}
}

func TestStripSQLCommentsKeepsStrings(t *testing.T) {
	if got := StripSQLComments("SELECT 'a--b' -- eind\n/* blok */ , 2"); got != "SELECT 'a--b'   ,  2" && !strings.Contains(got, "'a--b'") {
		t.Errorf("got %q", got)
	}
	if got := StripSQLComments("SELECT 1 -- x"); got != "SELECT 1" {
		t.Errorf("got %q", got)
	}
}

func TestValidateSQL(t *testing.T) {
	if !errors.Is(ValidateSQL("  \n"), ErrInvalidSQL) || !errors.Is(ValidateSQL(strings.Repeat("a", MaxSQLLen+1)), ErrInvalidSQL) {
		t.Error("leeg of te lang moet ErrInvalidSQL geven")
	}
	if ValidateSQL("SELECT 1") != nil || ValidateSQL(strings.Repeat("é", MaxSQLLen)) != nil {
		t.Error("geldige sql geweigerd")
	}
}

func TestCheckConsoleTarget(t *testing.T) {
	ok := [][2]string{{"app", "app"}, {"yugabyte", "yugabyte"}, {"_x1", "app"}}
	for _, c := range ok {
		if err := CheckConsoleTarget(c[0], c[1], "app"); err != nil {
			t.Errorf("%v: %v", c, err)
		}
	}
	bad := [][2]string{{"1db", "app"}, {"a-b", "app"}, {"app", "root"}, {"", "app"}, {"app", ""}, {strings.Repeat("a", 64), "app"}}
	for _, c := range bad {
		if !errors.Is(CheckConsoleTarget(c[0], c[1], "app"), ErrInvalidTarget) {
			t.Errorf("%v moet geweigerd worden", c)
		}
	}
}

func TestBuildDSNAndHostsOf(t *testing.T) {
	if got := BuildDSN([]string{"a:5433", "b:5433"}, "app", "p@ss/w", "db"); got != "postgres://app:p%40ss%2Fw@a:5433,b:5433/db?sslmode=disable&connect_timeout=5" {
		t.Errorf("dsn %q", got)
	}
	if got := BuildDSN([]string{"a:5433"}, "yugabyte", "", "yugabyte"); strings.Contains(got, "yugabyte:@") || !strings.HasPrefix(got, "postgres://yugabyte@a:5433/") {
		t.Errorf("dsn zonder wachtwoord %q", got)
	}
	nodes := []dbclusters.Node{{Seq: 2, IP: "10.0.0.2/24"}, {Seq: 1, IP: "10.0.0.1"}, {Seq: 3, IP: " "}}
	got := HostsOf(nodes)
	if len(got) != 2 || got[0] != "10.0.0.1:5433" || got[1] != "10.0.0.2:5433" || nodes[0].Seq != 2 {
		t.Errorf("hosts %v", got)
	}
	if h := HostsOf(nil); h == nil || len(h) != 0 {
		t.Errorf("nil-invoer %v", h)
	}
}

func TestRedactSecret(t *testing.T) {
	if got := RedactSecret("fout pw=a%40b of a@b of a%40b", "a@b"); strings.Contains(got, "a@b") || strings.Contains(got, "a%40b") {
		t.Errorf("got %q", got)
	}
	if RedactSecret("abc", "") != "abc" {
		t.Error("leeg geheim moet ongewijzigd blijven")
	}
}

func TestBuildResultTruncatesAndNeverNil(t *testing.T) {
	raw := RawResult{Columns: []string{"n"}, Rows: [][]any{{1}, {2}, {3}}}
	r := BuildResult(raw, 2, 1500*time.Millisecond)
	if r.Status != StatusOK || r.RowCount != 2 || !r.Truncated || r.Message != "Result truncated to 2 rows" || r.DurationMS != 1500 {
		t.Errorf("%+v", r)
	}
	w := BuildResult(RawResult{Affected: 4}, 10, 0)
	if w.Columns == nil || w.Rows == nil || w.Message != "4 rows affected" || w.Truncated {
		t.Errorf("%+v", w)
	}
}

func TestErrorResultTimeoutAndRedaction(t *testing.T) {
	r := ErrorResult(context.DeadlineExceeded, 30*time.Second, "pw", time.Second)
	if r.Status != StatusError || r.Error != "query cancelled: time limit of 30 seconds exceeded" || r.Rows == nil || r.DurationMS != 1000 {
		t.Errorf("%+v", r)
	}
	if r := ErrorResult(errors.New("ERROR: canceling statement due to user request"), 5*time.Second, "", 0); !strings.Contains(r.Error, "5 seconds") {
		t.Errorf("%+v", r)
	}
	if r := ErrorResult(errors.New("boom pw123"), time.Second, "pw123", 0); strings.Contains(r.Error, "pw123") || !strings.Contains(r.Error, "boom") {
		t.Errorf("%+v", r)
	}
}

func hist(ids ...int64) []ConsoleHistory {
	var out []ConsoleHistory
	for _, id := range ids {
		out = append(out, ConsoleHistory{ID: id, SQLText: "q", DBUser: "app"})
	}
	return out
}

func TestPageHistoryNewestFirstWithCursor(t *testing.T) {
	p := PageHistory(hist(1, 2, 3), 0, 2)
	if len(p.Items) != 2 || p.Items[0].ID != 3 || p.Items[1].ID != 2 || p.Next != "2" || p.Items[0].User != "app" {
		t.Fatalf("pagina 1 %+v", p)
	}
	p = PageHistory(hist(1, 2, 3), 2, 2)
	if len(p.Items) != 1 || p.Items[0].ID != 1 || p.Next != "" {
		t.Errorf("pagina 2 %+v", p)
	}
	if p := PageHistory(nil, 0, 0); p.Items == nil || len(p.Items) != 0 {
		t.Errorf("leeg %+v", p)
	}
	if p := PageHistory(hist(1, 2, 3), 0, 9999); len(p.Items) != 3 {
		t.Errorf("limiet %+v", p)
	}
}

func TestMaskSQLSecrets(t *testing.T) {
	for in, want := range map[string]string{
		"CREATE ROLE a PASSWORD 'x1'":             "CREATE ROLE a PASSWORD '***'",
		"alter role a encrypted password = 'p q'": "alter role a encrypted password = '***'",
		"SELECT 'geheim123'":                      "SELECT '***'",
		"SELECT 1":                                "SELECT 1",
	} {
		if got := MaskSQLSecrets(in, "geheim123"); got != want {
			t.Errorf("%q: %q", in, got)
		}
	}
}

func TestBuildAuditInputTruncatesAndHidesPassword(t *testing.T) {
	info := SessionInfo{ClusterID: 7, Database: "app", DBUser: "app", Secret: "pw-secret"}
	sql := "SELECT 'pw-secret' /*" + strings.Repeat("é", 2000) + "*/ PASSWORD 'abc'"
	in := BuildAuditInput(ActionQuery, info, sql, QueryResult{Status: StatusError, RowCount: 3, DurationMS: 12, Error: "pw-secret fout"})
	if in.Action != "sqlconsole.query" || in.Entity != "cluster" || in.EntityID != "7" {
		t.Fatalf("%+v", in)
	}
	var d map[string]any
	if err := json.Unmarshal([]byte(in.Detail), &d); err != nil {
		t.Fatal(err)
	}
	s, _ := d["sql"].(string)
	if utf8.RuneCountInString(s) != 1000 || strings.Contains(in.Detail, "pw-secret") || d["status"] != "ERROR" ||
		d["database"] != "app" || d["cluster_id"] != float64(7) || strings.Contains(in.Detail, "fout") {
		t.Errorf("detail %s", in.Detail)
	}
	open := BuildAuditInput(ActionOpen, info, "", QueryResult{Status: StatusOK})
	if strings.Contains(open.Detail, `"sql"`) || !strings.Contains(open.Detail, `"status":"OK"`) {
		t.Errorf("open %s", open.Detail)
	}
}

func TestNewHistoryEntryMasksAndTruncates(t *testing.T) {
	now := time.Date(2026, 12, 8, 9, 0, 0, 0, time.UTC)
	info := SessionInfo{TenantID: 1, UserID: 2, ClusterID: 3, Database: "app", DBUser: "app", Secret: "pw"}
	h := NewHistoryEntry(info, "SELECT 'pw' "+strings.Repeat("x", 20000), QueryResult{Status: StatusOK, RowCount: 4, DurationMS: 9}, now)
	if h.ID != 0 || h.TenantID != 1 || h.UserID != 2 || h.ClusterID != 3 || h.Rows != 4 || h.DurationMS != 9 || !h.CreatedAt.Equal(now) ||
		utf8.RuneCountInString(h.SQLText) != MaxHistorySQL || strings.Contains(h.SQLText, "'pw'") {
		t.Errorf("%+v", h)
	}
}
