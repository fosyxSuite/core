// Code gegenereerd door DevTeam2 uit spec.yaml. NIET MET DE HAND WIJZIGEN: pas de spec aan.

package hosts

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
	mux.Handle("POST /api/v1/hosts", deps.Auth.Protect(h.createHost, "admin"))
	mux.Handle("POST /api/v1/hosts/check", deps.Auth.Protect(h.checkHostConnection, "admin"))
	mux.Handle("GET /api/v1/hosts", deps.Auth.Protect(h.listHosts, "admin"))
	mux.Handle("GET /api/v1/hosts/overview", deps.Auth.Protect(h.getHostOverview, "admin"))
	mux.Handle("GET /api/v1/hosts/{id}", deps.Auth.Protect(h.getHost, "admin"))
	mux.Handle("GET /api/v1/hosts/{id}/history", deps.Auth.Protect(h.getHostHistory, "admin"))
	mux.Handle("DELETE /api/v1/hosts/{id}", deps.Auth.Protect(h.deleteHost, "admin"))
	mux.Handle("GET /api/v1/hosts/{id}/containers", deps.Auth.Protect(h.listContainers, "admin"))
	mux.Handle("GET /api/v1/hosts/{id}/templates", deps.Auth.Protect(h.listTemplates, "admin"))
	mux.Handle("POST /api/v1/hosts/{id}/templates/download", deps.Auth.Protect(h.downloadTemplate, "admin"))
}

// Routes zijn alle patronen die Register koppelt. Registreer je via een eigen ServeMux, geef dan elk patroon
// hieruit door (for _, p := range Routes { mux.Handle(p, sub) }), nooit een eigen lijst: die mist nieuwe endpoints.
var Routes = []string{"POST /api/v1/hosts", "POST /api/v1/hosts/check", "GET /api/v1/hosts", "GET /api/v1/hosts/overview", "GET /api/v1/hosts/{id}", "GET /api/v1/hosts/{id}/history", "DELETE /api/v1/hosts/{id}", "GET /api/v1/hosts/{id}/containers", "GET /api/v1/hosts/{id}/templates", "POST /api/v1/hosts/{id}/templates/download"}
