package logs

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	"fosyx-platform/platform"
)

var t0 = time.Date(2026, 12, 7, 12, 0, 0, 0, time.UTC)

func TestValidateEntry(t *testing.T) {
	cases := []struct {
		name   string
		in     LogInput
		fields []string
	}{
		{"geldig", LogInput{Time: "2026-12-07T10:00:00Z", Source: "app", Text: "hallo"}, nil},
		{"geldig met offset en fractie", LogInput{Time: "2026-12-07T12:00:00.5+02:00", Source: "app", Text: "x"}, nil},
		{"alles leeg", LogInput{}, []string{"time", "source", "text"}},
		{"tijd ontbreekt", LogInput{Source: "a", Text: "b"}, []string{"time"}},
		{"tijd ongeldig", LogInput{Time: "gisteren", Source: "a", Text: "b"}, []string{"time"}},
		{"tijd zonder zone", LogInput{Time: "2026-12-07T10:00:00", Source: "a", Text: "b"}, []string{"time"}},
		{"bron witruimte", LogInput{Time: "2026-12-07T10:00:00Z", Source: " \t", Text: "b"}, []string{"source"}},
		{"tekst witruimte", LogInput{Time: "2026-12-07T10:00:00Z", Source: "a", Text: "\n "}, []string{"text"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			e, f := ValidateEntry(c.in)
			got := make([]string, 0)
			for _, k := range []string{"time", "source", "text"} {
				if _, ok := f[k]; ok {
					got = append(got, k)
				}
			}
			if len(c.fields) == 0 && len(f) == 0 {
				if e.Source != c.in.Source || e.Text != c.in.Text || e.Time.IsZero() || e.Time.Location() != time.UTC {
					t.Fatalf("entry %+v", e)
				}
				return
			}
			if !reflect.DeepEqual(got, c.fields) || len(f) != len(c.fields) {
				t.Fatalf("velden %v, wil %v (%v)", got, c.fields, f)
			}
		})
	}
}

func TestValidateEntryKeepsTextUnchangedAndConvertsToUTC(t *testing.T) {
	e, f := ValidateEntry(LogInput{Time: "2026-12-07T12:00:00+02:00", Source: " web ", Text: "  Hoi  "})
	if len(f) != 0 || e.Source != " web " || e.Text != "  Hoi  " || !e.Time.Equal(time.Date(2026, 12, 7, 10, 0, 0, 0, time.UTC)) {
		t.Fatalf("%+v %v", e, f)
	}
}

func TestValidateSearch(t *testing.T) {
	q, f := ValidateSearch("", "", "", "")
	if len(f) != 0 || !q.From.IsZero() || !q.Until.IsZero() {
		t.Fatalf("%+v %v", q, f)
	}
	q, f = ValidateSearch("2026-12-01T00:00:00Z", "2026-12-02T00:00:00Z", "app", "Fout")
	if len(f) != 0 || q.Source != "app" || q.Text != "Fout" || !q.From.Before(q.Until) {
		t.Fatalf("%+v %v", q, f)
	}
	for _, c := range []struct{ from, until, key string }{
		{"onzin", "", "from"},
		{"", "2026-13-01T00:00:00Z", "until"},
		{"2026-12-02T00:00:00Z", "2026-12-02T00:00:00Z", "from"},
		{"2026-12-03T00:00:00Z", "2026-12-02T00:00:00Z", "from"},
	} {
		if _, f := ValidateSearch(c.from, c.until, "", ""); f[c.key] == "" {
			t.Errorf("%q..%q: %v", c.from, c.until, f)
		}
	}
	if _, f := ValidateSearch("2026-12-02T00:00:00Z", "", "", ""); len(f) != 0 {
		t.Errorf("alleen from moet kunnen: %v", f)
	}
}

func TestMatchEntry(t *testing.T) {
	e := LogEntry{Time: t0, Source: "App", Text: "Disk Full on /var"}
	cases := []struct {
		name string
		q    LogQuery
		want bool
	}{
		{"geen filter", LogQuery{}, true},
		{"from inclusief", LogQuery{From: t0}, true},
		{"from later", LogQuery{From: t0.Add(time.Second)}, false},
		{"until exclusief", LogQuery{Until: t0}, false},
		{"until later", LogQuery{Until: t0.Add(time.Second)}, true},
		{"bron exact", LogQuery{Source: "App"}, true},
		{"bron hoofdlettergevoelig", LogQuery{Source: "app"}, false},
		{"bron deel", LogQuery{Source: "Ap"}, false},
		{"tekst deel ongevoelig", LogQuery{Text: "DISK full"}, true},
		{"tekst ontbreekt", LogQuery{Text: "network"}, false},
		{"alles samen", LogQuery{From: t0, Until: t0.Add(time.Hour), Source: "App", Text: "var"}, true},
		{"een filter faalt", LogQuery{From: t0, Source: "App", Text: "nee"}, false},
	}
	for _, c := range cases {
		if got := MatchEntry(e, c.q); got != c.want {
			t.Errorf("%s: %v", c.name, got)
		}
	}
}

func TestSelectEntriesSortsAndIsNeverNil(t *testing.T) {
	in := []LogEntry{
		{Time: t0.Add(2 * time.Hour), Source: "a", Text: "c"},
		{Time: t0, Source: "a", Text: "a1"},
		{Time: t0, Source: "b", Text: "a2"},
		{Time: t0.Add(time.Hour), Source: "a", Text: "b"},
	}
	got := SelectEntries(in, LogQuery{Source: "a"})
	if len(got) != 3 || got[0].Text != "a1" || got[1].Text != "b" || got[2].Text != "c" {
		t.Fatalf("%+v", got)
	}
	if in[0].Text != "c" {
		t.Error("invoer gewijzigd")
	}
	none := SelectEntries(in, LogQuery{Text: "zzz"})
	if none == nil || len(none) != 0 {
		t.Fatalf("%#v", none)
	}
	if SelectEntries(nil, LogQuery{}) == nil {
		t.Error("nil invoer geeft nil")
	}
}

func TestExpired(t *testing.T) {
	day := 24 * time.Hour
	cases := []struct {
		name string
		age  time.Duration
		days int
		want bool
	}{
		{"precies 7 dagen bij 7", 7 * day, 7, true},
		{"net jonger", 7*day - time.Second, 7, false},
		{"ouder", 8 * day, 7, true},
		{"precies 7 dagen bij 30", 7 * day, 30, false},
		{"nul dagen = nooit", 400 * day, 0, false},
		{"toekomst", -day, 7, false},
	}
	for _, c := range cases {
		if got := Expired(t0.Add(-c.age), t0, c.days); got != c.want {
			t.Errorf("%s: %v", c.name, got)
		}
	}
}

func TestFilterDayFiles(t *testing.T) {
	names := []string{"2026-12-03.jsonl", "retention", "2026-12-01.jsonl", "2026-12-02.jsonl.tmp", "2026-13-40.jsonl", "2026-12-02.jsonl", "x.jsonl"}
	d := func(day int) time.Time { return time.Date(2026, 12, day, 0, 0, 0, 0, time.UTC) }
	cases := []struct {
		name        string
		from, until time.Time
		want        []string
	}{
		{"open", time.Time{}, time.Time{}, []string{"2026-12-01.jsonl", "2026-12-02.jsonl", "2026-12-03.jsonl"}},
		{"from midden dag 2", d(2).Add(5 * time.Hour), time.Time{}, []string{"2026-12-02.jsonl", "2026-12-03.jsonl"}},
		{"until exclusief begin dag 3", time.Time{}, d(3), []string{"2026-12-01.jsonl", "2026-12-02.jsonl"}},
		{"until net na begin dag 2", time.Time{}, d(2).Add(time.Nanosecond), []string{"2026-12-01.jsonl", "2026-12-02.jsonl"}},
		{"alleen dag 2", d(2), d(3), []string{"2026-12-02.jsonl"}},
		{"niets", d(10), time.Time{}, []string{}},
	}
	for _, c := range cases {
		got := FilterDayFiles(names, c.from, c.until)
		if got == nil || !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: %#v", c.name, got)
		}
	}
}

func TestParseRetentionDays(t *testing.T) {
	for raw, want := range map[string]int{"7": 7, " 30\n": 30, "": 12, "x": 12, "0": 12, "-3": 12, "1.5": 12, "365": 365} {
		if got := ParseRetentionDays(raw, 12); got != want {
			t.Errorf("%q: %d", raw, got)
		}
	}
}

func TestWithinLimit(t *testing.T) {
	cases := []struct {
		used, add, max int64
		want           bool
	}{
		{0, 10, 10, true}, {1, 10, 10, false}, {5, 5, 10, true}, {0, 1, 0, true}, {1 << 40, 1, -1, true}, {10, 0, 10, true},
	}
	for _, c := range cases {
		if got := WithinLimit(c.used, c.add, c.max); got != c.want {
			t.Errorf("%+v: %v", c, got)
		}
	}
}

func TestParseLinesSkipsTornAndInvalidLines(t *testing.T) {
	data := `{"time":"2026-12-07T10:00:00Z","source":"a","text":"een"}` + "\n\n" +
		"geen json\n" +
		`{"time":"2026-12-07T11:00:00+01:00","source":"b","text":"twee"}` + "\n" +
		`{"source":"a","text":"zonder tijd"}` + "\n" +
		`{"time":"2026-12-07T10:00:00Z","source":"","text":"zonder bron"}` + "\n" +
		`{"time":"2026-12-07T12:00:00Z","source":"c","te`
	got := ParseLines([]byte(data))
	if len(got) != 2 || got[0].Text != "een" || got[1].Text != "twee" || got[1].Time.Location() != time.UTC {
		t.Fatalf("%+v", got)
	}
	if ParseLines(nil) == nil {
		t.Error("nil teruggegeven")
	}
}

func TestSafeTenant(t *testing.T) {
	for s, want := range map[string]bool{
		"1": true, "default": true, "acme_corp-2": true, "": false, ".": false, "..": false,
		"../x": false, "a/b": false, "a b": false, "é": false, strings.Repeat("a", 64): true, strings.Repeat("a", 65): false,
	} {
		if got := SafeTenant(s); got != want {
			t.Errorf("%q: %v", s, got)
		}
	}
}

func TestConfigFromEnv(t *testing.T) {
	env := func(m map[string]string) func(string) string { return func(k string) string { return m[k] } }
	c := ConfigFromEnv(env(map[string]string{"DATA_DIR": "/srv/d"}))
	if c.Dir != "/srv/d/logs" || c.DefaultDays != 30 || c.MaxBytes != DefaultMaxBytes {
		t.Fatalf("%+v", c)
	}
	c = ConfigFromEnv(env(map[string]string{"LOG_DIR": "/l", "LOG_RETENTION_DAYS": "14", "LOG_MAX_BYTES": "5000"}))
	if c.Dir != "/l" || c.DefaultDays != 14 || c.MaxBytes != 5000 {
		t.Fatalf("%+v", c)
	}
	c = ConfigFromEnv(env(map[string]string{"LOG_RETENTION_DAYS": "x", "LOG_MAX_BYTES": "-1"}))
	if c.Dir != "data/logs" || c.DefaultDays != 30 || c.MaxBytes != DefaultMaxBytes {
		t.Fatalf("%+v", c)
	}
}

func TestTenantKeyAndCheckTenant(t *testing.T) {
	who := platform.Principal{Role: "admin", TenantID: 5}
	if k, err := TenantKey(context.Background(), who); err != nil || k != "5" {
		t.Fatalf("%q %v", k, err)
	}
	ctx := platform.WithTenant(context.Background(), platform.TenantContext{ID: 8})
	if k, _ := TenantKey(ctx, who); k != "8" {
		t.Fatalf("context gaat voor: %q", k)
	}
	if _, err := TenantKey(context.Background(), platform.Principal{}); !errors.Is(err, ErrForbidden) {
		t.Fatalf("%v", err)
	}
	if CheckTenant("", "8") != nil || CheckTenant(" 8 ", "8") != nil || !errors.Is(CheckTenant("9", "8"), ErrForbidden) {
		t.Error("CheckTenant")
	}
	if DayFileName(time.Date(2026, 12, 7, 23, 59, 0, 0, time.FixedZone("x", -5*3600))) != "2026-12-08.jsonl" {
		t.Error("DayFileName gebruikt UTC")
	}
}
