package dbclusters

import (
	"context"
	"log"
	"net/http"
	"os"
	"time"

	"fosyx-platform/features/hosts"
	"fosyx-platform/platform"
)

// schemaStatements zijn de indexen die de gegenereerde migratie niet kan maken (idempotent, PostgreSQL).
// Een clusternaam is uniek per tenant, hoofdletterongevoelig; een node-volgnummer is uniek per cluster.
var schemaStatements = []string{
	`CREATE UNIQUE INDEX IF NOT EXISTS uq_db_clusters_tenant_name ON "db_clusters" ("tenant_id", lower("name"))`,
	`CREATE UNIQUE INDEX IF NOT EXISTS uq_db_nodes_cluster_seq ON "db_nodes" ("cluster_id", "seq")`,
}

// EnsureSchema maakt de indexen aan. Zonder database (geheugenopslag) doet het niets.
func EnsureSchema(ctx context.Context, deps platform.Deps) error {
	if deps.DB == nil {
		return nil
	}
	for _, q := range schemaStatements {
		if _, err := deps.DB.ExecContext(ctx, q); err != nil {
			return err
		}
	}
	return nil
}

// Mount maakt (best effort) de indexen en koppelt alle endpoints met de echte Proxmox-koppeling van Core-hosts.
func Mount(mux *http.ServeMux, deps platform.Deps) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := EnsureSchema(ctx, deps); err != nil {
		log.Printf("waarschuwing: indexen van databaseclusters aanmaken mislukt: %v", err)
	}
	MountWith(mux, deps, ProductionRuntime(deps, hosts.RuntimeFromEnv(os.Getenv)))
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
