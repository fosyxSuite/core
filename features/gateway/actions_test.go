package gateway

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"fosyx-platform/platform"
)

var t0 = time.Date(2026, 12, 7, 10, 0, 0, 0, time.UTC)

var adminP = platform.Principal{ID: 1, Username: "root", Role: "admin"}

func gwEnv() (Env, *platform.MemoryKV) {
	kv := platform.NewMemoryKV(func() time.Time { return t0 })
	env := NewTestEnv(t0)
	env.Deps.KV = kv
	return env, kv
}

func TestCreateAppStoresJSONUnderOneKey(t *testing.T) {
	env, kv := gwEnv()
	got, err := CreateApp(context.Background(), env, adminP, CreateAppRequest{Body: AppInput{"id", "http://id:8080", "v1"}})
	if err != nil || got != idApp {
		t.Fatalf("%+v %v", got, err)
	}
	raw, err := kv.Get(context.Background(), "gateway:apps")
	if err != nil || !strings.Contains(raw, `"name":"id"`) || !strings.Contains(raw, `"upstream":"http://id:8080"`) {
		t.Fatalf("%q %v", raw, err)
	}
}

func TestCreateAppDefaultsVersion(t *testing.T) {
	env, _ := gwEnv()
	got, err := CreateApp(context.Background(), env, adminP, CreateAppRequest{Body: AppInput{Name: "crm", Upstream: "http://crm:1/"}})
	if err != nil || got.Version != "v1" || got.Upstream != "http://crm:1" {
		t.Fatalf("%+v %v", got, err)
	}
}

func TestCreateAppInvalidNameExplainsName(t *testing.T) {
	env, kv := gwEnv()
	_, err := CreateApp(context.Background(), env, adminP, CreateAppRequest{Body: AppInput{"ID met spatie", "http://id:8080", "v1"}})
	if !errors.Is(err, ErrValidation) || !strings.Contains(err.Error(), "name:") {
		t.Fatalf("%v", err)
	}
	if _, err := kv.Get(context.Background(), "gateway:apps"); !errors.Is(err, platform.ErrKeyNotFound) {
		t.Fatal("bij een fout mag niets bewaard zijn")
	}
}

func TestCreateAppDuplicateIsConflict(t *testing.T) {
	env, _ := gwEnv()
	req := CreateAppRequest{Body: AppInput{"id", "http://id:8080", "v1"}}
	if _, err := CreateApp(context.Background(), env, adminP, req); err != nil {
		t.Fatal(err)
	}
	if _, err := CreateApp(context.Background(), env, adminP, req); !errors.Is(err, ErrConflict) {
		t.Fatalf("%v", err)
	}
}

func TestListAppsEmptyIsNonNilAndSorted(t *testing.T) {
	env, _ := gwEnv()
	got, err := ListApps(context.Background(), env, adminP, ListAppsRequest{})
	if err != nil || got == nil || len(got) != 0 {
		t.Fatalf("%#v %v", got, err)
	}
	for _, n := range []string{"zeta", "alfa"} {
		if _, err := CreateApp(context.Background(), env, adminP, CreateAppRequest{Body: AppInput{n, "http://" + n, ""}}); err != nil {
			t.Fatal(err)
		}
	}
	got, _ = ListApps(context.Background(), env, adminP, ListAppsRequest{})
	if len(got) != 2 || got[0].Name != "alfa" {
		t.Fatalf("%+v", got)
	}
}

func TestDeleteApp(t *testing.T) {
	env, _ := gwEnv()
	_, _ = CreateApp(context.Background(), env, adminP, CreateAppRequest{Body: AppInput{"id", "http://id:8080", ""}})
	if err := DeleteApp(context.Background(), env, adminP, DeleteAppRequest{Name: "id"}); err != nil {
		t.Fatal(err)
	}
	if got, _ := ListApps(context.Background(), env, adminP, ListAppsRequest{}); len(got) != 0 {
		t.Fatalf("%+v", got)
	}
	if err := DeleteApp(context.Background(), env, adminP, DeleteAppRequest{Name: "id"}); !errors.Is(err, ErrNotFound) {
		t.Fatalf("%v", err)
	}
}

func TestActionsWithoutKVFailClearly(t *testing.T) {
	env := NewTestEnv(t0) // geen KV
	if _, err := ListApps(context.Background(), env, adminP, ListAppsRequest{}); err == nil {
		t.Fatal("verwacht fout zonder Redis")
	}
}
