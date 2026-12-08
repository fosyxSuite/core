package installs

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"strconv"

	"fosyx-platform/features/hosts"
	"fosyx-platform/platform"
)

// ModDB is de eigen-database-dienst per module (features/moddb.Service voldoet hieraan).
type ModDB interface {
	EnsureDatabase(ctx context.Context, module string) (dsn string, err error)
	ConfirmDatabase(ctx context.Context, module string) error
	ReleaseDatabase(ctx context.Context, module string) error
}

// envProvisioner zet vlak vóór Start het env-bestand met DB_DSN in de container.
type envProvisioner struct {
	Provisioner
	push func(ctx context.Context, c hosts.Conn, vmid int64, content string) error
	dsn  string
}

// Start pusht "DB_DSN=<dsn>" en start daarna de container. Zonder push-functie of bij een fout start de container niet.
// De fout bevat nooit de DSN.
func (e envProvisioner) Start(ctx context.Context, c hosts.Conn, vmid int64) error {
	if e.push == nil {
		return errors.New("env-bestand met DB_DSN kan niet worden gezet: PushEnv ontbreekt")
	}
	if err := e.push(ctx, c, vmid, "DB_DSN="+e.dsn+"\n"); err != nil {
		return errors.New("env-bestand met DB_DSN zetten mislukt: " + err.Error())
	}
	return e.Provisioner.Start(ctx, c, vmid)
}

// ensureModDB maakt de database vóór de container. Zonder rt.ModDB: ("", nil). De DSN komt nooit in het log.
func ensureModDB(ctx context.Context, env Env, rt Runtime, inst *Installation) (string, error) {
	if rt.ModDB == nil {
		return "", nil
	}
	if err := record(ctx, env, inst, StepCreate, LevelInfo, "Eigen database en rol aanmaken voor "+inst.Module); err != nil {
		return "", err
	}
	dsn, err := rt.ModDB.EnsureDatabase(ctx, inst.Module)
	if err != nil {
		return "", &StepError{Step: StepCreate, Err: err}
	}
	return dsn, nil
}

// confirmModDB bevestigt de database na een geslaagde health-check.
func confirmModDB(ctx context.Context, env Env, rt Runtime, inst *Installation) error {
	if rt.ModDB == nil {
		return nil
	}
	if err := rt.ModDB.ConfirmDatabase(ctx, inst.Module); err != nil {
		return &StepError{Step: StepHealth, Err: err}
	}
	return record(ctx, env, inst, "", LevelInfo, "Eigen database bevestigd")
}

// releaseModDB geeft de database vrij bij een mislukte installatie (best-effort; problemen komen in het log).
func releaseModDB(ctx context.Context, env Env, rt Runtime, inst *Installation) {
	if rt.ModDB == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), RollbackTimeout)
	defer cancel()
	if err := rt.ModDB.ReleaseDatabase(ctx, inst.Module); err != nil {
		_ = record(ctx, env, inst, "", LevelError, "Database opruimen mislukt: "+err.Error())
		return
	}
	_ = record(ctx, env, inst, "", LevelInfo, "Database van de module opgeruimd")
}

// PushEnvViaPct zet content als /etc/fosyx/module.env (modus 0600, eigenaar root) in container vmid op de host van c.
// Neem het mechanisme over uit features/dbpct (buildPush en de pct-uitvoerder voor `pct push`); schrijf content eerst naar een
// tijdelijk bestand met modus 0600 en verwijder dat na afloop; maak de map /etc/fosyx aan als die ontbreekt. Geef content
// nooit door als commandoregel-argument en zet hem nooit in een fout of log (staat een wachtwoord in).
func PushEnvViaPct(ctx context.Context, c hosts.Conn, vmid int64, content string) error {
	if vmid < 100 || vmid > 999999999 {
		return errors.New("ongeldig containernummer")
	}
	id := strconv.FormatInt(vmid, 10)
	if err := runPctCmd(ctx, "exec", id, "--", "mkdir", "-p", "/etc/fosyx"); err != nil {
		return err
	}

	f, err := os.CreateTemp("", "module-env-*")
	if err != nil {
		return errors.New("tijdelijk env-bestand maken mislukt")
	}
	tmp := f.Name()
	defer os.Remove(tmp)

	if err := f.Chmod(0o600); err != nil {
		f.Close()
		return errors.New("tijdelijk env-bestand beveiligen mislukt")
	}
	if _, err := f.WriteString(content); err != nil {
		f.Close()
		return errors.New("tijdelijk env-bestand schrijven mislukt")
	}
	if err := f.Close(); err != nil {
		return errors.New("tijdelijk env-bestand sluiten mislukt")
	}

	return runPctCmd(ctx, "push", id, tmp, "/etc/fosyx/module.env", "--perms", "0600")
}

// runPctCmd start pct met args direct (geen shell). De uitvoer wordt niet in de fout opgenomen.
func runPctCmd(ctx context.Context, args ...string) error {
	cmd := exec.CommandContext(ctx, "pct", args...)
	if out, err := cmd.CombinedOutput(); err != nil {
		_ = out
		return fmt.Errorf("pct %s mislukt: %w", args[0], err)
	}
	return nil
}

// MountWithModDB is Mount met een eigen-database-dienst: de werker maakt de database vóór de container, geeft DB_DSN door via
// het env-bestand en bevestigt na de health-check. modDB mag nil zijn (dan geen database per module).
func MountWithModDB(mux *http.ServeMux, deps platform.Deps, hostsRT hosts.Runtime, modDB ModDB) {
	store := NewStore(deps)
	rt := NewRuntime(deps, hostsRT, os.Getenv)
	rt.ModDB = modDB
	rt.PushEnv = PushEnvViaPct
	MountWith(mux, deps, store, rt)
	if deps.DB != nil && deps.KV != nil {
		go Run(context.Background(), Env{Store: store, Now: deps.Now, Events: deps.Events, Deps: deps}, rt)
	}
}
