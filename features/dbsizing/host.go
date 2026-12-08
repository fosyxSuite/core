package dbsizing

import (
	"context"
	"errors"

	"fosyx-platform/features/hosts"
)

func unavailable(msg string) error {
	return &SizingError{Base: ErrHostUnavailable, Msg: msg}
}

// pickHost geeft host hostID (ErrNotFound als hij niet bestaat) of, bij hostID <= 0, de eerste geregistreerde host
// (ErrNotConfigured als er geen is).
func pickHost(ctx context.Context, rt Runtime, hostID int64) (hosts.Host, error) {
	if hostID > 0 {
		return rt.Hosts.GetHost(ctx, hostID)
	}
	list, err := rt.Hosts.ListHost(ctx, 1, 0)
	if err != nil {
		return hosts.Host{}, err
	}
	if len(list) == 0 {
		return hosts.Host{}, ErrNotConfigured
	}
	return list[0], nil
}

// LoadHost leest de live capaciteit van een Core-host via de hosts-adapter. Een onleesbaar token of een host die niet
// antwoordt geeft ErrHostUnavailable (zonder token in de tekst).
func LoadHost(ctx context.Context, hostID int64) (HostCapacity, error) {
	rt, err := needRuntime(ctx)
	if err != nil {
		return HostCapacity{}, err
	}
	h, err := pickHost(ctx, rt, hostID)
	if err != nil {
		return HostCapacity{}, err
	}
	conn, err := hosts.ConnFor(rt.HostsRT, h)
	if err != nil {
		return HostCapacity{}, unavailable("cannot read host capacity: host credentials unavailable")
	}
	cctx, cancel := context.WithTimeout(ctx, hosts.CheckTimeout)
	defer cancel()
	snap, err := rt.HostsRT.Adapter.Capacity(cctx, conn)
	if err != nil {
		return HostCapacity{}, unavailable("cannot read host capacity: host not reachable")
	}
	return HostFrom(snap), nil
}

// LoadHostIfConfigured is LoadHost, maar nil zonder fout als er geen host is geregistreerd.
func LoadHostIfConfigured(ctx context.Context, hostID int64) (*HostCapacity, error) {
	h, err := LoadHost(ctx, hostID)
	if errors.Is(err, ErrNotConfigured) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &h, nil
}

// PoolOf is wat na de reserve beschikbaar is voor de nodes (nooit negatief).
func PoolOf(h HostCapacity, st StorageFree, pol Policy) NodeSpec {
	return NodeSpec{
		VCPU:     max(0, h.Cores-pol.ReserveCores),
		MemoryMB: int(max(0, h.MemFreeMB-int64(pol.ReserveMemoryMB))),
		DiskGB:   int(max(0, st.AvailGB)),
	}
}
