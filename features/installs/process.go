package installs

import (
	"context"
	"errors"
	"fmt"
	"strconv"

	"fosyx-platform/features/hosts"
	"fosyx-platform/features/modules"
)

// record zet (als step niet leeg is) de huidige stap en de bijbehorende voortgang, voegt een logregel toe en bewaart de
// installatie. Een logregel hoort bij de huidige stap (inst.Step).
func record(ctx context.Context, env Env, inst *Installation, step, level, text string) error {
	if step != "" {
		inst.Step = step
		inst.Progress = StepProgress(step)
	}
	now := env.Now()
	inst.LogJSON = AppendLog(inst.LogJSON, LogLine{Tijd: now, Stap: inst.Step, Niveau: level, Tekst: text})
	inst.UpdatedAt = now
	return env.Store.UpdateInstallation(ctx, inst)
}

// loadConn haalt de host op en ontsleutelt het token.
func loadConn(ctx context.Context, rt Runtime, hostID int64) (hosts.Conn, error) {
	h, err := rt.Hosts.GetHost(ctx, hostID)
	if err != nil {
		return hosts.Conn{}, err
	}
	return hosts.ConnFor(rt.HostsRT, h)
}

// runSteps voert de stappen uit; de eerste fout is een *StepError (of een gewone fout bij een opslagfout).
// Met rt.ModDB: eerst de eigen database (ensureModDB), dan de container waarvan Start eerst DB_DSN in het env-bestand zet
// (envProvisioner), en na een geslaagde health-check de bevestiging (confirmModDB).
func runSteps(ctx context.Context, env Env, rt Runtime, inst *Installation, conn hosts.Conn) error {
	spec := BuildSpec(inst.Module, inst.Version, rt.Spec)
	dsn, err := ensureModDB(ctx, env, rt, inst)
	if err != nil {
		return err
	}
	if dsn != "" {
		rt.Prov = envProvisioner{Provisioner: rt.Prov, push: rt.PushEnv, dsn: dsn}
	}
	if err := provisionSteps(ctx, env, rt, inst, conn, spec); err != nil {
		return err
	}
	if err := healthStep(ctx, env, rt, inst, conn); err != nil {
		return err
	}
	return confirmModDB(ctx, env, rt, inst)
}

// Process voert installatie id uit (aangeroepen door RunOnce). Een mislukte installatie is GEEN fout van Process: ze wordt
// vastgelegd (status mislukt, log) en Process geeft nil; alleen opslagfouten worden teruggegeven. Bij een fout: eerst
// rollback (container en modulestatus), daarna releaseModDB (database vrijgeven of opruimen).
func Process(ctx context.Context, env Env, rt Runtime, id int64) error {
	inst, err := env.Store.GetInstallation(ctx, id)
	if err != nil {
		return err
	}
	if inst.Status != StatusWacht {
		return nil
	}

	inst.Status = StatusBezig
	if err := record(ctx, env, &inst, StepCreate, LevelInfo, "Installatie gestart"); err != nil {
		return err
	}

	conn, cerr := loadConn(ctx, rt, inst.HostID)
	if cerr == nil {
		err = runSteps(ctx, env, rt, &inst, conn)
	} else {
		err = &StepError{Step: StepCreate, Err: cerr}
	}

	if err == nil {
		inst.Status = StatusKlaar
		inst.Progress = 100
		return record(ctx, env, &inst, "", LevelInfo,
			"Installatie klaar: "+inst.Module+" "+inst.Version+" draait en /health antwoordt")
	}

	var se *StepError
	if !errors.As(err, &se) {
		se = &StepError{Step: inst.Step, Err: err}
	}
	inst.Step = se.Step
	if rerr := record(ctx, env, &inst, "", LevelError, se.Error()); rerr != nil {
		return rerr
	}

	rollback(ctx, env, rt, &inst, conn, cerr == nil)
	releaseModDB(ctx, env, rt, &inst)

	inst.Status = StatusMislukt
	text := "Installatie mislukt; de container is verwijderd en de modulestatus is hersteld"
	if inst.VMID > 0 {
		text = fmt.Sprintf("Installatie mislukt; container %d staat nog op de host en de modulestatus is hersteld", inst.VMID)
	}
	return record(ctx, env, &inst, "", LevelError, text)
}

// provisionSteps doet container aanmaken, installeren en starten, elk met record() vóór de stap. Het vmid dat Create
// teruggeeft wordt ook bij een fout bewaard (zodat de rollback hem kent).
func provisionSteps(ctx context.Context, env Env, rt Runtime, inst *Installation, conn hosts.Conn, spec ProvisionSpec) error {
	if err := record(ctx, env, inst, StepCreate, LevelInfo,
		"Container aanmaken op host "+strconv.FormatInt(inst.HostID, 10)+" ("+spec.Template+")"); err != nil {
		return err
	}
	vmid, err := rt.Prov.Create(ctx, conn, spec)
	if vmid > 0 {
		inst.VMID = vmid
		if rerr := record(ctx, env, inst, "", LevelInfo, "Container "+strconv.FormatInt(vmid, 10)+" aangemaakt"); rerr != nil {
			return rerr
		}
	}
	if err != nil {
		return &StepError{Step: StepCreate, Err: err}
	}

	if err := record(ctx, env, inst, StepInstall, LevelInfo, "Module installeren"); err != nil {
		return err
	}
	if err := rt.Prov.Install(ctx, conn, inst.VMID, spec); err != nil {
		return &StepError{Step: StepInstall, Err: err}
	}

	if err := record(ctx, env, inst, StepStart, LevelInfo, "Container starten"); err != nil {
		return err
	}
	if err := rt.Prov.Start(ctx, conn, inst.VMID); err != nil {
		return &StepError{Step: StepStart, Err: err}
	}
	return nil
}

// healthStep is de stap health-check: maximaal HealthAttempts pogingen, daarna de module als geïnstalleerd markeren
// (bestaat de rij al, dan blijft hij ongemoeid en is RowCreated false).
func healthStep(ctx context.Context, env Env, rt Runtime, inst *Installation, conn hosts.Conn) error {
	if err := record(ctx, env, inst, StepHealth, LevelInfo, "Health-check: maximaal 10 pogingen met 3 seconden tussenpoos"); err != nil {
		return err
	}

	check := func(ctx context.Context) error {
		addr, err := rt.Prov.Address(ctx, conn, inst.VMID)
		if err != nil {
			return err
		}
		return rt.Probe(ctx, HealthURL(addr))
	}

	onFail := func(n int, err error) {
		_ = record(ctx, env, inst, "", LevelInfo, fmt.Sprintf("Poging %d van %d mislukt: %v", n, HealthAttempts, err))
	}

	err := WaitHealthy(ctx, HealthAttempts, HealthInterval, check, rt.Sleep, onFail)
	if err != nil {
		return &StepError{Step: StepHealth, Err: err}
	}

	_, err = rt.Modules.GetInstalledModuleByName(ctx, inst.Module)
	switch {
	case err == nil:
		// De rij bestaat al: ongemoeid laten.
	case errors.Is(err, modules.ErrNotFound):
		cerr := rt.Modules.CreateInstalledModule(ctx, &modules.InstalledModule{
			Name:        inst.Module,
			Version:     inst.Version,
			InstalledAt: env.Now(),
		})
		if cerr != nil {
			return &StepError{Step: StepHealth, Err: cerr}
		}
		inst.RowCreated = true
	default:
		return &StepError{Step: StepHealth, Err: err}
	}

	return record(ctx, env, inst, "", LevelInfo, "Health-check geslaagd: /health gaf 200")
}

// rollback draait een mislukte installatie terug; het is best-effort en geeft geen fout (problemen komen in het log). ctx is
// de basis maar wordt los van annulering gemaakt (time-out RollbackTimeout). Container verwijderen (alleen met hasConn en
// VMID > 0) en, als de installatie de rij in installed_modules maakte, die rij weer verwijderen.
func rollback(ctx context.Context, env Env, rt Runtime, inst *Installation, conn hosts.Conn, hasConn bool) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), RollbackTimeout)
	defer cancel()

	if inst.VMID > 0 && hasConn {
		vmid := inst.VMID
		if err := rt.Prov.Delete(ctx, conn, vmid); err == nil {
			inst.VMID = 0
			_ = record(ctx, env, inst, "", LevelInfo, fmt.Sprintf("Container %d verwijderd", vmid))
		} else {
			_ = record(ctx, env, inst, "", LevelError, fmt.Sprintf("Container %d verwijderen mislukt: %s", vmid, err.Error()))
		}
	}

	if inst.RowCreated {
		row, err := rt.Modules.GetInstalledModuleByName(ctx, inst.Module)
		if err == nil {
			err = rt.Modules.DeleteInstalledModule(ctx, row.ID)
		}
		if err == nil || errors.Is(err, modules.ErrNotFound) {
			inst.RowCreated = false
			_ = record(ctx, env, inst, "", LevelInfo, "Modulestatus hersteld: "+inst.Module+" staat weer als niet geïnstalleerd")
		} else {
			_ = record(ctx, env, inst, "", LevelError, "Modulestatus herstellen mislukt: "+err.Error())
		}
	}
}

// RunOnce haalt het voorste id uit rt.Queue en verwerkt het met Process. Lege wachtrij: (false, nil). Fout van Pop: (false, err).
// Anders (true, fout van Process).
func RunOnce(ctx context.Context, env Env, rt Runtime) (bool, error) {
	id, ok, err := rt.Queue.Pop(ctx)
	if err != nil {
		return false, err
	}
	if !ok {
		return false, nil
	}
	return true, Process(ctx, env, rt, id)
}
