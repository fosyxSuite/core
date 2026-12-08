package moddb

import (
	"context"
	"errors"
	"fmt"
	"io"
	"time"
)

// Service is de database-administratie plus de beheerverbinding. Hij voldoet aan installs.ModDB.
type Service struct {
	Store Store
	Admin SQLAdmin // nil = niet geconfigureerd (MODULE_DB_ADDR ontbreekt): acties geven ErrAdminFailed
	Addr  string   // MODULE_DB_ADDR: één adres, CE kent één node
	Rand  io.Reader
	Now   func() time.Time
}

// Configured zegt of er een beheerverbinding is.
func (s Service) Configured() bool { return s.Admin != nil }

// ConfirmDatabase zet het record van module op StatusActief (na een geslaagde health-check).
func (s Service) ConfirmDatabase(ctx context.Context, module string) error {
	rec, err := s.Store.GetModuleDatabaseByModule(ctx, moduleKey(module))
	if err != nil {
		return err
	}
	rec.Status = StatusActief
	rec.UpdatedAt = s.Now()
	return s.Store.UpdateModuleDatabase(ctx, &rec)
}

// execPlan voert de stappen in volgorde uit met admin. Mislukt stap n, dan worden de Undo-opdrachten van de stappen 0..n-1
// in omgekeerde volgorde uitgevoerd (lege Undo overslaan; fouten daarvan negeren; gebruik context.WithoutCancel met een
// time-out van 30 s). De mislukte stap zelf wordt NIET teruggedraaid (er is niets van gemaakt; een bestaand object blijft
// dus staan). Fout van Exec die ErrObjectExists is (errors.Is): return ErrDatabaseExists; elke andere fout:
// fmt.Errorf("%w: %v", ErrAdminFailed, err). Neem de SQL-tekst nooit op in een fout of log (wachtwoord).
func execPlan(ctx context.Context, admin SQLAdmin, steps []PlanStep) error {
	for n, step := range steps {
		err := admin.Exec(ctx, step.SQL)
		if err == nil {
			continue
		}

		undoCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 30*time.Second)
		for i := n - 1; i >= 0; i-- {
			if steps[i].Undo == "" {
				continue
			}
			_ = admin.Exec(undoCtx, steps[i].Undo)
		}
		cancel()

		if errors.Is(err, ErrObjectExists) {
			return ErrDatabaseExists
		}
		return fmt.Errorf("%w: %v", ErrAdminFailed, err)
	}
	return nil
}

// EnsureDatabase maakt (of hergebruikt) de database en rol van module en geeft de DSN terug (het wachtwoord staat alleen
// daarin). Stappen: (1) db, err := ModuleDBName(module); fout teruggeven. s.Admin == nil: ErrAdminFailed. (2) rec lezen met
// GetModuleDatabaseByModule(moduleKey(module)); ErrNotFound = nil. mode, err := DecideEnsure(rec); fout teruggeven (dan is er
// niets gewijzigd). (3) Zonder record: maak er een (Status installeren, Fresh true, RoleName = DBName = db, tijden s.Now()) en
// onthoud dat jij hem maakte; ModeReuse: zet Status op installeren en Fresh op false (update); bestaand record in
// installeren: ongewijzigd laten. (4) pw, err := GeneratePassword(s.Rand); plan = CreatePlan of (ModeReuse) ReusePlan; err =
// execPlan(ctx, s.Admin, plan). (5) Bij een fout: ModeCreate -> DeleteModuleDatabase(rec.ID) (ook als het record al
// gereserveerd was; zo kan ReleaseDatabase later nooit iets droppen dat niet van ons is); ModeReuse -> Status terug op
// StatusBewaard (update); geef daarna de fout van execPlan terug. (6) Succes: return BuildDSN(s.Addr, db, pw, db), nil.
// Een bestaande actieve database of rol wordt nooit overschreven: dan ErrDatabaseExists en geen enkele DROP.
func (s Service) EnsureDatabase(ctx context.Context, module string) (string, error) {
	db, err := ModuleDBName(module)
	if err != nil {
		return "", err
	}
	if s.Admin == nil {
		return "", ErrAdminFailed
	}

	rec, err := s.Store.GetModuleDatabaseByModule(ctx, moduleKey(module))
	exists := true
	if errors.Is(err, ErrNotFound) {
		exists = false
	} else if err != nil {
		return "", err
	}
	var recArg *ModuleDatabase
	if exists {
		recArg = &rec
	}
	mode, err := DecideEnsure(recArg)
	if err != nil {
		return "", err
	}

	now := s.Now()
	if !exists {
		rec = ModuleDatabase{
			Module:    moduleKey(module),
			DBName:    db,
			RoleName:  db,
			Status:    StatusInstalleren,
			Fresh:     true,
			CreatedAt: now,
			UpdatedAt: now,
		}
		if err := s.Store.CreateModuleDatabase(ctx, &rec); err != nil {
			return "", err
		}
	} else if mode == ModeReuse {
		rec.Status = StatusInstalleren
		rec.Fresh = false
		rec.UpdatedAt = now
		if err := s.Store.UpdateModuleDatabase(ctx, &rec); err != nil {
			return "", err
		}
	}

	fail := func(err error) (string, error) {
		if mode == ModeCreate {
			_ = s.Store.DeleteModuleDatabase(ctx, rec.ID)
		} else {
			rec.Status = StatusBewaard
			rec.UpdatedAt = s.Now()
			_ = s.Store.UpdateModuleDatabase(ctx, &rec)
		}
		return "", err
	}

	pw, err := GeneratePassword(s.Rand)
	if err != nil {
		return fail(err)
	}

	var plan []PlanStep
	if mode == ModeReuse {
		plan = ReusePlan(db, db, pw)
	} else {
		plan = CreatePlan(db, db, pw)
	}
	if err := execPlan(ctx, s.Admin, plan); err != nil {
		return fail(err)
	}

	return BuildDSN(s.Addr, db, pw, db), nil
}

// ReleaseDatabase geeft de database van module vrij. Geen record: return nil (niets te doen). s.Admin == nil: ErrAdminFailed.
// Record met Status installeren én Fresh: de database is nooit bevestigd, dus RemoveDatabase (drop + record weg). Anders:
// execPlan(ReleasePlan(rec.RoleName)) (rol ingetrokken, gegevens blijven), Status StatusBewaard, UpdatedAt, update.
// Al bewaard: opnieuw uitvoeren is veilig (idempotent).
func (s Service) ReleaseDatabase(ctx context.Context, module string) error {
	rec, err := s.Store.GetModuleDatabaseByModule(ctx, moduleKey(module))
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return nil
		}
		return err
	}
	if s.Admin == nil {
		return ErrAdminFailed
	}
	if rec.Status == StatusInstalleren && rec.Fresh {
		return s.RemoveDatabase(ctx, module)
	}
	if err := execPlan(ctx, s.Admin, ReleasePlan(rec.RoleName)); err != nil {
		return err
	}
	rec.Status = StatusBewaard
	rec.UpdatedAt = s.Now()
	return s.Store.UpdateModuleDatabase(ctx, &rec)
}

// RemoveDatabase verwijdert database en rol definitief: execPlan(RemovePlan(rec.DBName, rec.RoleName)) en daarna
// DeleteModuleDatabase(rec.ID). Geen record: return nil. s.Admin == nil: ErrAdminFailed. Mislukt de SQL, laat het record dan staan.
func (s Service) RemoveDatabase(ctx context.Context, module string) error {
	rec, err := s.Store.GetModuleDatabaseByModule(ctx, moduleKey(module))
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return nil
		}
		return err
	}
	if s.Admin == nil {
		return ErrAdminFailed
	}
	if err := execPlan(ctx, s.Admin, RemovePlan(rec.DBName, rec.RoleName)); err != nil {
		return err
	}
	return s.Store.DeleteModuleDatabase(ctx, rec.ID)
}
