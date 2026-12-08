// Code gegenereerd door DevTeam2 uit spec.yaml. NIET MET DE HAND WIJZIGEN: pas de spec aan.

package auth

import (
	"fosyx-platform/platform"
	"net/http"
)

// Register koppelt de endpoints van deze feature aan mux.
func Register(mux *http.ServeMux, deps platform.Deps) {
	var store Store = NewMemStore()
	if deps.DB != nil {
		store = NewSQLStore(deps.DB)
	}
	h := handlers{env: Env{Store: store, Now: deps.Now, Events: deps.Events, Deps: deps}}
	mux.HandleFunc("POST /api/v1/auth/login", h.login)
	mux.Handle("GET /api/v1/auth/me", deps.Auth.Protect(h.me))
	mux.Handle("POST /api/v1/auth/logout", deps.Auth.Protect(h.logout))
	mux.Handle("POST /api/v1/auth/password", deps.Auth.Protect(h.changePassword))
	mux.Handle("GET /api/v1/users", deps.Auth.Protect(h.listUsers, "admin"))
	mux.Handle("POST /api/v1/users", deps.Auth.Protect(h.createUser, "admin"))
	mux.Handle("GET /api/v1/users/{id}", deps.Auth.Protect(h.getUser, "admin"))
	mux.Handle("PATCH /api/v1/users/{id}", deps.Auth.Protect(h.updateUser, "admin"))
	mux.Handle("DELETE /api/v1/users/{id}", deps.Auth.Protect(h.deleteUser, "admin"))
	mux.Handle("POST /api/v1/users/{id}/api-keys", deps.Auth.Protect(h.createApiKey, "admin"))
	mux.Handle("GET /api/v1/users/{id}/api-keys", deps.Auth.Protect(h.listApiKeys, "admin"))
	mux.Handle("DELETE /api/v1/users/{id}/api-keys/{keyId}", deps.Auth.Protect(h.revokeApiKey, "admin"))
}

// Routes zijn alle patronen die Register koppelt. Registreer je via een eigen ServeMux, geef dan elk patroon
// hieruit door (for _, p := range Routes { mux.Handle(p, sub) }), nooit een eigen lijst: die mist nieuwe endpoints.
var Routes = []string{"POST /api/v1/auth/login", "GET /api/v1/auth/me", "POST /api/v1/auth/logout", "POST /api/v1/auth/password", "GET /api/v1/users", "POST /api/v1/users", "GET /api/v1/users/{id}", "PATCH /api/v1/users/{id}", "DELETE /api/v1/users/{id}", "POST /api/v1/users/{id}/api-keys", "GET /api/v1/users/{id}/api-keys", "DELETE /api/v1/users/{id}/api-keys/{keyId}"}
