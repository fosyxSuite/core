package platform

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func gateFixture(t *testing.T) (*fakeIdP, http.Handler, *Auth) {
	t.Helper()
	idp := newFakeIdP(t)
	auth := &Auth{Secret: []byte("secret"), Now: func() time.Time { return testNow }, KV: NewMemoryKV(func() time.Time { return testNow })}
	inner := auth.Protect(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusNoContent) })
	return idp, NewFosyxIDGate(inner, auth, idp.verifier()), auth
}

func gateGet(h http.Handler, path, token string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodGet, path, nil)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestGateMeWithValidTokenReturnsIdentity(t *testing.T) {
	idp, h, _ := gateFixture(t)
	rec := gateGet(h, "/api/v1/auth/me", idp.token(t, nil))
	if rec.Code != 200 {
		t.Fatalf("status %d: %s", rec.Code, rec.Body)
	}
	var got map[string]string
	json.Unmarshal(rec.Body.Bytes(), &got)
	want := map[string]string{"id": "u-1", "username": "anna", "role": "admin", "tenant_id": "acme"}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("%s = %q, want %q", k, got[k], v)
		}
	}
}

func TestGateUserWithoutAdminRoleGetsRoleUser(t *testing.T) {
	idp, h, _ := gateFixture(t)
	tok := idp.token(t, map[string]any{"realm_access": map[string]any{"roles": []string{"viewer"}}})
	rec := gateGet(h, "/api/v1/auth/me", tok)
	var got map[string]string
	json.Unmarshal(rec.Body.Bytes(), &got)
	if rec.Code != 200 || got["role"] != "user" {
		t.Fatalf("status %d body %s", rec.Code, rec.Body)
	}
}

func TestGateRejectsBadTokensWith401(t *testing.T) {
	idp, h, _ := gateFixture(t)
	cases := map[string]string{
		"expired":        idp.token(t, map[string]any{"exp": testNow.Add(-time.Hour).Unix()}),
		"wrong issuer":   idp.token(t, map[string]any{"iss": "https://evil.example"}),
		"wrong audience": idp.token(t, map[string]any{"aud": "other"}),
		"unknown kid":    signJWT(t, idp.key, "RS256", "nope", idp.claims(nil)),
	}
	for name, tok := range cases {
		if rec := gateGet(h, "/api/v1/auth/me", tok); rec.Code != 401 {
			t.Errorf("%s: status %d, want 401", name, rec.Code)
		}
	}
}

func TestGateValidTokenOnOtherRouteIs403(t *testing.T) {
	idp, h, _ := gateFixture(t)
	if rec := gateGet(h, "/api/v1/users", idp.token(t, nil)); rec.Code != 403 {
		t.Fatalf("status %d, want 403", rec.Code)
	}
}

func TestGateLocalSessionTokenStillWorks(t *testing.T) {
	_, h, auth := gateFixture(t)
	tok, _ := NewToken()
	if err := SaveSession(nil2ctx(), auth.KV, tok, Principal{ID: 1, Username: "a", Role: "admin"}, time.Hour); err != nil {
		t.Fatal(err)
	}
	if rec := gateGet(h, "/x", tok); rec.Code != 204 {
		t.Fatalf("status %d, want 204", rec.Code)
	}
	if rec := gateGet(h, "/x", ""); rec.Code != 401 {
		t.Fatalf("no token: status %d, want 401", rec.Code)
	}
}

func TestWithoutGateAJWTIsRejectedWith401(t *testing.T) {
	idp := newFakeIdP(t)
	auth := &Auth{Secret: []byte("secret"), Now: func() time.Time { return testNow }}
	h := auth.Protect(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(204) })
	if rec := gateGet(h, "/api/v1/auth/me", idp.token(t, nil)); rec.Code != 401 {
		t.Fatalf("status %d, want 401", rec.Code)
	}
}

func TestBearerTokenAndLooksLikeJWT(t *testing.T) {
	if BearerToken("Bearer abc") != "abc" || BearerToken("abc") != "" || BearerToken("") != "" {
		t.Fatal("BearerToken")
	}
	if !LooksLikeJWT("a.b.c") || LooksLikeJWT("a.b") || LooksLikeJWT("a..c") || LooksLikeJWT("deadbeef") {
		t.Fatal("LooksLikeJWT")
	}
}
