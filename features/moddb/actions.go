package moddb

import (
	"context"
	"errors"
	"fmt"
	"fosyx-platform/platform"
)

// Acties: één functie per endpoint. De HTTP-laag (gen_handler.go) roept ze aan.
// Gebruik env.Store voor opslag, env.Now() voor de tijd en env.Events voor live-events.

// ReserveDatabase — POST /api/v1/modules/{naam}/database.
// Reserveert de database-administratie voor module {naam}; er wordt hier GEEN SQL uitgevoerd en er komt GEEN
// wachtwoord in het antwoord. Stappen: (1) key := moduleKey(req.Naam); db, err := ModuleDBName(req.Naam); fout
// teruggeven (ErrInvalidModule). (2) rec, err := env.Store.GetModuleDatabaseByModule(ctx, key); ErrNotFound is
// "geen record", een andere fout teruggeven. (3) Geen record: maak ModuleDatabase{Module: key, DBName: db,
// RoleName: db, Status: StatusInstalleren, Fresh: true, CreatedAt/UpdatedAt: env.Now()} met CreateModuleDatabase en
// geef ToView terug. (4) Status StatusInstalleren: geef het bestaande record ongewijzigd als view terug
// (idempotent). (5) Status StatusBewaard: zet Status op StatusInstalleren en Fresh op false, UpdatedAt, update,
// geef view. (6) Status StatusActief: ErrDatabaseExists.
// Fouten: ErrInvalidModule, ErrDatabaseExists.
func ReserveDatabase(ctx context.Context, env Env, who platform.Principal, req ReserveDatabaseRequest) (DatabaseView, error) {
	key := moduleKey(req.Naam)
	db, err := ModuleDBName(req.Naam)
	if err != nil {
		return DatabaseView{}, ErrInvalidModule
	}

	rec, err := env.Store.GetModuleDatabaseByModule(ctx, key)
	if err != nil {
		if !errors.Is(err, ErrNotFound) {
			return DatabaseView{}, fmt.Errorf("moddb: ophalen record: %w", err)
		}
		now := env.Now()
		nieuw := ModuleDatabase{
			Module:    key,
			DBName:    db,
			RoleName:  db,
			Status:    StatusInstalleren,
			Fresh:     true,
			CreatedAt: now,
			UpdatedAt: now,
		}
		if err := env.Store.CreateModuleDatabase(ctx, &nieuw); err != nil {
			return DatabaseView{}, fmt.Errorf("moddb: aanmaken record: %w", err)
		}
		return ToView(nieuw), nil
	}

	switch rec.Status {
	case StatusInstalleren:
		return ToView(rec), nil
	case StatusBewaard:
		rec.Status = StatusInstalleren
		rec.Fresh = false
		rec.UpdatedAt = env.Now()
		if err := env.Store.UpdateModuleDatabase(ctx, &rec); err != nil {
			return DatabaseView{}, fmt.Errorf("moddb: bijwerken record: %w", err)
		}
		return ToView(rec), nil
	default:
		return DatabaseView{}, ErrDatabaseExists
	}
}

// RemoveModuleDatabase — DELETE /api/v1/modules/{naam}/database.
// Bewaart of verwijdert de database van module {naam}, alleen met bevestig=true. Stappen: (1) action, err :=
// ParseAction(req.Actie); fout teruggeven (ErrInvalidAction). (2) !req.Bevestig: return ErrNotConfirmed (er
// gebeurt niets). (3) _, err = ModuleDBName(req.Naam); fout teruggeven. (4) _, err =
// env.Store.GetModuleDatabaseByModule(ctx, moduleKey(req.Naam)); ErrNotFound en andere fouten teruggeven. (5) rt :=
// needRuntime(ctx); svc := rt.Service(env). (6) action == ActionDelete: return svc.RemoveDatabase(ctx, req.Naam);
// anders return svc.ReleaseDatabase(ctx, req.Naam). Het wachtwoord komt nooit in een antwoord of log.
// Fouten: ErrInvalidModule, ErrInvalidAction, ErrNotConfirmed, ErrNotFound, ErrAdminFailed.
func RemoveModuleDatabase(ctx context.Context, env Env, who platform.Principal, req RemoveModuleDatabaseRequest) error {
	action, err := ParseAction(req.Actie)
	if err != nil {
		return err
	}
	if !req.Bevestig {
		return ErrNotConfirmed
	}
	if _, err = ModuleDBName(req.Naam); err != nil {
		return err
	}
	if _, err = env.Store.GetModuleDatabaseByModule(ctx, moduleKey(req.Naam)); err != nil {
		return err
	}
	rt := needRuntime(ctx)
	svc := rt.Service(env)
	if action == ActionDelete {
		return svc.RemoveDatabase(ctx, req.Naam)
	}
	return svc.ReleaseDatabase(ctx, req.Naam)
}
