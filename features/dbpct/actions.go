package dbpct

import (
	"context"
	"errors"
	"fosyx-platform/features/hosts"
	"fosyx-platform/platform"
	"log"
)

// Acties: één functie per endpoint. De HTTP-laag (gen_handler.go) roept ze aan.
// Gebruik env.Store voor opslag, env.Now() voor de tijd en env.Events voor live-events.

// ExecCommand — POST /api/v1/hosts/{id}/containers/{vmid}/exec.
// Voert één toegestaan commando uit in LXC-container {vmid} van host {id}, alleen admin. Stappen: (1) rt, err :=
// needRuntime(ctx) (runtime.go); fout teruggeven. (2) vmid, err := ParseVMID(req.VMID); fout teruggeven (ErrInvalidVMID, 400).
// (3) cmd := Command{Sub: SubExec, VMID: vmid, Program: req.Body.Program, Args: req.Body.Args}; _, err = BuildArgv(cmd); fout
// ongewijzigd teruggeven (ErrNotAllowed, ErrShellMeta of ErrInvalidArg, allemaal 400): er is dan niets naar Proxmox gestuurd.
// (4) h, err := rt.Hosts.GetHost(ctx, req.ID); fout teruggeven (ErrNotFound, 404). (5) conn, err := hosts.ConnFor(rt.HostsRT, h)
// (import "fosyx-platform/features/hosts"); is errors.Is(err, hosts.ErrNoKey) dan return ExecResult{}, ErrNoKey, andere fouten
// teruggeven. (6) cctx, cancel := context.WithTimeout(ctx, hosts.CheckTimeout); defer cancel(); err =
// rt.HostsRT.Adapter.Check(cctx, conn); elke fout (ook een ongeldig token) geeft ErrHostUnreachable (502) en er wordt NIET
// uitgevoerd. (7) ectx, cancel2 := context.WithTimeout(ctx, ExecTimeout); defer cancel2(); res, err := rt.Exec.Do(ectx, conn, cmd);
// bij een fout log.Printf("dbpct: uitvoeren mislukt: %v", err) (de tekst is al gemaskeerd) en return ExecResult{}, ErrExecFailed.
// (8) return ExecResult{ExitCode: res.ExitCode, Output: res.Output, Truncated: res.Truncated}, nil. Een exitcode ongelijk aan 0
// is GEEN fout. Het token en andere geheimen komen nooit in een antwoord of log.
// Fouten: ErrNotAllowed, ErrShellMeta, ErrInvalidVMID, ErrInvalidArg, ErrNotFound, ErrNoKey, ErrHostUnreachable, ErrExecFailed.
func ExecCommand(ctx context.Context, env Env, who platform.Principal, req ExecCommandRequest) (ExecResult, error) {
	rt, err := needRuntime(ctx)
	if err != nil {
		return ExecResult{}, err
	}
	vmid, err := ParseVMID(req.Vmid)
	if err != nil {
		return ExecResult{}, err
	}
	cmd := Command{Sub: SubExec, VMID: vmid, Program: req.Body.Program, Args: req.Body.Args}
	if _, err = BuildArgv(cmd); err != nil {
		return ExecResult{}, err
	}
	h, err := rt.Hosts.GetHost(ctx, req.ID)
	if err != nil {
		return ExecResult{}, err
	}
	conn, err := hosts.ConnFor(rt.HostsRT, h)
	if err != nil {
		if errors.Is(err, hosts.ErrNoKey) {
			return ExecResult{}, ErrNoKey
		}
		return ExecResult{}, err
	}
	cctx, cancel := context.WithTimeout(ctx, hosts.CheckTimeout)
	defer cancel()
	if err = rt.HostsRT.Adapter.Check(cctx, conn); err != nil {
		return ExecResult{}, ErrHostUnreachable
	}
	ectx, cancel2 := context.WithTimeout(ctx, ExecTimeout)
	defer cancel2()
	res, err := rt.Exec.Do(ectx, conn, cmd)
	if err != nil {
		log.Printf("dbpct: uitvoeren mislukt: %v", err)
		return ExecResult{}, ErrExecFailed
	}
	return ExecResult{ExitCode: res.ExitCode, Output: res.Output, Truncated: res.Truncated}, nil
}
