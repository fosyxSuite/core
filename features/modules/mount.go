package modules

import (
	"net/http"

	"fosyx-platform/platform"
)

// readOnlyRoutes zijn de schrijfmethodes die in deze story altijd 405 geven.
var readOnlyRoutes = []string{
	"POST /api/v1/modules", "PUT /api/v1/modules", "PATCH /api/v1/modules", "DELETE /api/v1/modules",
	"POST /api/v1/modules/{naam}", "PUT /api/v1/modules/{naam}", "PATCH /api/v1/modules/{naam}", "DELETE /api/v1/modules/{naam}",
}

func methodNotAllowed(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Allow", "GET")
	platform.WriteError(w, http.StatusMethodNotAllowed, "method not allowed")
}

// Mount koppelt de GET-endpoints (Register) en de 405-antwoorden voor schrijfmethodes (ingelogd; anders 401).
func Mount(mux *http.ServeMux, deps platform.Deps) {
	Register(mux, deps)
	for _, p := range readOnlyRoutes {
		mux.Handle(p, deps.Auth.Protect(methodNotAllowed))
	}
}
