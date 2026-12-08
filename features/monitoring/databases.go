package monitoring

import (
	"context"
	"log"

	"fosyx-platform/features/dbhealth"
)

// AttachDatabases zet op elke host de databaseclusters van tenantID met actuele cluster- en nodestatus (rt.DB). Zonder
// rt.DB of bij een fout (alleen loggen, zonder gegevens) krijgt elke host een lege, niet-nil lijst: de meting gaat door.
func AttachDatabases(ctx context.Context, rt Runtime, tenantID int64, hms []HostMonitor) []HostMonitor {
	dbs := []dbhealth.ClusterStatus{}
	if rt.DB != nil {
		got, err := rt.DB.DBClusters(ctx, tenantID)
		if err != nil {
			log.Printf("monitoring: databasestatus niet beschikbaar")
		} else if got != nil {
			dbs = got
		}
	}
	for i := range hms {
		hms[i].Databases = dbs
	}
	return hms
}
