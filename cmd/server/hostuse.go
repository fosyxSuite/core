package main

import (
	"context"
	"sort"

	"fosyx-platform/features/dbclusters"
	"fosyx-platform/features/installs"
	"fosyx-platform/platform"
)

// hostsInUse geeft de hook voor hosts.Runtime.InUse: de namen van de applicaties die op een host draaien of staan.
func hostsInUse(deps platform.Deps) func(ctx context.Context, hostID int64) ([]string, error) {
	return func(ctx context.Context, hostID int64) ([]string, error) {
		return hostApps(ctx, deps, hostID)
	}
}

// hostApps geeft de namen van de applicaties op host hostID, gesorteerd en zonder dubbelen:
//   - modules: installaties van deze host met status wacht, bezig of klaar (niet mislukt), naam "module <naam>".
//   - databaseclusters: clusters met een installatiejob op deze host (db_install_jobs.host_id), behalve
//     clusters met status DELETING; naam "databasecluster <clusternaam>".
//
// Hersteld: db_nodes heeft geen host-id; de koppeling cluster -> host staat in db_install_jobs.
// Zonder deps.DB: nil, nil. Een fout van de opslag wordt teruggegeven.
func hostApps(ctx context.Context, deps platform.Deps, hostID int64) ([]string, error) {
	if deps.DB == nil {
		return nil, nil
	}
	var mods []string
	err := deps.DB.SelectContext(ctx, &mods,
		`SELECT module FROM installations WHERE host_id = $1 AND status IN ($2, $3, $4)`,
		hostID, installs.StatusWacht, installs.StatusBezig, installs.StatusKlaar)
	if err != nil {
		return nil, err
	}
	var clusters []string
	err = deps.DB.SelectContext(ctx, &clusters,
		`SELECT DISTINCT c.name FROM db_clusters c JOIN db_install_jobs j ON j.cluster_id = c.id
		 WHERE j.host_id = $1 AND c.status <> $2`,
		hostID, dbclusters.StatusDeleting)
	if err != nil {
		return nil, err
	}
	seen := map[string]bool{}
	var out []string
	add := func(name string) {
		if !seen[name] {
			seen[name] = true
			out = append(out, name)
		}
	}
	for _, m := range mods {
		add("module " + m)
	}
	for _, c := range clusters {
		add("databasecluster " + c)
	}
	sort.Strings(out)
	return out, nil
}
