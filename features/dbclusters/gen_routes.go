// Code gegenereerd door DevTeam2 uit spec.yaml. NIET MET DE HAND WIJZIGEN: pas de spec aan.

package dbclusters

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
	mux.Handle("GET /api/v1/databases/clusters", deps.Auth.Protect(h.listClusters, "admin", "user"))
	mux.Handle("GET /api/v1/databases/clusters/{id}", deps.Auth.Protect(h.getCluster, "admin", "user"))
	mux.Handle("POST /api/v1/databases/clusters/{id}/start", deps.Auth.Protect(h.startCluster, "admin"))
	mux.Handle("POST /api/v1/databases/clusters/{id}/stop", deps.Auth.Protect(h.stopCluster, "admin"))
	mux.Handle("DELETE /api/v1/databases/clusters/{id}", deps.Auth.Protect(h.deleteCluster, "admin"))
	mux.Handle("POST /api/v1/databases/clusters/{id}/nodes/{node}/start", deps.Auth.Protect(h.startNode, "admin"))
	mux.Handle("POST /api/v1/databases/clusters/{id}/nodes/{node}/stop", deps.Auth.Protect(h.stopNode, "admin"))
	mux.Handle("POST /api/v1/databases/clusters/{id}/databases", deps.Auth.Protect(h.createClusterDatabase, "admin"))
}

// Routes zijn alle patronen die Register koppelt. Registreer je via een eigen ServeMux, geef dan elk patroon
// hieruit door (for _, p := range Routes { mux.Handle(p, sub) }), nooit een eigen lijst: die mist nieuwe endpoints.
var Routes = []string{"GET /api/v1/databases/clusters", "GET /api/v1/databases/clusters/{id}", "POST /api/v1/databases/clusters/{id}/start", "POST /api/v1/databases/clusters/{id}/stop", "DELETE /api/v1/databases/clusters/{id}", "POST /api/v1/databases/clusters/{id}/nodes/{node}/start", "POST /api/v1/databases/clusters/{id}/nodes/{node}/stop", "POST /api/v1/databases/clusters/{id}/databases"}
