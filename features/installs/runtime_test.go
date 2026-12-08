package installs

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"fosyx-platform/platform"
)

func TestKVQueueIsFirstInFirstOut(t *testing.T) {
	q := KVQueue{KV: platform.NewMemoryKV(time.Now)}
	ctx := context.Background()
	if _, ok, err := q.Pop(ctx); ok || err != nil {
		t.Fatalf("lege wachtrij: %v %v", ok, err)
	}
	for _, id := range []int64{4, 9, 2} {
		if err := q.Push(ctx, id); err != nil {
			t.Fatal(err)
		}
	}
	for _, want := range []int64{4, 9, 2} {
		if id, ok, err := q.Pop(ctx); !ok || err != nil || id != want {
			t.Fatalf("kreeg %d %v %v, wilde %d", id, ok, err, want)
		}
	}
}

func TestKVQueueWithoutKVAndInvalidItem(t *testing.T) {
	ctx := context.Background()
	if err := (KVQueue{}).Push(ctx, 1); err == nil {
		t.Error("push zonder Redis hoort een fout te geven")
	}
	if _, ok, err := (KVQueue{}).Pop(ctx); ok || err != nil {
		t.Errorf("pop zonder Redis: %v %v", ok, err)
	}
	kv := platform.NewMemoryKV(time.Now)
	_, _ = kv.RPush(ctx, QueueKey, "abc", "7")
	q := KVQueue{KV: kv}
	if _, ok, err := q.Pop(ctx); ok || err == nil {
		t.Errorf("onleesbaar item hoort een fout te geven: %v %v", ok, err)
	}
	if id, ok, err := q.Pop(ctx); !ok || err != nil || id != 7 {
		t.Errorf("volgende item: %d %v %v", id, ok, err)
	}
}

func TestSleepCtxStopsWhenContextEnds(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	start := time.Now()
	if err := SleepCtx(ctx, time.Hour); err == nil || time.Since(start) > time.Second {
		t.Fatalf("%v", err)
	}
	if err := SleepCtx(context.Background(), time.Millisecond); err != nil {
		t.Fatal(err)
	}
}

func TestHTTPProbeOnlyAcceptsStatus200(t *testing.T) {
	status := http.StatusOK
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(status) }))
	defer srv.Close()
	probe := HTTPProbe(srv.Client())
	if err := probe(context.Background(), srv.URL+"/health"); err != nil {
		t.Fatalf("200: %v", err)
	}
	for _, st := range []int{http.StatusNoContent, http.StatusServiceUnavailable, http.StatusNotFound} {
		status = st
		if err := probe(context.Background(), srv.URL+"/health"); err == nil {
			t.Errorf("status %d hoort een fout te geven", st)
		}
	}
	srv.Close()
	if err := probe(context.Background(), srv.URL+"/health"); err == nil {
		t.Error("onbereikbaar hoort een fout te geven")
	}
}

func TestSpecDefaultsFromEnv(t *testing.T) {
	env := map[string]string{"PROXMOX_TEMPLATE_STORAGE": "nfs", "PROXMOX_BRIDGE": "vmbr9"}
	got := SpecDefaultsFromEnv(func(k string) string { return env[k] })
	if got != (SpecDefaults{TemplateStorage: "nfs", Bridge: "vmbr9"}) {
		t.Fatalf("%+v", got)
	}
}
