package platform

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"strings"
	"time"
)

// Principal is de ingelogde gebruiker. Token is het Bearer-token van deze aanvraag
// (alleen gevuld bij een sessietoken; wordt nooit opgeslagen).
type Principal struct {
	ID       int64  `json:"id"`
	Username string `json:"username"`
	Role     string `json:"role"`
	TenantID int64  `json:"tenant_id"`
	Token    string `json:"-"`
}

type ctxKey struct{}

// WithPrincipal zet p in de context.
func WithPrincipal(ctx context.Context, p Principal) context.Context {
	return context.WithValue(ctx, ctxKey{}, p)
}

// PrincipalFrom haalt de Principal uit de context.
func PrincipalFrom(ctx context.Context) (Principal, bool) {
	p, ok := ctx.Value(ctxKey{}).(Principal)
	return p, ok
}

// Auth verifieert Bearer-tokens: HS256-JWT's (claims sub, role, exp) of
// ondoorzichtige sessietokens in KV (zie session.go). KV mag nil zijn.
type Auth struct {
	Secret []byte
	Now    func() time.Time
	KV     KeyValueStore
}

type claims struct {
	Sub  string `json:"sub"`
	Role string `json:"role"`
	Exp  int64  `json:"exp"`
}

// Verify controleert handtekening en verloop; geeft de Principal.
func (a *Auth) Verify(token string) (Principal, bool) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return Principal{}, false
	}
	mac := hmac.New(sha256.New, a.Secret)
	mac.Write([]byte(parts[0] + "." + parts[1]))
	sig, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil || !hmac.Equal(sig, mac.Sum(nil)) {
		return Principal{}, false
	}
	raw, err := base64.RawURLEncoding.DecodeString(parts[1])
	var c claims
	if err != nil || json.Unmarshal(raw, &c) != nil || c.Sub == "" {
		return Principal{}, false
	}
	if c.Exp != 0 && a.Now().Unix() >= c.Exp {
		return Principal{}, false
	}
	return Principal{Username: c.Sub, Role: c.Role}, true
}

// authenticate probeert eerst het JWT en daarna de sessie in KV.
func (a *Auth) authenticate(ctx context.Context, token string) (Principal, bool) {
	if p, ok := a.Verify(token); ok {
		return p, true
	}
	return LoadSession(ctx, a.KV, token)
}

// Protect eist een geldig Bearer-token (401) en, met roles, een van die rollen (403).
func (a *Auth) Protect(h http.HandlerFunc, roles ...string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		p, ok := a.authenticate(r.Context(), token)
		if !ok {
			WriteLocalizedError(w, r, http.StatusUnauthorized, CodeUnauthorized, nil)
			return
		}
		if len(roles) > 0 && !contains(roles, p.Role) {
			WriteLocalizedError(w, r, http.StatusForbidden, CodeForbidden, nil)
			return
		}
		h(w, r.WithContext(WithPrincipal(r.Context(), p)))
	})
}

func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}
