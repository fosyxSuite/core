// Code gegenereerd door DevTeam2 uit spec.yaml. NIET MET DE HAND WIJZIGEN: pas de spec aan.

package gateway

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
	mux.Handle("POST /api/v1/gateway/apps", deps.Auth.Protect(h.createApp, "admin"))
	mux.Handle("GET /api/v1/gateway/apps", deps.Auth.Protect(h.listApps, "admin"))
	mux.Handle("DELETE /api/v1/gateway/apps/{name}", deps.Auth.Protect(h.deleteApp, "admin"))
}

// Routes zijn alle patronen die Register koppelt. Registreer je via een eigen ServeMux, geef dan elk patroon
// hieruit door (for _, p := range Routes { mux.Handle(p, sub) }), nooit een eigen lijst: die mist nieuwe endpoints.
var Routes = []string{"POST /api/v1/gateway/apps", "GET /api/v1/gateway/apps", "DELETE /api/v1/gateway/apps/{name}"}
