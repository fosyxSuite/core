// Code gegenereerd door DevTeam2 uit spec.yaml. NIET MET DE HAND WIJZIGEN: pas de spec aan.

package dbinstall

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
	mux.Handle("POST /api/v1/databases/clusters", deps.Auth.Protect(h.createCluster, "admin"))
	mux.Handle("POST /api/v1/databases/operations/{id}/cleanup", deps.Auth.Protect(h.cleanupOperation, "admin"))
	mux.Handle("POST /api/v1/databases/operations/{id}/keep", deps.Auth.Protect(h.keepOperation, "admin"))
}

// Routes zijn alle patronen die Register koppelt. Registreer je via een eigen ServeMux, geef dan elk patroon
// hieruit door (for _, p := range Routes { mux.Handle(p, sub) }), nooit een eigen lijst: die mist nieuwe endpoints.
var Routes = []string{"POST /api/v1/databases/clusters", "POST /api/v1/databases/operations/{id}/cleanup", "POST /api/v1/databases/operations/{id}/keep"}
