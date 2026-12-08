package modules

import (
	"context"
	"fosyx-platform/platform"
)

// Acties: één functie per endpoint. De HTTP-laag (gen_handler.go) roept ze aan.
// Gebruik env.Store voor opslag, env.Now() voor de tijd en env.Events voor live-events.

// ListModules — GET /api/v1/modules.
// Geeft de hele catalogus met de installatiestatus. Stappen: (1) rows, err = env.Store.ListInstalledModule(ctx, 1000, 0);
// fout teruggeven. (2) installed = InstalledSet(rows) (logic.go). (3) return BuildModulePage(CurrentCatalog(), installed)
// (catalog.go). Items is nooit nil; Total = aantal modules in de catalogus.
func ListModules(ctx context.Context, env Env, who platform.Principal, req ListModulesRequest) (ModulePage, error) {
	rows, err := env.Store.ListInstalledModule(ctx, 1000, 0)
	if err != nil {
		return ModulePage{}, err
	}
	installed := InstalledSet(rows)
	return BuildModulePage(CurrentCatalog(), installed), nil
}

// GetModule — GET /api/v1/modules/{naam}.
// Geeft één module (zelfde velden als in de lijst). Stappen: (1) cat = CurrentCatalog(); entry, ok = FindModule(cat,
// req.Naam) (hoofdletterongevoelig); !ok -> return ModuleView{}, ErrNotFound. (2) rows, err =
// env.Store.ListInstalledModule(ctx, 1000, 0); fout teruggeven. (3) return BuildModuleView(cat, entry,
// InstalledSet(rows)). Een fout van BuildModuleView teruggeven.
// Fouten: ErrNotFound.
func GetModule(ctx context.Context, env Env, who platform.Principal, req GetModuleRequest) (ModuleView, error) {
	cat := CurrentCatalog()
	entry, ok := FindModule(cat, req.Naam)
	if !ok {
		return ModuleView{}, ErrNotFound
	}
	rows, err := env.Store.ListInstalledModule(ctx, 1000, 0)
	if err != nil {
		return ModuleView{}, err
	}
	return BuildModuleView(cat, entry, InstalledSet(rows))
}
