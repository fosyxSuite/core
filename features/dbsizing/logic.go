package dbsizing

import (
	"fmt"
	"fosyx-platform/features/hosts"
	"net"
	"strings"
)

// ValidateNodes geeft de replicatiefactor: 1 node -> 1, 3 of meer -> 3.
// 2 geeft &SizingError{Base: ErrInvalidNodes, Msg: "Only 1 or 3+ nodes possible."};
// 0 of negatief geeft &SizingError{Base: ErrInvalidNodes, Msg: "Number of nodes must be 1 or 3+"}.
func ValidateNodes(n int) (int, error) {
	switch {
	case n <= 0:
		return 0, &SizingError{Base: ErrInvalidNodes, Msg: "Number of nodes must be 1 or 3+"}
	case n == 1:
		return 1, nil
	case n == 2:
		return 0, &SizingError{Base: ErrInvalidNodes, Msg: "Only 1 or 3+ nodes possible."}
	default:
		return 3, nil
	}
}

// HostFrom zet een hosts.Snapshot om naar HostCapacity: Cores = CPU.Cores; MemFreeMB = (Memory.Total - Memory.Used) in MiB
// (nooit negatief: used > total geeft 0); per opslag met Total > 0 een StorageFree{Name, AvailGB} met
// AvailGB = (Total - Used) in GiB (gehele deling, nooit negatief). Opslagen met Total == 0 vallen weg.
// Storages is nooit nil (lege lijst bij geen opslag); de volgorde van de snapshot blijft.
func HostFrom(s hosts.Snapshot) HostCapacity {
	out := HostCapacity{Cores: s.CPU.Cores, Storages: []StorageFree{}}
	out.MemFreeMB = int64(freeOf(s.Memory.Total, s.Memory.Used) >> 20)
	for _, st := range s.Storage {
		if st.Total == 0 {
			continue
		}
		out.Storages = append(out.Storages, StorageFree{
			Name:    st.Name,
			AvailGB: int64(freeOf(st.Total, st.Used) >> 30),
		})
	}
	return out
}

// freeOf is total minus used, nooit negatief.
func freeOf(total, used uint64) uint64 {
	if used >= total {
		return 0
	}
	return total - used
}

// ChooseStorage kiest een opslag uit list. want leeg: die met de meeste AvailGB (bij gelijk de eerste);
// lege list: &SizingError{Base: ErrInvalidSizing, Msg: "no storage available"}.
// want niet in de lijst: &SizingError{Base: ErrInvalidSizing, Msg: "unknown storage: <want>"}.
// want in de lijst (op naam): die opslag.
func ChooseStorage(list []StorageFree, want string) (StorageFree, error) {
	if len(list) == 0 {
		return StorageFree{}, &SizingError{Base: ErrInvalidSizing, Msg: "no storage available"}
	}
	if want == "" {
		best := list[0]
		for _, s := range list[1:] {
			if s.AvailGB > best.AvailGB {
				best = s
			}
		}
		return best, nil
	}
	for _, s := range list {
		if s.Name == want {
			return s, nil
		}
	}
	return StorageFree{}, &SizingError{Base: ErrInvalidSizing, Msg: "unknown storage: " + want}
}

// FirstShortage vergelijkt de totale behoefte need met pool (VCPU, MemoryMB, DiskGB).
// Past alles (gelijk telt als passen): nil. Anders een *CapacityError voor de eerste tekortschietende resource in volgorde
// cpu (Resource "cpu", Unit "vCPU"), memory (Resource "memory", Unit "MiB"), disk (Resource "disk", Unit "GiB");
// Short = need - have, Need en Have gevuld. De overige tekorten staan in More (zelfde opbouw, zelfde volgorde),
// zodat Error() elke tekortschietende resource noemt, gescheiden door "; ".
func FirstShortage(need, pool NodeSpec) error {
	var shortages []*CapacityError
	if need.VCPU > pool.VCPU {
		shortages = append(shortages, &CapacityError{
			Resource: "cpu",
			Short:    int64(need.VCPU - pool.VCPU),
			Unit:     "vCPU",
			Need:     int64(need.VCPU),
			Have:     int64(pool.VCPU),
		})
	}
	if need.MemoryMB > pool.MemoryMB {
		shortages = append(shortages, &CapacityError{
			Resource: "memory",
			Short:    int64(need.MemoryMB - pool.MemoryMB),
			Unit:     "MiB",
			Need:     int64(need.MemoryMB),
			Have:     int64(pool.MemoryMB),
		})
	}
	if need.DiskGB > pool.DiskGB {
		shortages = append(shortages, &CapacityError{
			Resource: "disk",
			Short:    int64(need.DiskGB - pool.DiskGB),
			Unit:     "GiB",
			Need:     int64(need.DiskGB),
			Have:     int64(pool.DiskGB),
		})
	}
	if len(shortages) == 0 {
		return nil
	}
	first := shortages[0]
	first.More = shortages[1:]
	return first
}

// AutoSize verdeelt pool gelijk over nodes (gehele deling per resource). nodes < 1: &SizingError{Base: ErrInvalidNodes,
// Msg: "Number of nodes must be 1 or 3+"}. Eerst FirstShortage(pol.Min * nodes, pool) (fout ongewijzigd). Daarna per resource
// min(pool/nodes, pol.Max) (een Max van 0 = geen maximum), nooit onder pol.Min.
func AutoSize(pool NodeSpec, nodes int, pol Policy) (NodeSpec, error) {
	if nodes < 1 {
		return NodeSpec{}, &SizingError{Base: ErrInvalidNodes, Msg: "Number of nodes must be 1 or 3+"}
	}
	need := NodeSpec{
		VCPU:     pol.Min.VCPU * nodes,
		MemoryMB: pol.Min.MemoryMB * nodes,
		DiskGB:   pol.Min.DiskGB * nodes,
	}
	if err := FirstShortage(need, pool); err != nil {
		return NodeSpec{}, err
	}
	capv := func(share, max, min int) int {
		if max > 0 && share > max {
			share = max
		}
		if share < min {
			share = min
		}
		return share
	}
	return NodeSpec{
		VCPU:     capv(pool.VCPU/nodes, pol.Max.VCPU, pol.Min.VCPU),
		MemoryMB: capv(pool.MemoryMB/nodes, pol.Max.MemoryMB, pol.Min.MemoryMB),
		DiskGB:   capv(pool.DiskGB/nodes, pol.Max.DiskGB, pol.Min.DiskGB),
	}, nil
}

// CheckManual controleert een handmatige dimensionering: vcpu, memoryMb en diskGb moeten > 0 zijn
// (anders &SizingError{Base: ErrInvalidSizing, Msg: "vcpu, memoryMb and diskGb must be greater than 0"}),
// en spec * nodes moet in pool passen (FirstShortage, fout ongewijzigd).
func CheckManual(spec NodeSpec, nodes int, pool NodeSpec) error {
	if spec.VCPU <= 0 || spec.MemoryMB <= 0 || spec.DiskGB <= 0 {
		return &SizingError{Base: ErrInvalidSizing, Msg: "vcpu, memoryMb and diskGb must be greater than 0"}
	}
	need := NodeSpec{
		VCPU:     spec.VCPU * nodes,
		MemoryMB: spec.MemoryMB * nodes,
		DiskGB:   spec.DiskGB * nodes,
	}
	return FirstShortage(need, pool)
}

// CheckManualMin controleert spec tegen het minimum min. Alles >= min: nil. Anders &SizingError{Base: ErrInvalidSizing}
// met per te lage resource (volgorde vcpu, memoryMb, diskGb) een deel "<naam>: <waarde> is below the minimum of <min>",
// gescheiden door "; ".
func CheckManualMin(spec, min NodeSpec) error {
	var parts []string
	if spec.VCPU < min.VCPU {
		parts = append(parts, fmt.Sprintf("vcpu: %d is below the minimum of %d", spec.VCPU, min.VCPU))
	}
	if spec.MemoryMB < min.MemoryMB {
		parts = append(parts, fmt.Sprintf("memoryMb: %d is below the minimum of %d", spec.MemoryMB, min.MemoryMB))
	}
	if spec.DiskGB < min.DiskGB {
		parts = append(parts, fmt.Sprintf("diskGb: %d is below the minimum of %d", spec.DiskGB, min.DiskGB))
	}
	if len(parts) == 0 {
		return nil
	}
	return &SizingError{Base: ErrInvalidSizing, Msg: strings.Join(parts, "; ")}
}

// MergePolicy legt de optionele limieten van in over DefaultPolicy(). in nil of een veld nil = standaardwaarde.
// GiB wordt MiB (x1024). Fouten zijn &SizingError{Base: ErrInvalidSizing} met de JSON-naam van het veld in Msg:
// reserveCores en reserveMemoryGb moeten >= 0 zijn; minVcpu, minMemoryGb, minDiskGb moeten > 0 zijn;
// maxVcpu, maxMemoryGb, maxDiskGb moeten minstens het (eventueel net ingestelde) minimum zijn. Verwerk in de volgorde
// reserve, min, max zodat max tegen het nieuwe min wordt vergeleken.
func MergePolicy(in *PolicyInput) (Policy, error) {
	p := DefaultPolicy()
	if in == nil {
		return p, nil
	}

	// Reserve.
	if in.ReserveCores != nil {
		if *in.ReserveCores < 0 {
			return Policy{}, &SizingError{Base: ErrInvalidSizing, Msg: "reserveCores must be >= 0"}
		}
		p.ReserveCores = *in.ReserveCores
	}
	if in.ReserveMemoryGb != nil {
		if *in.ReserveMemoryGb < 0 {
			return Policy{}, &SizingError{Base: ErrInvalidSizing, Msg: "reserveMemoryGb must be >= 0"}
		}
		p.ReserveMemoryMB = *in.ReserveMemoryGb * 1024
	}

	// Minimum.
	if in.MinVCPU != nil {
		if *in.MinVCPU <= 0 {
			return Policy{}, &SizingError{Base: ErrInvalidSizing, Msg: "minVcpu must be > 0"}
		}
		p.Min.VCPU = *in.MinVCPU
	}
	if in.MinMemoryGb != nil {
		if *in.MinMemoryGb <= 0 {
			return Policy{}, &SizingError{Base: ErrInvalidSizing, Msg: "minMemoryGb must be > 0"}
		}
		p.Min.MemoryMB = *in.MinMemoryGb * 1024
	}
	if in.MinDiskGb != nil {
		if *in.MinDiskGb <= 0 {
			return Policy{}, &SizingError{Base: ErrInvalidSizing, Msg: "minDiskGb must be > 0"}
		}
		p.Min.DiskGB = *in.MinDiskGb
	}

	// Maximum (tegen het nieuwe minimum).
	if in.MaxVCPU != nil {
		if *in.MaxVCPU < p.Min.VCPU {
			return Policy{}, &SizingError{Base: ErrInvalidSizing, Msg: "maxVcpu must be >= minVcpu"}
		}
		p.Max.VCPU = *in.MaxVCPU
	}
	if in.MaxMemoryGb != nil {
		if *in.MaxMemoryGb*1024 < p.Min.MemoryMB {
			return Policy{}, &SizingError{Base: ErrInvalidSizing, Msg: "maxMemoryGb must be >= minMemoryGb"}
		}
		p.Max.MemoryMB = *in.MaxMemoryGb * 1024
	}
	if in.MaxDiskGb != nil {
		if *in.MaxDiskGb < p.Min.DiskGB {
			return Policy{}, &SizingError{Base: ErrInvalidSizing, Msg: "maxDiskGb must be >= minDiskGb"}
		}
		p.Max.DiskGB = *in.MaxDiskGb
	}

	return p, nil
}

// ValidateNetwork normaliseert en valideert het netwerk. Bridge leeg -> DefaultBridge. Mode leeg -> NetDHCP; een andere
// waarde dan dhcp/static -> &SizingError{Base: ErrInvalidSizing, Msg: "network mode must be dhcp or static"}.
// Bij dhcp: IPs wordt nil (ingevoerde IP's worden genegeerd), Gateway blijft zoals ingevoerd. Bij static: precies nodes IP's
// (anders ErrInvalidSizing met Msg "static mode requires <nodes> IPs, got <n>"), elk een geldig CIDR (net.ParseCIDR; anders
// "invalid CIDR <ip>") en uniek (anders "duplicate IP <ip>"); een niet-lege Gateway moet een geldig IP zijn (net.ParseIP;
// anders "invalid gateway IP <gw>").
func ValidateNetwork(n NetworkInput, nodes int) (NetworkInput, error) {
	fail := func(msg string) (NetworkInput, error) {
		return NetworkInput{}, &SizingError{Base: ErrInvalidSizing, Msg: msg}
	}

	if n.Bridge == "" {
		n.Bridge = DefaultBridge
	}
	if n.Mode == "" {
		n.Mode = NetDHCP
	}

	switch n.Mode {
	case NetDHCP:
		n.IPs = nil
		return n, nil
	case NetStatic:
	default:
		return fail("network mode must be dhcp or static")
	}

	if len(n.IPs) != nodes {
		return fail(fmt.Sprintf("static mode requires %d IPs, got %d", nodes, len(n.IPs)))
	}

	seen := make(map[string]bool, len(n.IPs))
	for _, cidr := range n.IPs {
		ip, _, err := net.ParseCIDR(cidr)
		if err != nil {
			return fail("invalid CIDR " + cidr)
		}
		key := ip.String()
		if seen[key] {
			return fail("duplicate IP " + cidr)
		}
		seen[key] = true
	}

	if n.Gateway != "" && net.ParseIP(n.Gateway) == nil {
		return fail("invalid gateway IP " + n.Gateway)
	}

	return n, nil
}
