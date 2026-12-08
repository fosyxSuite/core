package dbpct

import (
	"log"
	"net/http"

	"fosyx-platform/features/hosts"
	"fosyx-platform/platform"
)

// Mount koppelt het exec-endpoint met de echte uitvoerder (lokale pct) en de Proxmox-koppeling hostsRT van de hosts-feature.
func Mount(mux *http.ServeMux, deps platform.Deps, hostsRT hosts.Runtime) {
	var hs hosts.Store = hosts.NewMemStore()
	if deps.DB != nil {
		hs = hosts.NewSQLStore(deps.DB)
	}
	ex := &Executor{Runner: SystemRunner{}, MaxOutput: DefaultMaxOutput, Log: func(line string) { log.Print("dbpct: ", line) }}
	MountWith(mux, deps, Runtime{Hosts: hs, HostsRT: hostsRT, Exec: ex})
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
