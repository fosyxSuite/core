package gateway

import (
	"context"
	"errors"
	"fosyx-platform/platform"
	"sort"
)

// Acties: één functie per endpoint. De HTTP-laag (gen_handler.go) roept ze aan.
// Gebruik env.Store voor opslag, env.Now() voor de tijd en env.Events voor live-events.

// CreateApp — POST /api/v1/gateway/apps.
// Registreert een app bij de gateway, alleen admin (de middleware geeft anderen 403). Stappen: (1) fields =
// ValidateAppInput(req.Body); bij fouten return App{}, FieldError{Fields: fields} (400, bv. "name: ..."). (2) app :=
// NormalizeApp(req.Body). (3) err := UpdateApps(ctx, env.Deps.KV, func(apps []App) ([]App, error) { return
// AddApp(apps, app) }) (kv.go); een fout teruggeven (AddApp geeft ErrConflict bij een bestaande naam). (4) return app, nil.
// Geen SQL: de lijst staat als JSON onder Redis-sleutel gateway:apps.
// Fouten: ErrValidation, ErrConflict.
func CreateApp(ctx context.Context, env Env, who platform.Principal, req CreateAppRequest) (App, error) {
	fields := ValidateAppInput(req.Body)
	if len(fields) > 0 {
		return App{}, FieldError{Fields: fields}
	}
	app := NormalizeApp(req.Body)
	err := UpdateApps(ctx, env.Deps.KV, func(apps []App) ([]App, error) {
		return AddApp(apps, app)
	})
	if err != nil {
		return App{}, err
	}
	return app, nil
}

// ListApps — GET /api/v1/gateway/apps.
// Geeft alle geregistreerde apps gesorteerd op naam, alleen admin. apps, err := LoadApps(ctx, env.Deps.KV) (kv.go);
// fout teruggeven; return apps (nooit nil: LoadApps geeft een lege, niet-nil slice).
func ListApps(ctx context.Context, env Env, who platform.Principal, req ListAppsRequest) ([]App, error) {
	if env.Deps.KV == nil {
		return nil, errors.New("gateway: geen Redis/KV geconfigureerd")
	}
	apps, err := LoadApps(ctx, env.Deps.KV)
	if err != nil {
		return nil, err
	}
	if apps == nil {
		apps = []App{}
	}
	sort.SliceStable(apps, func(i, j int) bool { return apps[i].Name < apps[j].Name })
	return apps, nil
}

// DeleteApp — DELETE /api/v1/gateway/apps/{name}.
// Verwijdert de app met die naam, alleen admin. Gebruik UpdateApps(ctx, env.Deps.KV, func(apps []App) ([]App, error) {
// rest, found := RemoveApp(apps, req.Name); if !found { return nil, ErrNotFound }; return rest, nil }). Fout teruggeven.
// Fouten: ErrNotFound.
func DeleteApp(ctx context.Context, env Env, who platform.Principal, req DeleteAppRequest) error {
	return UpdateApps(ctx, env.Deps.KV, func(apps []App) ([]App, error) {
		rest, found := RemoveApp(apps, req.Name)
		if !found {
			return nil, ErrNotFound
		}
		return rest, nil
	})
}
