package hosttoken

import (
	"log"
	"net/http"

	"fosyx-platform/platform"
)

// Mount koppelt het endpoint. Met PROXMOX_FAKE=1 (testmodus) is de Proxmox-client een nep in het geheugen;
// anders de echte Proxmox-beheerclient.
func Mount(mux *http.ServeMux, deps platform.Deps) {
	rt := Runtime{
		NewClient: func(s ClientSpec) AdminClient { return NewProxmoxClient(s) },
		Log:       func(s string) { log.Print(s) },
	}
	if f, ok := fakeRuntimeFromEnv(); ok {
		f.Log = rt.Log
		rt = f
	}
	MountWith(mux, deps, rt)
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
