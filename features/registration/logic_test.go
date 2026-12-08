package registration

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"fosyx-platform/features/events"
	"fosyx-platform/features/modules"
	"fosyx-platform/platform"
)

func TestNormalizeName(t *testing.T) {
	for in, want := range map[string]string{" FosyxDBM ": "fosyxdbm", "erp": "erp", "": ""} {
		if got := NormalizeName(in); got != want {
			t.Errorf("NormalizeName(%q)=%q, want %q", in, got, want)
		}
	}
}

func TestBuildModule(t *testing.T) {
	m, err := BuildModule(modules.CatalogEntry{Naam: "FosyxDBM"}, "http://fosyxdbm:8080/")
	if err != nil || m != (Module{Name: "fosyxdbm", Upstream: "http://fosyxdbm:8080", Version: "v1"}) {
		t.Fatalf("got %+v, %v", m, err)
	}
	for _, bad := range []struct{ naam, up string }{{"erp", ""}, {"erp", "ftp://x"}, {"", "http://x:1"}, {"my erp", "http://x:1"}} {
		if _, err := BuildModule(modules.CatalogEntry{Naam: bad.naam}, bad.up); !errors.Is(err, ErrInvalidModule) {
			t.Errorf("%+v: want ErrInvalidModule, got %v", bad, err)
		}
	}
}

func TestClientAndTargetFor(t *testing.T) {
	m := Module{Name: "erp", Upstream: "http://erp:8080", Version: "v1"}
	if got := ClientFor(m); got.ClientID != "erp" || !reflect.DeepEqual(got.Roles, []string{"admin", "user"}) {
		t.Errorf("ClientFor=%+v", got)
	}
	if got := TargetFor(m); got != (MonitorTarget{Name: "erp", URL: "http://erp:8080/metrics"}) {
		t.Errorf("TargetFor=%+v", got)
	}
}

func TestTopicsFor(t *testing.T) {
	got, err := TopicsFor("dbm", []string{"b", "a", "a"})
	want := []string{
		"fosyx.a.dbm.module.health", "fosyx.a.dbm.module.started", "fosyx.a.dbm.module.stopped",
		"fosyx.b.dbm.module.health", "fosyx.b.dbm.module.started", "fosyx.b.dbm.module.stopped",
	}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, %v", got, err)
	}
	def, _ := TopicsFor("dbm", nil)
	if len(def) != 3 || def[0] != "fosyx.default.dbm.module.health" {
		t.Errorf("default tenant: %v", def)
	}
	if _, err := TopicsFor("dbm", []string{"Bad Tenant"}); !errors.Is(err, events.ErrInvalid) {
		t.Errorf("want events.ErrInvalid, got %v", err)
	}
}

func TestRequireAdmin(t *testing.T) {
	cases := []struct {
		who  platform.Principal
		want error
	}{
		{platform.Principal{}, ErrUnauthorized},
		{platform.Principal{Username: "u", Role: "user"}, ErrForbidden},
		{platform.Principal{Username: "a", Role: "admin"}, nil},
	}
	for _, c := range cases {
		if err := RequireAdmin(c.who); !errors.Is(err, c.want) && err != c.want {
			t.Errorf("%+v: got %v, want %v", c.who, err, c.want)
		}
	}
}

func step(name string, log *[]string, fail error, withUndo bool) Step {
	return Step{Name: name, Do: func(context.Context) (func(context.Context) error, error) {
		*log = append(*log, "do:"+name)
		if fail != nil {
			return nil, fail
		}
		if !withUndo {
			return nil, nil
		}
		return func(context.Context) error { *log = append(*log, "undo:"+name); return nil }, nil
	}}
}

func TestRunStepsRollsBackInReverseAndNamesStep(t *testing.T) {
	var log []string
	boom := errors.New("boom")
	err := RunSteps(context.Background(), []Step{
		step("a", &log, nil, true), step("b", &log, nil, false), step("c", &log, nil, true), step("d", &log, boom, true),
	})
	var sf *StepFailure
	if !errors.As(err, &sf) || sf.Step != "d" || !errors.Is(err, boom) {
		t.Fatalf("err=%v", err)
	}
	want := []string{"do:a", "do:b", "do:c", "do:d", "undo:c", "undo:a"}
	if !reflect.DeepEqual(log, want) {
		t.Errorf("log=%v, want %v", log, want)
	}
}

func TestRunStepsSuccessKeepsEverything(t *testing.T) {
	var log []string
	if err := RunSteps(context.Background(), []Step{step("a", &log, nil, true), step("b", &log, nil, true)}); err != nil {
		t.Fatal(err)
	}
	if len(log) != 2 {
		t.Errorf("log=%v", log)
	}
}

func TestRunCleanupContinuesAndIgnoresNotFound(t *testing.T) {
	var ran []string
	mk := func(n string, err error) CleanupStep {
		return CleanupStep{Name: n, Do: func(context.Context) error { ran = append(ran, n); return err }}
	}
	if err := RunCleanup(context.Background(), []CleanupStep{mk("a", ErrNotFound), mk("b", nil)}); err != nil {
		t.Fatalf("not found must be ignored: %v", err)
	}
	boom := errors.New("boom")
	ran = nil
	err := RunCleanup(context.Background(), []CleanupStep{mk("a", boom), mk("b", ErrNotFound), mk("c", nil)})
	var sf *StepFailure
	if !errors.As(err, &sf) || sf.Step != "a" || len(ran) != 3 {
		t.Errorf("err=%v ran=%v", err, ran)
	}
}
