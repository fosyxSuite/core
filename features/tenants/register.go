package tenants

import (
	"net/http"

	"fosyx-platform/platform"
)

// NewStore kiest de opslag: SQL als deps.DB gezet is, anders een nieuwe geheugenopslag.
func NewStore(deps platform.Deps) Store {
	if deps.DB != nil {
		return NewSQLStore(deps.DB)
	}
	return NewMemStore()
}

// RegisterWithStore koppelt alle endpoints met een opslag van de aanroeper (zelfde instantie voor guard en endpoints).
// Houd gelijk aan Register in gen_routes.go.
func RegisterWithStore(mux *http.ServeMux, deps platform.Deps, store Store) {
	h := handlers{env: Env{Store: store, Now: deps.Now, Events: deps.Events, Deps: deps}}
	mux.Handle("POST /api/v1/tenants", deps.Auth.Protect(h.createTenant, "admin"))
	mux.Handle("GET /api/v1/tenants", deps.Auth.Protect(h.listTenants, "admin"))
	mux.Handle("GET /api/v1/tenants/{id}", deps.Auth.Protect(h.getTenant, "admin"))
	mux.Handle("PATCH /api/v1/tenants/{id}", deps.Auth.Protect(h.updateTenant, "admin"))
	mux.Handle("POST /api/v1/tenants/{id}/block", deps.Auth.Protect(h.blockTenant, "admin"))
	mux.Handle("POST /api/v1/tenants/{id}/unblock", deps.Auth.Protect(h.unblockTenant, "admin"))
}
