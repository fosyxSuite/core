package auth

import (
	"context"
	"testing"
	"time"

	"fosyx-platform/platform"
)

func TestTrackAndRevokeUserSessions(t *testing.T) {
	ctx := context.Background()
	kv := platform.NewMemoryKV(func() time.Time { return testNow })
	p := platform.Principal{ID: 4, TenantID: 5, Username: "jan", Role: RoleUser}
	q := platform.Principal{ID: 5, TenantID: 5, Username: "piet", Role: RoleUser}
	for _, tok := range []string{"t1", "t2"} {
		_ = platform.SaveSession(ctx, kv, tok, p, time.Hour)
		if err := TrackSession(ctx, kv, p, tok, time.Hour); err != nil {
			t.Fatal(err)
		}
	}
	_ = platform.SaveSession(ctx, kv, "t3", q, time.Hour)
	_ = TrackSession(ctx, kv, q, "t3", time.Hour)

	if err := RevokeUserSessions(ctx, kv, 5, 4); err != nil {
		t.Fatal(err)
	}
	for _, tok := range []string{"t1", "t2"} {
		if _, ok := platform.LoadSession(ctx, kv, tok); ok {
			t.Errorf("sessie %s nog geldig", tok)
		}
	}
	if _, ok := platform.LoadSession(ctx, kv, "t3"); !ok {
		t.Error("sessie van andere gebruiker is ingetrokken")
	}
	if n, _ := kv.LLen(ctx, SessionIndexKey(5, 4)); n != 0 {
		t.Errorf("index niet leeg: %d", n)
	}
}

func TestRevokeUserSessionsWithoutSessionsIsNoError(t *testing.T) {
	kv := platform.NewMemoryKV(func() time.Time { return testNow })
	if err := RevokeUserSessions(context.Background(), kv, 1, 1); err != nil {
		t.Errorf("kreeg %v", err)
	}
	if err := RevokeUserSessions(context.Background(), nil, 1, 1); err != nil {
		t.Errorf("nil kv: %v", err)
	}
}

func TestIndexDoesNotContainRawToken(t *testing.T) {
	ctx := context.Background()
	kv := platform.NewMemoryKV(func() time.Time { return testNow })
	p := platform.Principal{ID: 1, TenantID: 1}
	_ = TrackSession(ctx, kv, p, "geheimtoken", time.Hour)
	items, _ := kv.LRange(ctx, SessionIndexKey(1, 1), 0, -1)
	if len(items) != 1 || items[0] == "geheimtoken" {
		t.Errorf("index: %v", items)
	}
}
