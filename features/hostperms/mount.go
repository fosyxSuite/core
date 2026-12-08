package hostperms

import (
	"log"
	"net/http"
	"os"
	"time"

	"fosyx-platform/features/audit"
	"fosyx-platform/features/hosts"
	"fosyx-platform/platform"
)

// Mount koppelt de endpoints met de echte Proxmox-rechtenlezer, de echte SSH-client en de Proxmox-koppeling hostsRT.
func Mount(mux *http.ServeMux, deps platform.Deps, hostsRT hosts.Runtime) {
	var hs hosts.Store = hosts.NewMemStore()
	if deps.DB != nil {
		hs = hosts.NewSQLStore(deps.DB)
	}
	MountWith(mux, deps, Runtime{
		Hosts: hs, HostsRT: hostsRT,
		Perms:  NewProxmoxPerms(os.Getenv("PROXMOX_INSECURE_TLS") == "1"),
		SSH:    SSHClient{},
		Resume: ResumeInstalls(deps),
		Audit:  auditFunc(deps),
		Log:    func(s string) { log.Print(s) },
	})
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

// auditFunc schrijft auditregels in de audit-opslag (SQL als er een database is, anders geheugen).
func auditFunc(deps platform.Deps) AuditFunc {
	var st audit.Store = audit.NewMemStore()
	if deps.DB != nil {
		st = audit.NewSQLStore(deps.DB)
	}
	return func(ctx context_, who platform.Principal, action, entity, entityID string) error {
		now := time.Now
		if deps.Now != nil {
			now = deps.Now
		}
		e := audit.BuildEvent(ctx, who, now(), audit.AuditEventInput{Action: action, Entity: entity, EntityID: entityID})
		return st.CreateAuditEvent(ctx, &e)
	}
}
