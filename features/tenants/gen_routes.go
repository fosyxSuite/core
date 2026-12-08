// Code gegenereerd door DevTeam2 uit spec.yaml. NIET MET DE HAND WIJZIGEN: pas de spec aan.

package tenants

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
	mux.Handle("POST /api/v1/tenants", deps.Auth.Protect(h.createTenant, "admin"))
	mux.Handle("GET /api/v1/tenants", deps.Auth.Protect(h.listTenants, "admin"))
	mux.Handle("GET /api/v1/tenants/{id}", deps.Auth.Protect(h.getTenant, "admin"))
	mux.Handle("PATCH /api/v1/tenants/{id}", deps.Auth.Protect(h.updateTenant, "admin"))
	mux.Handle("POST /api/v1/tenants/{id}/block", deps.Auth.Protect(h.blockTenant, "admin"))
	mux.Handle("POST /api/v1/tenants/{id}/unblock", deps.Auth.Protect(h.unblockTenant, "admin"))
}

// Routes zijn alle patronen die Register koppelt. Registreer je via een eigen ServeMux, geef dan elk patroon
// hieruit door (for _, p := range Routes { mux.Handle(p, sub) }), nooit een eigen lijst: die mist nieuwe endpoints.
var Routes = []string{"POST /api/v1/tenants", "GET /api/v1/tenants", "GET /api/v1/tenants/{id}", "PATCH /api/v1/tenants/{id}", "POST /api/v1/tenants/{id}/block", "POST /api/v1/tenants/{id}/unblock"}
