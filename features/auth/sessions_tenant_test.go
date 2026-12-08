package auth

import (
	"context"
	"testing"
	"time"

	"fosyx-platform/platform"
)

func TestRevokeTenantSessionsEndsAllSessionsOfThatTenantOnly(t *testing.T) {
	ctx := context.Background()
	now := func() time.Time { return time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC) }
	kv := platform.NewMemoryKV(now)
	sessions := map[string]platform.Principal{
		"tok-a1": {ID: 1, TenantID: 7},
		"tok-a2": {ID: 2, TenantID: 7},
		"tok-b1": {ID: 3, TenantID: 8},
	}
	for tok, p := range sessions {
		if err := platform.SaveSession(ctx, kv, tok, p, time.Hour); err != nil {
			t.Fatal(err)
		}
		if err := TrackSession(ctx, kv, p, tok, time.Hour); err != nil {
			t.Fatal(err)
		}
	}
	if err := RevokeTenantSessions(ctx, kv, 7); err != nil {
		t.Fatal(err)
	}
	for _, tok := range []string{"tok-a1", "tok-a2"} {
		if _, ok := platform.LoadSession(ctx, kv, tok); ok {
			t.Errorf("sessie %s van tenant 7 moet weg zijn", tok)
		}
	}
	if _, ok := platform.LoadSession(ctx, kv, "tok-b1"); !ok {
		t.Error("sessie van andere tenant moet blijven")
	}
}

func TestRevokeTenantSessionsWithoutIndexOrKVIsNoError(t *testing.T) {
	ctx := context.Background()
	if err := RevokeTenantSessions(ctx, nil, 7); err != nil {
		t.Fatal(err)
	}
	kv := platform.NewMemoryKV(time.Now)
	if err := RevokeTenantSessions(ctx, kv, 99); err != nil {
		t.Fatal(err)
	}
}

func TestTenantZeroSessionsAreNotIndexedPerTenant(t *testing.T) {
	ctx := context.Background()
	kv := platform.NewMemoryKV(time.Now)
	if err := TrackSession(ctx, kv, platform.Principal{ID: 1, TenantID: 0}, "tok", time.Hour); err != nil {
		t.Fatal(err)
	}
	n, _ := kv.LLen(ctx, TenantIndexKey(0))
	if n != 0 {
		t.Fatalf("tenant 0 hoort geen tenantindex te krijgen, kreeg %d", n)
	}
}
