// Code gegenereerd door DevTeam2 uit spec.yaml. NIET MET DE HAND WIJZIGEN: pas de spec aan.

package sqlconsole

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
	mux.Handle("POST /api/v1/databases/sqlconsole/sessions", deps.Auth.Protect(h.openSession, "admin"))
	mux.Handle("POST /api/v1/databases/sqlconsole/sessions/{id}/query", deps.Auth.Protect(h.runQuery, "admin"))
	mux.Handle("DELETE /api/v1/databases/sqlconsole/sessions/{id}", deps.Auth.Protect(h.closeSession, "admin"))
	mux.Handle("GET /api/v1/databases/sqlconsole/history", deps.Auth.Protect(h.listHistory, "admin"))
}

// Routes zijn alle patronen die Register koppelt. Registreer je via een eigen ServeMux, geef dan elk patroon
// hieruit door (for _, p := range Routes { mux.Handle(p, sub) }), nooit een eigen lijst: die mist nieuwe endpoints.
var Routes = []string{"POST /api/v1/databases/sqlconsole/sessions", "POST /api/v1/databases/sqlconsole/sessions/{id}/query", "DELETE /api/v1/databases/sqlconsole/sessions/{id}", "GET /api/v1/databases/sqlconsole/history"}
