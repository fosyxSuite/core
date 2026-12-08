package auth

import (
	"net/http"

	"fosyx-platform/platform"
)

// NewStore kiest de opslag: SQL als deps.DB gezet is, anders een nieuwe geheugenopslag.
// Maak de opslag één keer en geef dezelfde instantie aan SeedOnStart en RegisterWithStore.
func NewStore(deps platform.Deps) Store {
	if deps.DB != nil {
		return NewSQLStore(deps.DB)
	}
	return NewMemStore()
}

// RegisterWithStore koppelt ALLE endpoints uit Routes (zie gen_routes.go) met een opslag die de aanroeper meegeeft,
// zodat de seed bij het opstarten en de endpoints dezelfde opslag gebruiken (ook zonder database).
// Dit is het pad dat cmd/server gebruikt: houd het gelijk aan Register in gen_routes.go.
// De lijst (GET /api/v1/users) valideert limit en offset extra met een veldfout (validateListQuery).
// Hersteld: de drie API-sleutel-routes (admin) ontbraken, waardoor ze 404 gaven en de routetest faalde.
func RegisterWithStore(mux *http.ServeMux, deps platform.Deps, store Store) {
	h := handlers{env: Env{Store: store, Now: deps.Now, Events: deps.Events, Deps: deps}}
	mux.HandleFunc("POST /api/v1/auth/login", h.login)
	mux.Handle("GET /api/v1/auth/me", deps.Auth.Protect(h.me))
	mux.Handle("POST /api/v1/auth/logout", deps.Auth.Protect(h.logout))
	mux.Handle("POST /api/v1/auth/password", deps.Auth.Protect(h.changePassword))
	mux.Handle("GET /api/v1/users", deps.Auth.Protect(validateListQuery(h.listUsers), "admin"))
	mux.Handle("POST /api/v1/users", deps.Auth.Protect(h.createUser, "admin"))
	mux.Handle("GET /api/v1/users/{id}", deps.Auth.Protect(h.getUser, "admin"))
	mux.Handle("PATCH /api/v1/users/{id}", deps.Auth.Protect(h.updateUser, "admin"))
	mux.Handle("DELETE /api/v1/users/{id}", deps.Auth.Protect(h.deleteUser, "admin"))
	mux.Handle("POST /api/v1/users/{id}/api-keys", deps.Auth.Protect(h.createApiKey, "admin"))
	mux.Handle("GET /api/v1/users/{id}/api-keys", deps.Auth.Protect(h.listApiKeys, "admin"))
	mux.Handle("DELETE /api/v1/users/{id}/api-keys/{keyId}", deps.Auth.Protect(h.revokeApiKey, "admin"))
}
