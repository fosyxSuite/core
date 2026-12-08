package logs

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"fosyx-platform/platform"
)

func useDisk(t *testing.T) (*DiskLog, string) {
	t.Helper()
	root := filepath.Join(t.TempDir(), "logs")
	d := NewDiskLog(DiskConfig{Dir: root, DefaultDays: 30, MaxBytes: 1 << 20})
	SetBackend(d)
	t.Cleanup(func() { SetBackend(nil) })
	return d, root
}

func adminIn(tenant int64) (context.Context, platform.Principal) {
	who := platform.Principal{ID: 7, Username: "boss", Role: "admin", TenantID: tenant}
	return platform.WithTenant(context.Background(), platform.TenantContext{ID: tenant}), who
}

func ingest(t *testing.T, tenant int64, tm, src, text string) {
	t.Helper()
	ctx, who := adminIn(tenant)
	_, err := CreateLog(ctx, NewTestEnv(t0), who, CreateLogRequest{Body: LogInput{Time: tm, Source: src, Text: text}})
	if err != nil {
		t.Fatal(err)
	}
}

func TestCreateLogStoresForContextTenantOnly(t *testing.T) {
	d, _ := useDisk(t)
	ctx, who := adminIn(3)
	e, err := CreateLog(ctx, NewTestEnv(t0), who, CreateLogRequest{Body: LogInput{Time: "2026-12-07T10:00:00Z", Source: "app", Text: "hoi"}})
	if err != nil || e.Source != "app" || e.Text != "hoi" || e.Time.IsZero() {
		t.Fatalf("%+v %v", e, err)
	}
	mine, _ := d.Search(context.Background(), "3", LogQuery{})
	other, _ := d.Search(context.Background(), "4", LogQuery{})
	if len(mine) != 1 || len(other) != 0 {
		t.Fatalf("%v %v", mine, other)
	}
}

func TestCreateLogInvalidIsValidationErrorAndStoresNothing(t *testing.T) {
	d, _ := useDisk(t)
	ctx, who := adminIn(3)
	for _, in := range []LogInput{
		{}, {Time: "x", Source: "a", Text: "b"}, {Time: "2026-12-07T10:00:00Z", Source: "  ", Text: "b"}, {Time: "2026-12-07T10:00:00Z", Source: "a", Text: " "},
	} {
		_, err := CreateLog(ctx, NewTestEnv(t0), who, CreateLogRequest{Body: in})
		var fe FieldError
		if !errors.Is(err, ErrValidation) || !errors.As(err, &fe) || len(fe.Fields) == 0 {
			t.Fatalf("%+v: %v", in, err)
		}
	}
	if got, _ := d.Search(context.Background(), "3", LogQuery{}); len(got) != 0 {
		t.Fatalf("opgeslagen: %v", got)
	}
}

func TestCreateLogForeignTenantIsForbiddenWithoutWriting(t *testing.T) {
	d, root := useDisk(t)
	ctx, who := adminIn(3)
	in := LogInput{TenantID: "9", Time: "2026-12-07T10:00:00Z", Source: "a", Text: "b"}
	if _, err := CreateLog(ctx, NewTestEnv(t0), who, CreateLogRequest{Body: in}); !errors.Is(err, ErrForbidden) {
		t.Fatalf("%v", err)
	}
	if _, err := os.Stat(root); !os.IsNotExist(err) {
		t.Fatalf("er is geschreven: %v", err)
	}
	in.TenantID = "3"
	if _, err := CreateLog(ctx, NewTestEnv(t0), who, CreateLogRequest{Body: in}); err != nil {
		t.Fatalf("eigen tenant expliciet: %v", err)
	}
	if got, _ := d.Search(context.Background(), "3", LogQuery{}); len(got) != 1 {
		t.Fatalf("%v", got)
	}
}

func TestSearchLogsFiltersAndEmptyIsNonNil(t *testing.T) {
	useDisk(t)
	ingest(t, 3, "2026-12-07T10:00:00Z", "app", "Disk full")
	ingest(t, 3, "2026-12-07T11:00:00Z", "web", "disk ok")
	ingest(t, 4, "2026-12-07T10:30:00Z", "app", "disk andere tenant")
	ctx, who := adminIn(3)
	env := NewTestEnv(t0)
	l, err := SearchLogs(ctx, env, who, SearchLogsRequest{Text: "DISK"})
	if err != nil || len(l.Items) != 2 || l.Items[0].Source != "app" {
		t.Fatalf("%+v %v", l, err)
	}
	l, _ = SearchLogs(ctx, env, who, SearchLogsRequest{From: "2026-12-07T10:00:00Z", Until: "2026-12-07T11:00:00Z", Source: "app"})
	if len(l.Items) != 1 || l.Items[0].Text != "Disk full" {
		t.Fatalf("%+v", l)
	}
	l, err = SearchLogs(ctx, env, who, SearchLogsRequest{Source: "nope"})
	if err != nil || l.Items == nil || len(l.Items) != 0 {
		t.Fatalf("%#v %v", l, err)
	}
}

func TestSearchLogsBadBoundsAndForeignTenant(t *testing.T) {
	useDisk(t)
	ctx, who := adminIn(3)
	env := NewTestEnv(t0)
	for _, r := range []SearchLogsRequest{
		{From: "x"}, {Until: "x"}, {From: "2026-12-07T10:00:00Z", Until: "2026-12-07T10:00:00Z"}, {From: "2026-12-08T10:00:00Z", Until: "2026-12-07T10:00:00Z"},
	} {
		if _, err := SearchLogs(ctx, env, who, r); !errors.Is(err, ErrValidation) {
			t.Errorf("%+v: %v", r, err)
		}
	}
	if _, err := SearchLogs(ctx, env, who, SearchLogsRequest{TenantID: "4"}); !errors.Is(err, ErrForbidden) {
		t.Errorf("%v", err)
	}
}

func TestActionsWithoutBackendOrStorageAreUnavailable(t *testing.T) {
	SetBackend(nil)
	ctx, who := adminIn(3)
	env := NewTestEnv(t0)
	in := LogInput{Time: "2026-12-07T10:00:00Z", Source: "a", Text: "b"}
	if _, err := CreateLog(ctx, env, who, CreateLogRequest{Body: in}); !errors.Is(err, ErrUnavailable) {
		t.Fatalf("%v", err)
	}
	if _, err := SearchLogs(ctx, env, who, SearchLogsRequest{}); !errors.Is(err, ErrUnavailable) {
		t.Fatalf("%v", err)
	}
	_, root := useDisk(t)
	if err := os.WriteFile(root, []byte("geen map"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := CreateLog(ctx, env, who, CreateLogRequest{Body: in}); !errors.Is(err, ErrUnavailable) {
		t.Fatalf("schrijven: %v", err)
	}
	if l, err := SearchLogs(ctx, env, who, SearchLogsRequest{}); !errors.Is(err, ErrUnavailable) || l.Items != nil {
		t.Fatalf("lezen: %+v %v", l, err)
	}
}
