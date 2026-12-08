// Code gegenereerd door DevTeam2 uit spec.yaml. NIET MET DE HAND WIJZIGEN: pas de spec aan.

package audit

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
	mux.Handle("POST /api/v1/audit/events", deps.Auth.Protect(h.createEvent, "admin"))
	mux.Handle("GET /api/v1/audit/events", deps.Auth.Protect(h.listEvents, "admin"))
	mux.Handle("PUT /api/v1/audit/events/{id}", deps.Auth.Protect(h.replaceEvent, "admin"))
	mux.Handle("PATCH /api/v1/audit/events/{id}", deps.Auth.Protect(h.patchEvent, "admin"))
	mux.Handle("DELETE /api/v1/audit/events/{id}", deps.Auth.Protect(h.deleteEvent, "admin"))
}

// Routes zijn alle patronen die Register koppelt. Registreer je via een eigen ServeMux, geef dan elk patroon
// hieruit door (for _, p := range Routes { mux.Handle(p, sub) }), nooit een eigen lijst: die mist nieuwe endpoints.
var Routes = []string{"POST /api/v1/audit/events", "GET /api/v1/audit/events", "PUT /api/v1/audit/events/{id}", "PATCH /api/v1/audit/events/{id}", "DELETE /api/v1/audit/events/{id}"}
