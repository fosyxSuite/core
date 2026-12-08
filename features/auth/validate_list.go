package auth

import (
	"net/http"

	"fosyx-platform/platform"
)

// validateListQuery omhult de handler van GET /api/v1/users (binnen Protect, dus 401/403 gaan voor 400):
// ongeldige limit, offset of role geeft 400 met een veldfout op dat veld (ook limit=0 en niet-numerieke waarden).
func validateListQuery(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		fields := ValidateListQuery(q)
		// Hersteld: ook een onbekende role geeft een veldfout in "fields" (niet alleen in de tekst van "error").
		if msg := ValidateRoleFilter(q.Get("role")); msg != "" {
			fields["role"] = msg
		}
		if len(fields) > 0 {
			platform.WriteValidationError(w, r, fields)
			return
		}
		next(w, r)
	}
}
