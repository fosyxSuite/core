package platform

import (
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"math/big"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

var testNow = time.Date(2026, 12, 7, 12, 0, 0, 0, time.UTC)

func b64(b []byte) string { return base64.RawURLEncoding.EncodeToString(b) }

func testKey(t *testing.T) *rsa.PrivateKey {
	t.Helper()
	k, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	return k
}

func signJWT(t *testing.T, key *rsa.PrivateKey, alg, kid string, claims map[string]any) string {
	t.Helper()
	h, _ := json.Marshal(map[string]string{"alg": alg, "typ": "JWT", "kid": kid})
	p, _ := json.Marshal(claims)
	in := b64(h) + "." + b64(p)
	sum := sha256.Sum256([]byte(in))
	sig, err := rsa.SignPKCS1v15(rand.Reader, key, crypto.SHA256, sum[:])
	if err != nil {
		t.Fatal(err)
	}
	return in + "." + b64(sig)
}

func jwksJSON(kid string, pub *rsa.PublicKey) []byte {
	b, _ := json.Marshal(map[string]any{"keys": []map[string]string{{
		"kty": "RSA", "kid": kid, "alg": "RS256", "use": "sig",
		"n": b64(pub.N.Bytes()), "e": b64(big.NewInt(int64(pub.E)).Bytes()),
	}}})
	return b
}

// fakeIdP is een nep-FosyxID met discovery en JWKS.
type fakeIdP struct {
	srv  *httptest.Server
	key  *rsa.PrivateKey
	kid  string
	hits int32 // aantal JWKS-aanvragen
}

func newFakeIdP(t *testing.T) *fakeIdP {
	t.Helper()
	idp := &fakeIdP{key: testKey(t), kid: "k1"}
	mux := http.NewServeMux()
	mux.HandleFunc("/.well-known/openid-configuration", func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]string{"jwks_uri": idp.srv.URL + "/jwks"})
	})
	mux.HandleFunc("/jwks", func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&idp.hits, 1)
		w.Write(jwksJSON(idp.kid, &idp.key.PublicKey))
	})
	idp.srv = httptest.NewServer(mux)
	t.Cleanup(idp.srv.Close)
	return idp
}

func (idp *fakeIdP) verifier() *FosyxIDVerifier {
	return NewFosyxIDVerifier(FosyxIDConfig{
		Issuer: idp.srv.URL, Audience: "fosyx-core", Client: idp.srv.Client(),
		Now: func() time.Time { return testNow },
	})
}

func (idp *fakeIdP) claims(over map[string]any) map[string]any {
	c := map[string]any{
		"iss": idp.srv.URL, "aud": "fosyx-core", "sub": "u-1", "preferred_username": "anna",
		"tenant": "acme", "realm_access": map[string]any{"roles": []string{"fosyx-admin"}},
		"exp": testNow.Add(time.Hour).Unix(), "nbf": testNow.Add(-time.Minute).Unix(),
	}
	for k, v := range over {
		if v == nil {
			delete(c, k)
		} else {
			c[k] = v
		}
	}
	return c
}

func (idp *fakeIdP) token(t *testing.T, over map[string]any) string {
	return signJWT(t, idp.key, "RS256", idp.kid, idp.claims(over))
}

func TestVerifyValidTokenIsAdminOfTenantAcme(t *testing.T) {
	idp := newFakeIdP(t)
	got, err := idp.verifier().Verify(context.Background(), idp.token(t, nil))
	if err != nil {
		t.Fatal(err)
	}
	want := Identity{ID: "u-1", Username: "anna", Role: "admin", TenantID: "acme"}
	if got != want {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

func TestVerifyWithoutAdminRoleGivesUser(t *testing.T) {
	idp := newFakeIdP(t)
	tok := idp.token(t, map[string]any{"realm_access": map[string]any{"roles": []string{"viewer"}}})
	got, err := idp.verifier().Verify(context.Background(), tok)
	if err != nil || got.Role != "user" {
		t.Fatalf("got %+v, err %v", got, err)
	}
}

func TestVerifyRejectsBadTokens(t *testing.T) {
	idp := newFakeIdP(t)
	other := testKey(t)
	cases := map[string]string{
		"expired":        idp.token(t, map[string]any{"exp": testNow.Add(-time.Hour).Unix()}),
		"wrong issuer":   idp.token(t, map[string]any{"iss": "https://evil.example"}),
		"wrong audience": idp.token(t, map[string]any{"aud": "other-app"}),
		"unknown kid":    signJWT(t, idp.key, "RS256", "nope", idp.claims(nil)),
		"foreign key":    signJWT(t, other, "RS256", idp.kid, idp.claims(nil)),
		"alg HS256":      signJWT(t, idp.key, "HS256", idp.kid, idp.claims(nil)),
		"not yet valid":  idp.token(t, map[string]any{"nbf": testNow.Add(time.Hour).Unix()}),
		"no tenant":      idp.token(t, map[string]any{"tenant": nil}),
		"no subject":     idp.token(t, map[string]any{"sub": nil}),
		"garbage":        "abc.def",
	}
	for name, tok := range cases {
		if _, err := idp.verifier().Verify(context.Background(), tok); !errors.Is(err, ErrFosyxID) {
			t.Errorf("%s: want ErrFosyxID, got %v", name, err)
		}
	}
}

func TestVerifyAcceptsAudienceList(t *testing.T) {
	idp := newFakeIdP(t)
	tok := idp.token(t, map[string]any{"aud": []string{"x", "fosyx-core"}})
	if _, err := idp.verifier().Verify(context.Background(), tok); err != nil {
		t.Fatal(err)
	}
}

func TestUnknownKidRefreshesJWKSAtMostOncePerMinute(t *testing.T) {
	idp := newFakeIdP(t)
	v := idp.verifier()
	bad := signJWT(t, idp.key, "RS256", "nope", idp.claims(nil))
	for i := 0; i < 5; i++ {
		v.Verify(context.Background(), bad)
	}
	if n := atomic.LoadInt32(&idp.hits); n != 1 {
		t.Fatalf("JWKS hits = %d, want 1", n)
	}
	v.Verify(context.Background(), idp.token(t, nil))
	if n := atomic.LoadInt32(&idp.hits); n != 1 {
		t.Fatalf("valid token must use the cache, hits = %d", n)
	}
}

func TestParseJWTSplitsPartsAndRejectsMalformed(t *testing.T) {
	key := testKey(t)
	tok := signJWT(t, key, "RS256", "k1", map[string]any{"sub": "u", "tenant": "acme"})
	h, c, in, sig, err := ParseJWT(tok)
	if err != nil || h.Alg != "RS256" || h.Kid != "k1" || c.Sub != "u" || c.Tenant != "acme" || len(in) == 0 || len(sig) == 0 {
		t.Fatalf("got %+v %+v err %v", h, c, err)
	}
	for _, bad := range []string{"", "a.b", "a.b.c.d", "!!.!!.!!"} {
		if _, _, _, _, err := ParseJWT(bad); !errors.Is(err, ErrFosyxID) {
			t.Errorf("%q: want ErrFosyxID, got %v", bad, err)
		}
	}
}

func TestCheckClaims(t *testing.T) {
	ok := fosyxClaims{Iss: "i", Sub: "s", Aud: json.RawMessage(`"a"`), Exp: testNow.Add(time.Hour).Unix()}
	mod := func(f func(*fosyxClaims)) fosyxClaims { c := ok; f(&c); return c }
	cases := []struct {
		name string
		c    fosyxClaims
		good bool
	}{
		{"valid", ok, true},
		{"no exp", mod(func(c *fosyxClaims) { c.Exp = 0 }), false},
		{"expired", mod(func(c *fosyxClaims) { c.Exp = testNow.Unix() }), false},
		{"wrong iss", mod(func(c *fosyxClaims) { c.Iss = "x" }), false},
		{"wrong aud", mod(func(c *fosyxClaims) { c.Aud = json.RawMessage(`["b"]`) }), false},
		{"nbf future", mod(func(c *fosyxClaims) { c.Nbf = testNow.Unix() + 5 }), false},
		{"no sub", mod(func(c *fosyxClaims) { c.Sub = "" }), false},
	}
	for _, tc := range cases {
		err := CheckClaims(tc.c, "i", "a", testNow)
		if (err == nil) != tc.good || (err != nil && !errors.Is(err, ErrFosyxID)) {
			t.Errorf("%s: err = %v", tc.name, err)
		}
	}
}

func TestIdentityFromClaims(t *testing.T) {
	c := fosyxClaims{Sub: "u-9", Tenant: "acme", Roles: []string{"fosyx-admin"}}
	id, err := IdentityFromClaims(c)
	if err != nil || id != (Identity{ID: "u-9", Username: "u-9", Role: "admin", TenantID: "acme"}) {
		t.Fatalf("got %+v err %v", id, err)
	}
	c = fosyxClaims{Sub: "u-9", Tenant: "acme", Username: "bo", Role: "fosyx-admin"}
	if id, _ := IdentityFromClaims(c); id.Role != "admin" || id.Username != "bo" {
		t.Fatalf("role claim: %+v", id)
	}
	if _, err := IdentityFromClaims(fosyxClaims{Sub: "u"}); !errors.Is(err, ErrFosyxID) {
		t.Fatalf("missing tenant: %v", err)
	}
}

func TestParseJWKSKeepsOnlyRSAKeysWithKid(t *testing.T) {
	key := testKey(t)
	keys, err := ParseJWKS(jwksJSON("a", &key.PublicKey))
	if err != nil || keys["a"] == nil || keys["a"].N.Cmp(key.N) != 0 || keys["a"].E != key.E {
		t.Fatalf("keys %v err %v", keys, err)
	}
	other, _ := ParseJWKS([]byte(`{"keys":[{"kty":"EC","kid":"e"},{"kty":"RSA","n":"AQAB","e":"AQAB"}]}`))
	if len(other) != 0 {
		t.Fatalf("expected no keys, got %v", other)
	}
	if _, err := ParseJWKS([]byte("{")); err == nil {
		t.Fatal("invalid JSON must fail")
	}
}

func TestMapRoleShouldRefreshAudienceList(t *testing.T) {
	if MapRole([]string{"x", "fosyx-admin"}) != "admin" || MapRole(nil) != "user" || MapRole([]string{"admin"}) != "user" {
		t.Fatal("MapRole")
	}
	if !ShouldRefresh(testNow, testNow, false) || ShouldRefresh(testNow, testNow.Add(59*time.Second), true) ||
		!ShouldRefresh(testNow, testNow.Add(time.Minute), true) {
		t.Fatal("ShouldRefresh")
	}
	if len(AudienceList(json.RawMessage(`"a"`))) != 1 || len(AudienceList(json.RawMessage(`["a","b"]`))) != 2 || AudienceList(nil) != nil {
		t.Fatal("AudienceList")
	}
}
