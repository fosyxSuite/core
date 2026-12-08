package main

import (
	"context"
	"strings"
	"testing"

	"fosyx-platform/platform"
)

func TestConnectKVWithoutURLFailsClearly(t *testing.T) {
	_, err := connectKV(context.Background(), platform.Config{})
	if err == nil || !strings.Contains(err.Error(), "REDIS_URL") {
		t.Fatalf("err = %v", err)
	}
}

func TestConnectKVUnreachableFails(t *testing.T) {
	_, err := connectKV(context.Background(), platform.Config{RedisURL: "redis://127.0.0.1:1/0"})
	if err == nil {
		t.Fatal("onbereikbare Redis moet een fout geven")
	}
}

func TestConnectKVInvalidURLFails(t *testing.T) {
	_, err := connectKV(context.Background(), platform.Config{RedisURL: "http://x"})
	if err == nil || !strings.Contains(err.Error(), "REDIS_URL") {
		t.Fatalf("err = %v", err)
	}
}
