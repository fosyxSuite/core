package installs

import (
	"context"
	"fosyx-platform/features/modules"
	"fosyx-platform/platform"
	"strings"
)

// Acties: één functie per endpoint. De HTTP-laag (gen_handler.go) roept ze aan.
// Gebruik env.Store voor opslag, env.Now() voor de tijd en env.Events voor live-events.

// StartInstall — POST /api/v1/modules/{naam}/install.
// Start een installatie van module {naam} als achtergrondtaak, alleen admin (zie spec.yaml voor de stappen).
// Fouten: ErrValidation, ErrModuleUnknown, ErrMVPNotReady, ErrVersionUnknown, ErrHostUnknown, ErrQueueDown.
func StartInstall(ctx context.Context, env Env, who platform.Principal, req StartInstallRequest) (InstallStarted, error) {
	rt, err := needRuntime(ctx)
	if err != nil {
		return InstallStarted{}, err
	}

	fields := ValidateInstallInput(req.Body)
	if len(fields) > 0 {
		return InstallStarted{}, FieldError{Fields: fields}
	}

	entry, ok := modules.FindModule(modules.CurrentCatalog(), req.Naam)
	if !ok {
		return InstallStarted{}, ErrModuleUnknown
	}
	// Hersteld: de spec eist dat een module zonder klaar MVP geweigerd wordt (409), vóór de versiecontrole.
	if !entry.MVPKlaar {
		return InstallStarted{}, ErrMVPNotReady
	}
	if strings.TrimSpace(req.Body.Versie) != entry.Versie {
		return InstallStarted{}, ErrVersionUnknown
	}

	hs, err := rt.Hosts.ListHost(ctx, 100, 0)
	if err != nil {
		return InstallStarted{}, err
	}
	host, ok := ResolveHost(hs, string(req.Body.Host))
	if !ok {
		return InstallStarted{}, ErrHostUnknown
	}

	startMu.Lock()
	defer startMu.Unlock()

	list, err := env.Store.ListInstallationsByModule(ctx, entry.Naam)
	if err != nil {
		return InstallStarted{}, err
	}
	if act, ok := FindActive(list, host.ID); ok {
		return InstallStarted{ID: act.ID, Status: act.Status, Bestaand: true}, nil
	}

	now := env.Now()
	inst := Installation{
		Module:    entry.Naam,
		Version:   entry.Versie,
		HostID:    host.ID,
		Status:    StatusWacht,
		CreatedAt: now,
		UpdatedAt: now,
		LogJSON: AppendLog("", LogLine{
			Tijd:   now,
			Niveau: LevelInfo,
			Tekst:  "Installatie staat in de wachtrij",
		}),
	}
	if err := env.Store.CreateInstallation(ctx, &inst); err != nil {
		return InstallStarted{}, err
	}

	if err := rt.Queue.Push(ctx, inst.ID); err != nil {
		inst.Status = StatusMislukt
		inst.UpdatedAt = now
		inst.LogJSON = AppendLog(inst.LogJSON, LogLine{
			Tijd:   now,
			Niveau: LevelError,
			Tekst:  "Wachtrij niet beschikbaar: " + err.Error(),
		})
		_ = env.Store.UpdateInstallation(ctx, &inst)
		return InstallStarted{}, ErrQueueDown
	}

	return InstallStarted{ID: inst.ID, Status: StatusWacht}, nil
}

// GetInstall — GET /api/v1/modules/{naam}/install.
// Geeft status, voortgang, huidige stap en log van een installatie van module {naam}, alleen admin. Zonder query id de
// nieuwste, met id die ene.
// Fouten: ErrModuleUnknown, ErrNotFound.
func GetInstall(ctx context.Context, env Env, who platform.Principal, req GetInstallRequest) (*InstallView, error) {
	entry, ok := modules.FindModule(modules.CurrentCatalog(), req.Naam)
	if !ok {
		return nil, ErrModuleUnknown
	}
	list, err := env.Store.ListInstallationsByModule(ctx, entry.Naam)
	if err != nil {
		return nil, err
	}
	inst, ok := LatestInstallation(list, int64(req.ID))
	if !ok {
		if req.ID > 0 {
			return nil, ErrNotFound
		}
		return nil, nil
	}
	v := ToView(inst)
	return &v, nil
}
