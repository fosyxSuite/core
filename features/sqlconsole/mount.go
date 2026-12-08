package sqlconsole

import (
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"os"
	"time"

	"fosyx-platform/features/audit"
	"fosyx-platform/features/dbclusters"
	"fosyx-platform/features/hosts"
	"fosyx-platform/platform"

	"context"
)

// Mount koppelt de console met de echte clusteropslag, geheimsleutel (HOSTS_TOKEN_KEY), pgx en audit,
// en start de opruiming van idle sessies.
func Mount(mux *http.ServeMux, deps platform.Deps, hostsRT hosts.Runtime) {
	rt := ProductionRuntime(deps, hostsRT)
	go sweepLoop(rt, deps.Now)
	MountWith(mux, deps, rt)
}

// ProductionRuntime bouwt de echte Runtime. Zonder database gebruikt hij geheugenopslag.
func ProductionRuntime(deps platform.Deps, hostsRT hosts.Runtime) Runtime {
	var cs ClusterSource = dbclusters.NewMemStore()
	var as audit.Store = audit.NewMemStore()
	if deps.DB != nil {
		cs = dbclusters.NewSQLStore(deps.DB)
		as = audit.NewSQLStore(deps.DB)
	}
	now := deps.Now
	if now == nil {
		now = time.Now
	}
	key := hostsRT.Key
	return Runtime{
		Clusters:   cs,
		OpenSecret: func(token string) (string, error) { return hosts.DecryptSecret(key, token) },
		Connector:  PGXOpener{},
		Sessions:   NewRegistry(),
		Audit: func(ctx context.Context, who platform.Principal, in audit.AuditEventInput) error {
			e := audit.BuildEvent(ctx, who, now(), in)
			return as.CreateAuditEvent(ctx, &e)
		},
		NewID: randomID,
		Idle:  ParseIdleTTL(os.Getenv("CONSOLE_IDLE_MINUTES")),
	}
}

func randomID() string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return ""
	}
	return hex.EncodeToString(b)
}

func sweepLoop(rt Runtime, now func() time.Time) {
	if now == nil {
		now = time.Now
	}
	for range time.Tick(time.Minute) {
		rt.Sessions.Sweep(now(), rt.Idle)
	}
}

// MountWith koppelt ALLE routes uit Routes achter een middleware die rt in de context zet (ook voor tests).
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
