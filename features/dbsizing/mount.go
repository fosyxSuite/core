package dbsizing

import (
	"net/http"

	"fosyx-platform/features/hosts"
	"fosyx-platform/platform"
)

// Mount koppelt de sizing-endpoints met de hostopslag van Core en de Proxmox-koppeling hostsRT van de hosts-feature.
func Mount(mux *http.ServeMux, deps platform.Deps, hostsRT hosts.Runtime) {
	var hs hosts.Store = hosts.NewMemStore()
	if deps.DB != nil {
		hs = hosts.NewSQLStore(deps.DB)
	}
	MountWith(mux, deps, Runtime{Hosts: hs, HostsRT: hostsRT})
}

// MountWith koppelt ALLE routes uit Routes achter een middleware die rt in de context zet.
func MountWith(mux *http.ServeMux, deps platform.Deps, rt Runtime) {
	inner := http.NewServeMux()
	Register(inner, deps)
	h := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		inner.ServeHTTP(w, r.WithContext(WithRuntime(r.Context(), rt)))
	})
	for _, p := range Routes {
		mux.Handle(p, h)
	}
}
