// Code gegenereerd door DevTeam2 uit spec.yaml. NIET MET DE HAND WIJZIGEN: pas de spec aan.

package license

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
	mux.Handle("POST /api/v1/licenses", deps.Auth.Protect(h.issueLicense, "admin"))
	mux.Handle("GET /api/v1/licenses", deps.Auth.Protect(h.listLicenses, "admin"))
	mux.Handle("GET /api/v1/licenses/{id}", deps.Auth.Protect(h.getLicense, "admin"))
	mux.Handle("POST /api/v1/licenses/{id}/revoke", deps.Auth.Protect(h.revokeLicense, "admin"))
}

// Routes zijn alle patronen die Register koppelt. Registreer je via een eigen ServeMux, geef dan elk patroon
// hieruit door (for _, p := range Routes { mux.Handle(p, sub) }), nooit een eigen lijst: die mist nieuwe endpoints.
var Routes = []string{"POST /api/v1/licenses", "GET /api/v1/licenses", "GET /api/v1/licenses/{id}", "POST /api/v1/licenses/{id}/revoke"}
