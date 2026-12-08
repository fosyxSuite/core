package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"time"

	"fosyx-platform/features/testenv"
)

// runState is wat de stappen onderling delen.
type runState struct {
	d      Deps
	s      Session
	cfg    testenv.Config
	out    io.Writer
	sec    *Secrets
	hostID int64
	opID   string
}

// cleanupTimeout is de ruimte voor opruimen, ook als de run zelf is onderbroken.
const cleanupTimeout = 10 * time.Minute

// cleanup ruimt alles op wat de test maakt (cluster, containers dt-accept-*, host HostName, eigen token).
// Gaat altijd door na een fout en draait los van een geannuleerde ctx. Geeft true als alles lukte.
func (rs *runState) cleanup(ctx context.Context) bool {
	cctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), cleanupTimeout)
	defer cancel()
	ok := report(rs.out, "Cluster verwijderen", rs.s.RemoveAcceptClusters(cctx, rs.opID))
	pve, err := PVELogin(cctx, rs.d, rs.cfg)
	pveOK := report(rs.out, "Proxmox aanmelden", err)
	ok = ok && pveOK
	if pveOK {
		ok = report(rs.out, "Containers opruimen", SweepContainers(cctx, pve)) && ok
	}
	ok = report(rs.out, "Host verwijderen", rs.s.RemoveHostsNamed(cctx, HostName)) && ok
	if pveOK {
		ok = report(rs.out, "Token verwijderen", pve.DeleteToken(cctx)) && ok
	}
	return ok
}

// link koppelt de host met het eigen token en controleert online en rechten.
func (rs *runState) link(ctx context.Context) bool {
	tp, trusted, err := rs.s.TokenSetup(ctx, rs.cfg)
	rs.sec.Add(tp.Secret)
	if !report(rs.out, "Token automatisch aanmaken", err) {
		return false
	}
	if trusted {
		report(rs.out, "Certificaat vertrouwen", nil)
	}
	node, err := rs.s.Check(ctx, rs.cfg, tp, trusted)
	if !report(rs.out, "Verbinding testen", err) {
		return false
	}
	rs.hostID, err = rs.s.Save(ctx, rs.cfg, tp, node, trusted)
	if !report(rs.out, "Opslaan", err) {
		return false
	}
	return report(rs.out, "Host online", rs.s.HostOnline(ctx, rs.hostID)) &&
		report(rs.out, "Rechten", rs.s.Permissions(ctx, rs.hostID))
}

// install start de database-installatie en wacht tot de operatie klaar is.
func (rs *runState) install(ctx context.Context) bool {
	var err error
	rs.opID, _, err = rs.s.StartInstall(ctx, rs.hostID)
	if !report(rs.out, "Database installeren starten", err) {
		return false
	}
	return report(rs.out, "Database installeren", rs.s.WaitOperation(ctx, rs.opID))
}

// Run is het hele commando; geeft de exitcode.
func Run(ctx context.Context, d Deps, out io.Writer) int {
	data, err := d.ReadFile(testenv.AppEnvPath)
	if err != nil {
		data = nil
	}
	cfg, err := testenv.Load(d.Getenv, string(data))
	if errors.Is(err, testenv.ErrNotConfigured) {
		fmt.Fprintln(out, "testomgeving niet ingericht (overgeslagen)")
		return 0
	}
	sec := &Secrets{}
	sec.Add(cfg.Password)
	w := &redactWriter{W: out, S: sec}
	if err != nil {
		fmt.Fprintf(w, "FOUT Configuratie: %v\n", err)
		return 1
	}
	user, pw, ok := FindAdminAccount(d.Getenv("TEST_ACCOUNTS"))
	sec.Add(pw)
	if !ok {
		report(w, "Inloggen", errors.New("geen admin-account in TEST_ACCOUNTS"))
		return 1
	}
	d = d.withDefaults()
	s, err := Login(ctx, d, user, pw)
	if !report(w, "Inloggen", err) {
		return 1
	}
	rs := &runState{d: d, s: s, cfg: cfg, out: w, sec: sec}
	good := rs.cleanup(ctx) && rs.link(ctx) && rs.install(ctx)
	cleaned := rs.cleanup(ctx)
	if good && cleaned {
		return 0
	}
	return 1
}
