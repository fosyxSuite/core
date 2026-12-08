package installs

import (
	"bytes"
	"context"
	"net/http"
	"os"

	"fosyx-platform/features/hosts"
	"fosyx-platform/features/modules"
	"fosyx-platform/platform"
)

// mvpNotReadyBody is het vaste 409-antwoord voor een module zonder klaar MVP.
const mvpNotReadyBody = `{"error":"mvp_not_ready","message":"Het MVP van deze module is nog niet klaar; installeren is nog niet mogelijk."}` + "\n"

// NewStore kiest de opslag: SQL als deps.DB gezet is, anders een nieuwe geheugenopslag.
func NewStore(deps platform.Deps) Store {
	if deps.DB != nil {
		return NewSQLStore(deps.DB)
	}
	return NewMemStore()
}

// NewRuntime bouwt de echte Runtime. De provisioner kiest per host de gedeelde client (hosts.ClientFor), die
// Conn.SkipTLSVerify (Host.SelfSigned) volgt.
func NewRuntime(deps platform.Deps, hostsRT hosts.Runtime, getenv func(string) string) Runtime {
	var hs hosts.Store = hosts.NewMemStore()
	var ms modules.Store = modules.NewMemStore()
	if deps.DB != nil {
		hs, ms = hosts.NewSQLStore(deps.DB), modules.NewSQLStore(deps.DB)
	}
	return Runtime{
		Hosts: hs, HostsRT: hostsRT, Modules: ms, Prov: NewProxmoxProvisioner(nil),
		Queue: KVQueue{KV: deps.KV}, Probe: HTTPProbe(&http.Client{Timeout: ProbeTimeout}),
		Sleep: SleepCtx, Spec: SpecDefaultsFromEnv(getenv),
	}
}

// Mount koppelt de endpoints en start de werker (alleen met database en Redis; zonder database draait alleen de API).
func Mount(mux *http.ServeMux, deps platform.Deps, hostsRT hosts.Runtime) {
	store := NewStore(deps)
	rt := NewRuntime(deps, hostsRT, os.Getenv)
	MountWith(mux, deps, store, rt)
	if deps.DB != nil && deps.KV != nil {
		go Run(context.Background(), Env{Store: store, Now: deps.Now, Events: deps.Events, Deps: deps}, rt)
	}
}

// MountWith koppelt ALLE endpoints uit Routes met een opslag en runtime die de aanroeper meegeeft (zodat API en werker
// dezelfde opslag delen). Houd het gelijk aan Register in gen_routes.go. POST geeft 200 i.p.v. 202 bij een bestaande installatie.
func MountWith(mux *http.ServeMux, deps platform.Deps, store Store, rt Runtime) {
	h := handlers{env: Env{Store: store, Now: deps.Now, Events: deps.Events, Deps: deps}}
	mux.Handle("POST /api/v1/modules/{naam}/install",
		deps.Auth.Protect(withRuntime(rt, withExistingStatus(h.startInstall)), "admin"))
	mux.Handle("GET /api/v1/modules/{naam}/install",
		deps.Auth.Protect(withRuntime(rt, h.getInstall), "admin"))
}

func withRuntime(rt Runtime, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		next(w, r.WithContext(WithRuntime(r.Context(), rt)))
	}
}

// statusWriter stelt de statuscode uit tot de body bekend is: 202 wordt 200 als de body "bestaand":true bevat,
// en de 409 van ErrMVPNotReady krijgt de vaste body {"error":"mvp_not_ready","message":...}.
type statusWriter struct {
	http.ResponseWriter
	status int
	wrote  bool
}

func (w *statusWriter) WriteHeader(code int) { w.status = code }

func (w *statusWriter) Write(b []byte) (int, error) {
	if !w.wrote {
		w.wrote = true
		code := w.status
		if code == 0 {
			code = http.StatusOK
		}
		if code == http.StatusAccepted && bytes.Contains(b, []byte(`"bestaand":true`)) {
			code = http.StatusOK
		}
		w.ResponseWriter.WriteHeader(code)
		if code == http.StatusConflict && bytes.Contains(b, []byte("mvp_niet_klaar")) {
			_, err := w.ResponseWriter.Write([]byte(mvpNotReadyBody))
			return len(b), err
		}
	}
	return w.ResponseWriter.Write(b)
}

func (w *statusWriter) flush() {
	if !w.wrote && w.status != 0 {
		w.ResponseWriter.WriteHeader(w.status)
	}
}

func withExistingStatus(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		sw := &statusWriter{ResponseWriter: w}
		next(sw, r)
		sw.flush()
	}
}
