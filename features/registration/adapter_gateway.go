package registration

import (
	"context"

	"fosyx-platform/features/gateway"
	"fosyx-platform/platform"
)

// GatewayKV is de GatewayPort op het bestaande register gateway:apps (Redis via platform.KeyValueStore).
type GatewayKV struct{ KV platform.KeyValueStore }

// Ensure voegt app toe via gateway.UpdateApps. Bestaat er al een app met die naam, dan verandert er niets en is
// created false (geen dubbele route). Anders gateway.AddApp en created true. Fouten teruggeven.
func (g GatewayKV) Ensure(ctx context.Context, app gateway.App) (bool, error) {
	var created bool
	err := gateway.UpdateApps(ctx, g.KV, func(apps []gateway.App) ([]gateway.App, error) {
		created = false
		for _, a := range apps {
			if a.Name == app.Name {
				return apps, nil
			}
		}
		newApps, err := gateway.AddApp(apps, app)
		if err != nil {
			return nil, err
		}
		created = true
		return newApps, nil
	})
	if err != nil {
		return false, err
	}
	return created, nil
}

// Remove verwijdert de app via gateway.UpdateApps en gateway.RemoveApp. Bestaat de app niet: ErrNotFound
// (en wijzig niets). Andere fouten teruggeven.
func (g GatewayKV) Remove(ctx context.Context, name string) error {
	found := false
	err := gateway.UpdateApps(ctx, g.KV, func(apps []gateway.App) ([]gateway.App, error) {
		newApps, ok := gateway.RemoveApp(apps, name)
		found = ok
		if !ok {
			return apps, nil
		}
		return newApps, nil
	})
	if err != nil {
		return err
	}
	if !found {
		return ErrNotFound
	}
	return nil
}
