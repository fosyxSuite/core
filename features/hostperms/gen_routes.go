// Code gegenereerd door DevTeam2 uit spec.yaml. NIET MET DE HAND WIJZIGEN: pas de spec aan.

package hostperms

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
	mux.Handle("GET /api/v1/hosts/{id}/permissions", deps.Auth.Protect(h.getPermissions, "admin"))
	mux.Handle("POST /api/v1/hosts/{id}/permissions/fix", deps.Auth.Protect(h.fixPermissions, "admin"))
}

// Routes zijn alle patronen die Register koppelt. Registreer je via een eigen ServeMux, geef dan elk patroon
// hieruit door (for _, p := range Routes { mux.Handle(p, sub) }), nooit een eigen lijst: die mist nieuwe endpoints.
var Routes = []string{"GET /api/v1/hosts/{id}/permissions", "POST /api/v1/hosts/{id}/permissions/fix"}
