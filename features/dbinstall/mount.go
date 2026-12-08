package dbinstall

import (
	"net/http"
	"os"
	"path/filepath"
	"time"

	"fosyx-platform/features/dbclusters"
	"fosyx-platform/features/dbpct"
	"fosyx-platform/features/hosts"
	"fosyx-platform/features/operations"
	"fosyx-platform/features/ybcatalog"
	"fosyx-platform/platform"
)

// hostsConn is hosts.Conn (alias, voor leesbare signaturen in real.go).
type hostsConn = hosts.Conn

// NewRuntime bouwt de echte Runtime: opslag in de database (anders geheugen), Proxmox via hostsRT, commando's in containers via
// pct (Core op de node) of SSH (Core in eigen container), zie wireContainers.
// ProxmoxContainers krijgt geen eigen client: elke aanroep kiest de gedeelde client die Conn.SkipTLSVerify volgt.
// Releases en Versions komen uit de ingebouwde catalogus (ybcatalog); DBINSTALL_YB_URL overschrijft de standaardversie.
// De tarball staat onder DATA_DIR/dbinstall en wordt bij volgende installaties hergebruikt.
func NewRuntime(deps platform.Deps, hostsRT hosts.Runtime, getenv func(string) string) Runtime {
	var (
		jobs     Store            = NewMemStore()
		hs       hosts.Store      = hosts.NewMemStore()
		clusters dbclusters.Store = dbclusters.NewMemStore()
		ops      operations.Store = operations.NewMemStore()
	)
	if deps.DB != nil {
		jobs, hs, clusters, ops = NewSQLStore(deps.DB), hosts.NewSQLStore(deps.DB), dbclusters.NewSQLStore(deps.DB), operations.NewSQLStore(deps.DB)
	}
	dir := getenv("DATA_DIR")
	if dir == "" {
		dir = os.TempDir()
	}
	containers, runner := wireContainers(hostsRT, dir)
	return Runtime{
		Jobs: jobs, Hosts: hs, HostsRT: hostsRT, Clusters: clusters, Ops: ops,
		Containers: containers,
		Exec:       &dbpct.Executor{Runner: runner, MaxOutput: dbpct.DefaultMaxOutput},
		Fetcher:    &HTTPFetcher{Client: &http.Client{Timeout: 30 * time.Minute}, Releases: BuildReleases(getenv)},
		HTTP:       HTTPGetter{Client: &http.Client{Timeout: 10 * time.Second}},
		SQL:        PGXAdmin{},
		Sealer:     KeySealer{Key: hostsRT.Key},
		WorkDir:    filepath.Join(dir, "dbinstall"),
		Versions:   ybcatalog.Versions(),
	}
}

// Mount koppelt de endpoints met de echte Runtime en geeft de catalogus voor operations.Mount.
func Mount(mux *http.ServeMux, deps platform.Deps, hostsRT hosts.Runtime) Catalog {
	rt := NewRuntime(deps, hostsRT, os.Getenv)
	MountWith(mux, deps, rt)
	return Catalog{RT: rt}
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
