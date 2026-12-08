package hostperms

import (
	"context"
	"errors"
	"fosyx-platform/features/installs"
	"fosyx-platform/platform"
)

// ResumeInstalls geeft de ResumeFunc die de installaties van host hostID die op rechten wachten
// (installs.StatusWacht) weer in de wachtrij zet zodat de werker ze oppakt, zonder verdere actie van de admin.
// Geen wachtende installaties is geen fout. Opslag en wachtrij komen van de installs-feature (installs.NewStore,
// installs.KVQueue); zonder database zijn er geen wachtende installaties om te hervatten.
func ResumeInstalls(deps platform.Deps) ResumeFunc {
	return func(ctx context.Context, hostID int64) error {
		if deps.DB == nil {
			return nil
		}
		ids, err := waitingInstallIDs(ctx, deps, hostID)
		if err != nil {
			return err
		}
		store := installs.NewStore(deps)
		queue := installs.KVQueue{KV: deps.KV}
		for _, id := range ids {
			inst, err := store.GetInstallation(ctx, id)
			if errors.Is(err, installs.ErrNotFound) {
				continue
			}
			if err != nil {
				return err
			}
			if inst.HostID != hostID || inst.Status != installs.StatusWacht {
				continue
			}
			if err := queue.Push(ctx, inst.ID); err != nil {
				return err
			}
		}
		return nil
	}
}

// waitingInstallIDs zoekt de id's van de installaties van host hostID met status wacht, oplopend op id.
func waitingInstallIDs(ctx context.Context, deps platform.Deps, hostID int64) ([]int64, error) {
	ids := []int64{}
	err := deps.DB.SelectContext(ctx, &ids,
		deps.DB.Rebind("SELECT \"id\" FROM \"installations\" WHERE \"host_id\" = ? AND \"status\" = ? ORDER BY \"id\""),
		hostID, installs.StatusWacht)
	return ids, err
}
