package platform

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestSessionRoundTripAndDelete(t *testing.T) {
	now := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	kv := NewMemoryKV(func() time.Time { return now })
	ctx := context.Background()
	tok, err := NewToken()
	if err != nil || len(tok) != 64 {
		t.Fatalf("token: %q %v", tok, err)
	}
	p := Principal{ID: 7, Username: "ann", Role: "user", TenantID: 3}
	if err := SaveSession(ctx, kv, tok, p, time.Hour); err != nil {
		t.Fatal(err)
	}
	got, ok := LoadSession(ctx, kv, tok)
	if !ok || got.ID != 7 || got.Username != "ann" || got.TenantID != 3 || got.Token != tok {
		t.Fatalf("sessie: %+v %v", got, ok)
	}
	if err := DeleteSession(ctx, kv, tok); err != nil {
		t.Fatal(err)
	}
	if _, ok := LoadSession(ctx, kv, tok); ok {
		t.Error("sessie hoort weg te zijn na DeleteSession")
	}
}

func TestProtectAcceptsSessionUntilExpiry(t *testing.T) {
	now := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	clock := func() time.Time { return now }
	kv := NewMemoryKV(clock)
	a := &Auth{Secret: []byte("s"), Now: clock, KV: kv}
	tok, _ := NewToken()
	_ = SaveSession(context.Background(), kv, tok, Principal{ID: 1, Username: "a", Role: "admin"}, time.Hour)
	h := a.Protect(func(w http.ResponseWriter, r *http.Request) {
		p, _ := PrincipalFrom(r.Context())
		if p.Token != tok || p.Role != "admin" {
			t.Errorf("principal: %+v", p)
		}
	}, "admin")
	call := func() int {
		req := httptest.NewRequest("GET", "/x", nil)
		req.Header.Set("Authorization", "Bearer "+tok)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec.Code
	}
	if c := call(); c != 200 {
		t.Fatalf("verwacht 200, kreeg %d", c)
	}
	now = now.Add(2 * time.Hour)
	if c := call(); c != 401 {
		t.Fatalf("verlopen token: verwacht 401, kreeg %d", c)
	}
}
