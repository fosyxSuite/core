package audit

import "testing"

func TestNewUUIDv7FormatAndMonotone(t *testing.T) {
	prev := ""
	for i := 0; i < 5000; i++ {
		id := NewUUIDv7(t0) // vaste klok: stijgen moet door de teller
		if !IsUUID(id) || id[14] != '7' {
			t.Fatalf("geen UUIDv7: %s", id)
		}
		if c := id[19]; c != '8' && c != '9' && c != 'a' && c != 'b' {
			t.Fatalf("variant fout: %s", id)
		}
		if id <= prev {
			t.Fatalf("niet stijgend: %s na %s", id, prev)
		}
		prev = id
	}
	if later := NewUUIDv7(t0.Add(1e12)); later <= prev {
		t.Fatalf("latere tijd niet groter")
	}
}

func TestNewUUIDv7ClockBackwardsStaysMonotone(t *testing.T) {
	a := NewUUIDv7(t0.Add(1e12))
	b := NewUUIDv7(t0)
	if b <= a {
		t.Fatalf("%s <= %s", b, a)
	}
}
