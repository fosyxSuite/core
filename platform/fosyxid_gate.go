package platform

import (
	"net/http"
	"strings"
)

// BearerToken haalt het token uit een Authorization-header ("Bearer x" -> "x"; anders "").
func BearerToken(header string) string {
	if !strings.HasPrefix(header, "Bearer ") {
		return ""
	}
	return strings.TrimSpace(strings.TrimPrefix(header, "Bearer "))
}

// LooksLikeJWT: precies drie niet-lege delen gescheiden door punten. Lokale sessietokens (64 hex) zijn dat nooit.
func LooksLikeJWT(token string) bool {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return false
	}
	for _, p := range parts {
		if p == "" {
			return false
		}
	}
	return true
}

// NewFosyxIDGate omhult next. Alleen bij een JWT-vormig token: eerst de lokale sessie/JWT (Auth.authenticate; geldig
// -> next), daarna FosyxID. Ongeldig -> 401. Geldig: GET /api/v1/auth/me wordt hier beantwoord met 200 en de Identity
// (id, username, role, tenant_id); elke andere route krijgt 403, omdat de tenant-slug nog niet veilig naar
// Principal.TenantID (int64) te zetten is. Andere tokens gaan ongewijzigd naar next.
func NewFosyxIDGate(next http.Handler, a *Auth, v *FosyxIDVerifier) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token := BearerToken(r.Header.Get("Authorization"))
		if !LooksLikeJWT(token) {
			next.ServeHTTP(w, r)
			return
		}
		if a != nil {
			if _, ok := a.authenticate(r.Context(), token); ok {
				next.ServeHTTP(w, r)
				return
			}
		}
		id, err := v.Verify(r.Context(), token)
		if err != nil {
			WriteLocalizedError(w, r, http.StatusUnauthorized, CodeUnauthorized, nil)
			return
		}
		if r.Method == http.MethodGet && r.URL.Path == "/api/v1/auth/me" {
			WriteJSON(w, http.StatusOK, id)
			return
		}
		WriteLocalizedError(w, r, http.StatusForbidden, CodeForbidden, nil)
	})
}
