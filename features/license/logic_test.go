package license

import (
	"bytes"
	"crypto/ed25519"
	"encoding/base64"
	"strings"
	"testing"
	"time"
)

var (
	testPriv = ed25519.NewKeyFromSeed(bytes.Repeat([]byte{7}, 32))
	testPub  = testPriv.Public().(ed25519.PublicKey)
	t0       = time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
)

func goodPayload() Payload {
	return Payload{Customer: "Acme BV", IssuedAt: t0, ExpiresAt: t0.AddDate(1, 0, 0), MaxNodes: 5, KeyID: "k-001"}
}

func mustSign(t *testing.T, p Payload) string {
	t.Helper()
	k, err := Sign(testPriv, p)
	if err != nil {
		t.Fatal(err)
	}
	return k
}

func TestValidKeyReturnsPayload(t *testing.T) {
	key := mustSign(t, goodPayload())
	r := Verify(key, testPub, t0.AddDate(0, 6, 0))
	if r.Status != StatusValid {
		t.Fatalf("status %q", r.Status)
	}
	if r.Payload.Customer != "Acme BV" || r.Payload.MaxNodes != 5 || !r.Payload.ExpiresAt.Equal(t0.AddDate(1, 0, 0)) || r.Payload.KeyID != "k-001" {
		t.Fatalf("payload %+v", r.Payload)
	}
}

func TestKeyFormatHasTwoBase64urlParts(t *testing.T) {
	key := mustSign(t, goodPayload())
	parts := strings.Split(key, ".")
	if len(parts) != 2 || strings.ContainsAny(key, "+/=") {
		t.Fatalf("formaat: %q", key)
	}
}

func TestChangedPayloadCharIsInvalidSignature(t *testing.T) {
	key := mustSign(t, goodPayload())
	for _, i := range []int{3, 10, 25} {
		b := []byte(key)
		if b[i] == 'A' {
			b[i] = 'B'
		} else {
			b[i] = 'A'
		}
		if r := Verify(string(b), testPub, t0); r.Status != StatusInvalidSignature {
			t.Fatalf("pos %d: %q", i, r.Status)
		}
	}
}

func TestOtherPublicKeyIsInvalidSignature(t *testing.T) {
	other := ed25519.NewKeyFromSeed(bytes.Repeat([]byte{9}, 32)).Public().(ed25519.PublicKey)
	if r := Verify(mustSign(t, goodPayload()), other, t0); r.Status != StatusInvalidSignature {
		t.Fatalf("status %q", r.Status)
	}
}

func TestExpiredKey(t *testing.T) {
	key := mustSign(t, goodPayload())
	cases := map[string]time.Time{"na": t0.AddDate(1, 0, 1), "precies": t0.AddDate(1, 0, 0)}
	for name, now := range cases {
		r := Verify(key, testPub, now)
		if r.Status != StatusExpired || r.Payload.Customer != "Acme BV" {
			t.Fatalf("%s: %+v", name, r)
		}
	}
	if r := Verify(key, testPub, t0.AddDate(1, 0, 0).Add(-time.Second)); r.Status != StatusValid {
		t.Fatalf("net voor einde: %q", r.Status)
	}
}

func rawSigned(raw string) string { return SignBytes(testPriv, []byte(raw)) }

func TestMalformedInputNeverPanics(t *testing.T) {
	good := mustSign(t, goodPayload())
	payloadPart := strings.Split(good, ".")[0]
	cases := map[string]string{
		"leeg":              "",
		"onzin":             "dit is onzin",
		"geen punt":         "abcdef",
		"alleen punt":       ".",
		"drie delen":        good + ".x",
		"geen base64":       "!!!.???",
		"korte sig":         payloadPart + "." + base64.RawURLEncoding.EncodeToString([]byte("kort")),
		"lege payload":      "." + strings.Split(good, ".")[1],
		"padding":           payloadPart + "=." + strings.Split(good, ".")[1],
		"geen json":         rawSigned("geen json"),
		"lege json":         rawSigned("{}"),
		"json array":        rawSigned("[1,2]"),
		"ontbrekende klant": rawSigned(`{"issued_at":"2026-01-01T00:00:00Z","expires_at":"2027-01-01T00:00:00Z","max_nodes":3,"key_id":"a"}`),
		"nul nodes":         rawSigned(`{"customer":"a","issued_at":"2026-01-01T00:00:00Z","expires_at":"2027-01-01T00:00:00Z","max_nodes":0,"key_id":"a"}`),
		"slechte datum":     rawSigned(`{"customer":"a","issued_at":"gisteren","expires_at":"2027-01-01T00:00:00Z","max_nodes":1,"key_id":"a"}`),
	}
	for name, key := range cases {
		if r := Verify(key, testPub, t0); r.Status != StatusMalformed {
			t.Errorf("%s: %q", name, r.Status)
		}
	}
}

func TestBadPublicKeyLengthIsMalformed(t *testing.T) {
	if r := Verify(mustSign(t, goodPayload()), ed25519.PublicKey{1, 2}, t0); r.Status != StatusMalformed {
		t.Fatalf("status %q", r.Status)
	}
	if r := Verify(mustSign(t, goodPayload()), nil, t0); r.Status != StatusMalformed {
		t.Fatalf("nil: %q", r.Status)
	}
}

func TestSignRejectsInvalidPayload(t *testing.T) {
	bad := []func(*Payload){
		func(p *Payload) { p.Customer = " " },
		func(p *Payload) { p.KeyID = "" },
		func(p *Payload) { p.MaxNodes = 0 },
		func(p *Payload) { p.ExpiresAt = time.Time{} },
		func(p *Payload) { p.ExpiresAt = p.IssuedAt.Add(-time.Hour) },
	}
	for i, mod := range bad {
		p := goodPayload()
		mod(&p)
		if _, err := Sign(testPriv, p); err == nil {
			t.Errorf("geval %d: geen fout", i)
		}
	}
}

func TestParsePublicKeyEncodings(t *testing.T) {
	for name, s := range map[string]string{
		"url": base64.RawURLEncoding.EncodeToString(testPub),
		"std": " " + base64.StdEncoding.EncodeToString(testPub) + "\n",
		"raw": base64.RawStdEncoding.EncodeToString(testPub),
	} {
		got, err := ParsePublicKey(s)
		if err != nil || !bytes.Equal(got, testPub) {
			t.Errorf("%s: %v", name, err)
		}
	}
	for _, s := range []string{"", "onzin!", base64.RawURLEncoding.EncodeToString([]byte("te kort"))} {
		if _, err := ParsePublicKey(s); err == nil {
			t.Errorf("%q: geen fout", s)
		}
	}
}

func TestResolvePublicKeyPrefersEnv(t *testing.T) {
	env := base64.RawURLEncoding.EncodeToString(testPub)
	other := base64.RawURLEncoding.EncodeToString(bytes.Repeat([]byte{1}, 32))
	if got, err := ResolvePublicKey(env, other); err != nil || !bytes.Equal(got, testPub) {
		t.Fatalf("env wint niet: %v", err)
	}
	if got, err := ResolvePublicKey("  ", env); err != nil || !bytes.Equal(got, testPub) {
		t.Fatalf("builtin: %v", err)
	}
	if _, err := ResolvePublicKey("", ""); err == nil {
		t.Fatal("beide leeg moet falen")
	}
	if _, err := ResolvePublicKey("kapot!", env); err == nil {
		t.Fatal("ongeldige env mag niet terugvallen op builtin")
	}
}
