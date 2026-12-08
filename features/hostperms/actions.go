package hostperms

import (
	"context"
	"fosyx-platform/platform"
	"strconv"
	"strings"
)

// Acties: één functie per endpoint. De HTTP-laag (gen_handler.go) roept ze aan.
// Gebruik env.Store voor opslag, env.Now() voor de tijd en env.Events voor live-events.

// GetPermissions — GET /api/v1/hosts/{id}/permissions.
// Geeft de rechtenstatus van het API-token van host {id}, alleen admin. Stappen: (1) rt, h, conn, info, err :=
// loadAndInspect(ctx, req.ID) (inspect.go); fout teruggeven (ErrNotFound, ErrNoKey, ErrHostUnreachable). (2) return
// BuildStatus(info), nil. Er wordt niets gewijzigd en niets gelogd over geheimen.
// Fouten: ErrNotFound, ErrNoKey, ErrHostUnreachable.
func GetPermissions(ctx context.Context, env Env, who platform.Principal, req GetPermissionsRequest) (PermStatus, error) {
	_, _, _, info, err := loadAndInspect(ctx, req.ID)
	if err != nil {
		return PermStatus{}, err
	}
	return BuildStatus(info), nil
}

// FixPermissions — POST /api/v1/hosts/{id}/permissions/fix.
// Vult ontbrekende rechten van het token aan via SSH, alleen admin. Stappen: (1) fields := ValidateFixInput(req.Body); bij
// fouten return PermStatus{}, FieldError{Fields: fields} (400) VÓÓR elke host-, Proxmox- of SSH-aanroep. (2) rt, h, conn, info,
// err := loadAndInspect(ctx, req.ID) (inspect.go); fout teruggeven. (3) st := BuildStatus(info); is st.Compleet: return st, nil
// (geen SSH). (4) is info.Role leeg: return ErrNoRole. cmd, err := BuildPveumCommand(info.Role, MergePrivileges(info.RolePrivs,
// st.Ontbrekend)); bij een fout ErrNoRole. (5) addr, err := SSHAddr(h.Address); fout -> ErrSSHFailed. target :=
// SSHTarget{Addr: addr, User: SSHUser, Key: req.Body.Sleutel, Password: req.Body.Wachtwoord}. ectx, cancel :=
// context.WithTimeout(ctx, SSHTimeout); defer cancel(); _, err = rt.SSH.Run(ectx, target, cmd). Bij een fout:
// rt.logf("hostperms: ssh mislukt voor host %d: %s", h.ID, Redact(err.Error(), req.Body.Sleutel, req.Body.Wachtwoord)) en
// return PermStatus{}, ErrSSHFailed (de ruwe fout NOOIT teruggeven of loggen; er wordt niet hervat). (6) Audit:
// rt.Audit(ctx, who, "hosts.permissions.fix role="+info.Role+" privs="+strings.Join(st.Ontbrekend, ","), "host",
// strconv.FormatInt(h.ID, 10)) (indien rt.Audit != nil; een auditfout wordt gelogd, niet teruggegeven; nooit een geheim in de
// tekst). (7) Controle: cctx met InspectTimeout; info2, err := rt.Perms.Inspect(cctx, conn); fout -> ErrHostUnreachable;
// st2 := BuildStatus(info2); is !st2.Compleet: return st2, ErrStillMissing (niet hervatten). (8) Hervat: indien rt.Resume !=
// nil: err = rt.Resume(ctx, h.ID); een fout wordt gelogd (rt.logf, zonder geheim) en is geen fout van de actie. (9) return
// st2, nil. Sleutel en wachtwoord worden nergens bewaard, gelogd of teruggegeven.
// Fouten: ErrValidation, ErrNotFound, ErrNoKey, ErrHostUnreachable, ErrNoRole, ErrSSHFailed, ErrStillMissing.
func FixPermissions(ctx context.Context, env Env, who platform.Principal, req FixPermissionsRequest) (PermStatus, error) {
	fields := ValidateFixInput(req.Body)
	if len(fields) > 0 {
		return PermStatus{}, FieldError{Fields: fields}
	}

	rt, h, conn, info, err := loadAndInspect(ctx, req.ID)
	if err != nil {
		return PermStatus{}, err
	}

	st := BuildStatus(info)
	if st.Compleet {
		return st, nil
	}

	if info.Role == "" {
		return PermStatus{}, ErrNoRole
	}
	cmd, err := BuildPveumCommand(info.Role, MergePrivileges(info.RolePrivs, st.Ontbrekend))
	if err != nil {
		return PermStatus{}, ErrNoRole
	}

	addr, err := SSHAddr(h.Address)
	if err != nil {
		return PermStatus{}, ErrSSHFailed
	}
	target := SSHTarget{Addr: addr, User: SSHUser, Key: req.Body.Sleutel, Password: req.Body.Wachtwoord}

	ectx, cancel := context.WithTimeout(ctx, SSHTimeout)
	_, err = rt.SSH.Run(ectx, target, cmd)
	cancel()
	if err != nil {
		// De ruwe SSH-fout kan geheimen bevatten (ook sleutelregels die niet in de invoer staan): niet loggen.
		rt.logf("hostperms: ssh mislukt voor host %d", h.ID)
		return PermStatus{}, ErrSSHFailed
	}

	if rt.Audit != nil {
		action := "hosts.permissions.fix role=" + info.Role + " privs=" + strings.Join(st.Ontbrekend, ",")
		if aerr := rt.Audit(ctx, who, action, "host", strconv.FormatInt(h.ID, 10)); aerr != nil {
			rt.logf("hostperms: audit mislukt voor host %d: %s", h.ID, Redact(aerr.Error(), req.Body.Sleutel, req.Body.Wachtwoord))
		}
	}

	cctx, ccancel := context.WithTimeout(ctx, InspectTimeout)
	info2, err := rt.Perms.Inspect(cctx, conn)
	ccancel()
	if err != nil {
		return PermStatus{}, ErrHostUnreachable
	}

	st2 := BuildStatus(info2)
	if !st2.Compleet {
		return st2, ErrStillMissing
	}

	if rt.Resume != nil {
		if rerr := rt.Resume(ctx, h.ID); rerr != nil {
			rt.logf("hostperms: hervatten mislukt voor host %d: %s", h.ID, Redact(rerr.Error(), req.Body.Sleutel, req.Body.Wachtwoord))
		}
	}

	return st2, nil
}
