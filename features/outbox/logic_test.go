package outbox

import (
	"testing"
	"time"
)

func TestNewUUIDv7MatchesRFC9562Vector(t *testing.T) {
	rnd := [10]byte{0x0C, 0xC3, 0x18, 0xC4, 0xDC, 0x0C, 0x0C, 0x07, 0x39, 0x8F}
	got := NewUUIDv7(0x017F22E279B0, rnd)
	if want := "017f22e2-79b0-7cc3-98c4-dc0c0c07398f"; got != want {
		t.Fatalf("kreeg %s, wil %s", got, want)
	}
}

func TestIsUUIDv7(t *testing.T) {
	cases := []struct {
		in string
		ok bool
	}{
		{"017f22e2-79b0-7cc3-98c4-dc0c0c07398f", true},
		{"017F22E2-79B0-7CC3-98C4-DC0C0C07398F", true},
		{"017f22e2-79b0-4cc3-98c4-dc0c0c07398f", false},
		{"017f22e2-79b0-7cc3-48c4-dc0c0c07398f", false},
		{"017f22e279b07cc398c4dc0c0c07398f", false},
		{"017f22e2-79b0-7cc3-98c4-dc0c0c07398g", false},
		{"", false},
	}
	for _, c := range cases {
		if IsUUIDv7(c.in) != c.ok {
			t.Errorf("IsUUIDv7(%q) moet %v zijn", c.in, c.ok)
		}
	}
}

func TestQueueKeySeparatesTenants(t *testing.T) {
	if QueueKey("7", "abc") != "7/abc" {
		t.Fatal("verwacht tenant/id")
	}
	if QueueKey("7", "abc") == QueueKey("8", "abc") {
		t.Fatal("verschillende tenants mogen niet botsen")
	}
}

func TestBackoffDoublesAndCaps(t *testing.T) {
	cfg := Config{BaseDelay: time.Second, MaxDelay: 10 * time.Second}
	want := map[int]time.Duration{0: 0, -1: 0, 1: time.Second, 2: 2 * time.Second, 3: 4 * time.Second,
		4: 8 * time.Second, 5: 10 * time.Second, 70: 10 * time.Second}
	for n, d := range want {
		if got := Backoff(n, cfg); got != d {
			t.Errorf("Backoff(%d) = %v, wil %v", n, got, d)
		}
	}
}

func TestIsDue(t *testing.T) {
	now := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	cases := []struct {
		name string
		it   Item
		due  bool
	}{
		{"nu", Item{Status: StatusPending, NextAt: now}, true},
		{"verleden", Item{Status: StatusPending, NextAt: now.Add(-time.Second)}, true},
		{"toekomst", Item{Status: StatusPending, NextAt: now.Add(time.Second)}, false},
		{"sent", Item{Status: StatusSent, NextAt: now}, false},
		{"dead", Item{Status: StatusDead, NextAt: now}, false},
	}
	for _, c := range cases {
		if IsDue(c.it, now) != c.due {
			t.Errorf("%s: verwacht %v", c.name, c.due)
		}
	}
}

func TestNextState(t *testing.T) {
	now := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	cfg := Config{MaxAttempts: 3, BaseDelay: time.Second, MaxDelay: time.Minute}
	it := Item{ID: "x", TenantID: "7", Status: StatusPending}

	ok := NextState(it, false, now, cfg)
	if ok.Status != StatusSent || ok.Attempts != 1 || ok.ID != "x" {
		t.Fatalf("succes: %+v", ok)
	}
	f1 := NextState(it, true, now, cfg)
	if f1.Status != StatusPending || f1.Attempts != 1 || !f1.NextAt.Equal(now.Add(time.Second)) {
		t.Fatalf("eerste mislukking: %+v", f1)
	}
	f2 := NextState(f1, true, now, cfg)
	if f2.Status != StatusPending || f2.Attempts != 2 || !f2.NextAt.Equal(now.Add(2*time.Second)) {
		t.Fatalf("tweede mislukking: %+v", f2)
	}
	f3 := NextState(f2, true, now, cfg)
	if f3.Status != StatusDead || f3.Attempts != 3 {
		t.Fatalf("derde mislukking moet dead zijn: %+v", f3)
	}
}

func TestValidateAdd(t *testing.T) {
	if f := ValidateAdd("7", "app.t.created", []byte("{}")); len(f) != 0 {
		t.Fatalf("geldig, kreeg %v", f)
	}
	f := ValidateAdd("", "", make([]byte, MaxPayload+1))
	for _, k := range []string{"tenant", "topic", "payload"} {
		if f[k] == "" {
			t.Errorf("veld %s mist melding: %v", k, f)
		}
	}
	if f := ValidateAdd("7", "x", nil); len(f) != 0 {
		t.Fatalf("lege payload is toegestaan: %v", f)
	}
}
