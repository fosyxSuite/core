package platform

import (
	"context"
	"errors"
	"fmt"
	"os"
	"testing"
	"time"
)

// kvHarness: een store plus een manier om de tijd vooruit te zetten.
type kvHarness struct {
	kv      KeyValueStore
	advance func(d time.Duration)
	prefix  string
}

func TestMemoryKV(t *testing.T) {
	now := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	clock := func() time.Time { return now }
	runKVSuite(t, kvHarness{
		kv:      NewMemoryKV(clock),
		advance: func(d time.Duration) { now = now.Add(d) },
		prefix:  "t:",
	})
}

func TestRedisKV(t *testing.T) {
	url := os.Getenv("REDIS_URL")
	if url == "" {
		t.Skip("REDIS_URL ontbreekt: Redis-test overgeslagen")
	}
	kv, err := NewRedisKV(context.Background(), url)
	if err != nil {
		t.Fatalf("verbinden: %v", err)
	}
	defer kv.Close()
	runKVSuite(t, kvHarness{
		kv:      kv,
		advance: func(d time.Duration) { time.Sleep(d + 50*time.Millisecond) },
		prefix:  fmt.Sprintf("fosyxtest:%d:", time.Now().UnixNano()),
	})
}

// runKVSuite is de gedeelde testsuite voor alle KeyValueStore-implementaties.
func runKVSuite(t *testing.T, h kvHarness) {
	ctx := context.Background()
	kv := h.kv
	k := func(s string) string { return h.prefix + s }
	t.Cleanup(func() {
		kv.Delete(ctx, k("a"), k("n"), k("q"), k("t"), k("s"), k("e"))
	})

	t.Run("ping", func(t *testing.T) {
		if err := kv.Ping(ctx); err != nil {
			t.Fatal(err)
		}
	})
	t.Run("get ontbrekend", func(t *testing.T) {
		if _, err := kv.Get(ctx, k("none")); !errors.Is(err, ErrKeyNotFound) {
			t.Fatalf("err = %v", err)
		}
	})
	t.Run("set en get", func(t *testing.T) {
		if err := kv.Set(ctx, k("a"), "waarde", 0); err != nil {
			t.Fatal(err)
		}
		if v, err := kv.Get(ctx, k("a")); err != nil || v != "waarde" {
			t.Fatalf("v=%q err=%v", v, err)
		}
	})
	t.Run("ttl laat sleutel verlopen", func(t *testing.T) {
		kv.Set(ctx, k("t"), "x", 100*time.Millisecond)
		if _, err := kv.Get(ctx, k("t")); err != nil {
			t.Fatalf("direct na set: %v", err)
		}
		h.advance(150 * time.Millisecond)
		if _, err := kv.Get(ctx, k("t")); !errors.Is(err, ErrKeyNotFound) {
			t.Fatalf("na ttl: %v", err)
		}
	})
	t.Run("set zonder ttl wist vervaltijd", func(t *testing.T) {
		kv.Set(ctx, k("s"), "1", 100*time.Millisecond)
		kv.Set(ctx, k("s"), "2", 0)
		h.advance(150 * time.Millisecond)
		if v, err := kv.Get(ctx, k("s")); err != nil || v != "2" {
			t.Fatalf("v=%q err=%v", v, err)
		}
	})
	t.Run("expire", func(t *testing.T) {
		if ok, _ := kv.Expire(ctx, k("none"), time.Second); ok {
			t.Fatal("ontbrekende sleutel moet false geven")
		}
		kv.Set(ctx, k("e"), "x", 0)
		if ok, err := kv.Expire(ctx, k("e"), 100*time.Millisecond); err != nil || !ok {
			t.Fatalf("ok=%v err=%v", ok, err)
		}
		h.advance(150 * time.Millisecond)
		if _, err := kv.Get(ctx, k("e")); !errors.Is(err, ErrKeyNotFound) {
			t.Fatalf("na expire: %v", err)
		}
	})
	t.Run("incr", func(t *testing.T) {
		for want := int64(1); want <= 3; want++ {
			if got, err := kv.Incr(ctx, k("n")); err != nil || got != want {
				t.Fatalf("got=%d want=%d err=%v", got, want, err)
			}
		}
		kv.Set(ctx, k("n"), "abc", 0)
		if _, err := kv.Incr(ctx, k("n")); !errors.Is(err, ErrNotInteger) {
			t.Fatalf("err = %v", err)
		}
	})
	t.Run("delete telt verwijderde", func(t *testing.T) {
		kv.Set(ctx, k("a"), "x", 0)
		n, err := kv.Delete(ctx, k("a"), k("none"))
		if err != nil || n != 1 {
			t.Fatalf("n=%d err=%v", n, err)
		}
	})
	t.Run("lijsten", func(t *testing.T) {
		if n, _ := kv.RPush(ctx, k("q"), "1", "2"); n != 2 {
			t.Fatalf("rpush n=%d", n)
		}
		if n, _ := kv.LPush(ctx, k("q"), "0"); n != 3 {
			t.Fatalf("lpush n=%d", n)
		}
		got, err := kv.LRange(ctx, k("q"), 0, -1)
		if err != nil || fmt.Sprint(got) != "[0 1 2]" {
			t.Fatalf("lrange=%v err=%v", got, err)
		}
		if got, _ := kv.LRange(ctx, k("q"), 1, 1); fmt.Sprint(got) != "[1]" {
			t.Fatalf("lrange 1..1 = %v", got)
		}
		if n, _ := kv.LLen(ctx, k("q")); n != 3 {
			t.Fatalf("llen=%d", n)
		}
		if v, _ := kv.LPop(ctx, k("q")); v != "0" {
			t.Fatalf("lpop=%q", v)
		}
		if v, _ := kv.RPop(ctx, k("q")); v != "2" {
			t.Fatalf("rpop=%q", v)
		}
		kv.RPop(ctx, k("q"))
		if _, err := kv.LPop(ctx, k("q")); !errors.Is(err, ErrKeyNotFound) {
			t.Fatalf("lege lijst: %v", err)
		}
		if got, err := kv.LRange(ctx, k("q"), 0, -1); err != nil || len(got) != 0 {
			t.Fatalf("lege lrange=%v err=%v", got, err)
		}
	})
	t.Run("verkeerd type", func(t *testing.T) {
		kv.RPush(ctx, k("q"), "x")
		if _, err := kv.Get(ctx, k("q")); !errors.Is(err, ErrWrongType) {
			t.Fatalf("get op lijst: %v", err)
		}
		kv.Delete(ctx, k("q"))
	})
}
