package hostperms

import (
	"context"
	"errors"

	"fosyx-platform/features/hosts"
)

// mapInspectError zet een fout van rt.Perms.Inspect om: hosts.ErrCertInvalid wordt ErrCertInvalid (certificaat_ongeldig),
// al het andere ErrHostUnreachable (de ruwe fout wordt nooit teruggegeven).
func mapInspectError(err error) error {
	if errors.Is(err, hosts.ErrCertInvalid) {
		return ErrCertInvalid
	}
	return ErrHostUnreachable
}

// loadAndInspect haalt de runtime uit ctx, host hostID uit rt.Hosts (fout ongewijzigd, ErrNotFound bij onbekend),
// ontsleutelt het token met hosts.ConnFor(rt.HostsRT, h) (errors.Is(err, hosts.ErrNoKey) geeft ErrNoKey; andere fouten
// teruggeven), en leest met een context van InspectTimeout de rechten via rt.Perms.Inspect(cctx, conn). Een fout daarvan
// gaat door mapInspectError (certificaatfout: ErrCertInvalid, anders ErrHostUnreachable). Geeft rt, h, conn en info terug.
func loadAndInspect(ctx context.Context, hostID int64) (Runtime, hosts.Host, hosts.Conn, PermInfo, error) {
	rt, err := needRuntime(ctx)
	if err != nil {
		return Runtime{}, hosts.Host{}, hosts.Conn{}, PermInfo{}, err
	}
	h, err := rt.Hosts.GetHost(ctx, hostID)
	if err != nil {
		return rt, hosts.Host{}, hosts.Conn{}, PermInfo{}, err
	}
	conn, err := hosts.ConnFor(rt.HostsRT, h)
	if err != nil {
		if errors.Is(err, hosts.ErrNoKey) {
			return rt, h, hosts.Conn{}, PermInfo{}, ErrNoKey
		}
		return rt, h, hosts.Conn{}, PermInfo{}, err
	}
	cctx, cancel := context.WithTimeout(ctx, InspectTimeout)
	defer cancel()
	info, err := rt.Perms.Inspect(cctx, conn)
	if err != nil {
		return rt, h, conn, PermInfo{}, mapInspectError(err)
	}
	return rt, h, conn, info, nil
}
