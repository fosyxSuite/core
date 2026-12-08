package edition

import (
	"crypto/ed25519"
	"crypto/rand"
	"errors"
	"reflect"
	"testing"
	"time"

	"fosyx-platform/features/license"
)

var t0 = time.Date(2026, 12, 7, 12, 0, 0, 0, time.UTC)

func testKeys(t *testing.T) (ed25519.PublicKey, ed25519.PrivateKey) {
	t.Helper()
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	return pub, priv
}

func signKey(t *testing.T, priv ed25519.PrivateKey, maxNodes int, expires time.Time) string {
	t.Helper()
	k, err := license.Sign(priv, license.Payload{Customer: "Acme", IssuedAt: t0.Add(-24 * time.Hour), ExpiresAt: expires, MaxNodes: maxNodes, KeyID: "k-1"})
	if err != nil {
		t.Fatal(err)
	}
	return k
}

func TestEvaluateKey(t *testing.T) {
	pub, priv := testKeys(t)
	otherPub, _ := testKeys(t)
	good := signKey(t, priv, 3, t0.Add(24*time.Hour))
	expired := signKey(t, priv, 3, t0.Add(-time.Hour))
	cases := []struct {
		name   string
		key    string
		pub    ed25519.PublicKey
		reason string
	}{
		{"geldig", good, pub, ""},
		{"verlopen", expired, pub, "expired"},
		{"andere sleutel", good, otherPub, "invalid_signature"},
		{"onzin", "geen-sleutel", pub, "malformed"},
		{"leeg", "", pub, "malformed"},
		{"zonder publieke sleutel", good, nil, "malformed"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			p, err := EvaluateKey(c.key, c.pub, t0)
			if c.reason == "" {
				if err != nil || p.Customer != "Acme" || p.MaxNodes != 3 {
					t.Fatalf("payload %+v, err %v", p, err)
				}
				return
			}
			var ike InvalidKeyError
			if !errors.Is(err, ErrInvalidKey) || !errors.As(err, &ike) || ike.Reason != c.reason {
				t.Fatalf("err = %v, wil reden %q", err, c.reason)
			}
		})
	}
}

func TestToEditionView(t *testing.T) {
	if got := ToEditionView(State{}); !reflect.DeepEqual(got, EditionView{Edition: "CE"}) {
		t.Fatalf("CE: %+v", got)
	}
	exp := t0.Add(time.Hour)
	st := State{Payload: &license.Payload{Customer: "Acme", MaxNodes: 3, ExpiresAt: exp}, ClusterMode: true}
	got := ToEditionView(st)
	if got.Edition != "EE" || got.Customer != "Acme" || got.MaxNodes != 3 || !got.ClusterMode || got.ExpiresAt == nil || !got.ExpiresAt.Equal(exp) {
		t.Fatalf("EE: %+v", got)
	}
	st.ClusterMode = false
	if v := ToEditionView(st); v.Edition != "EE" || v.ClusterMode {
		t.Fatalf("standalone EE: %+v", v)
	}
}

func TestAdmitNode(t *testing.T) {
	cases := []struct {
		name   string
		active []string
		node   string
		max    int
		want   bool
	}{
		{"leeg cluster", nil, "n1", 3, true},
		{"nog plek", []string{"n1", "n2"}, "n3", 3, true},
		{"vol", []string{"n1", "n2", "n3"}, "n4", 3, false},
		{"al lid bij vol cluster", []string{"n1", "n2", "n3"}, "n2", 3, true},
		{"max nul", nil, "n1", 0, false},
	}
	for _, c := range cases {
		if got := AdmitNode(c.active, c.node, c.max); got != c.want {
			t.Errorf("%s: %v, wil %v", c.name, got, c.want)
		}
	}
}

func TestActiveNodeIDs(t *testing.T) {
	ttl := 30 * time.Second
	seen := map[string]time.Time{
		"b": t0.Add(-10 * time.Second),
		"a": t0,
		"c": t0.Add(-30 * time.Second),
		"d": t0.Add(-time.Hour),
	}
	if got := ActiveNodeIDs(seen, t0, ttl); !reflect.DeepEqual(got, []string{"a", "b"}) {
		t.Fatalf("got %v", got)
	}
	got := ActiveNodeIDs(map[string]time.Time{}, t0, ttl)
	if got == nil || len(got) != 0 {
		t.Fatalf("leeg moet niet-nil zijn: %#v", got)
	}
}
