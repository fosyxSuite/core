package dbsizing

import (
	"errors"
	"reflect"
	"strings"
	"testing"

	"fosyx-platform/features/hosts"
)

func TestValidateNodes(t *testing.T) {
	cases := []struct {
		n   int
		rf  int
		msg string
	}{
		{1, 1, ""}, {3, 3, ""}, {5, 3, ""}, {9, 3, ""},
		{2, 0, "Only 1 or 3+ nodes possible."},
		{0, 0, "Number of nodes must be 1 or 3+"},
		{-4, 0, "Number of nodes must be 1 or 3+"},
	}
	for _, c := range cases {
		rf, err := ValidateNodes(c.n)
		if c.msg == "" {
			if err != nil || rf != c.rf {
				t.Errorf("n=%d: rf=%d err=%v", c.n, rf, err)
			}
			continue
		}
		if err == nil || err.Error() != c.msg || !errors.Is(err, ErrInvalidNodes) {
			t.Errorf("n=%d: err=%v", c.n, err)
		}
	}
}

func TestHostFromUsesTotalMinusUsed(t *testing.T) {
	snap := hosts.Snapshot{
		CPU:    hosts.CPUInfo{Cores: 8},
		Memory: hosts.MemInfo{Total: 16 << 30, Used: 4 << 30},
		Storage: []hosts.StorageInfo{
			{Name: "local", Used: 20 << 30, Total: 100 << 30},
			{Name: "vol", Used: 0, Total: 0},
			{Name: "full", Used: 50 << 30, Total: 40 << 30},
		},
	}
	want := HostCapacity{Cores: 8, MemFreeMB: 12288, Storages: []StorageFree{{"local", 80}, {"full", 0}}}
	if got := HostFrom(snap); !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v want %+v", got, want)
	}
}

func TestHostFromEdgeCases(t *testing.T) {
	got := HostFrom(hosts.Snapshot{CPU: hosts.CPUInfo{Cores: 2}, Memory: hosts.MemInfo{Total: 1 << 30, Used: 2 << 30}})
	if got.MemFreeMB != 0 || got.Storages == nil || len(got.Storages) != 0 {
		t.Fatalf("%+v", got)
	}
}

func TestChooseStorage(t *testing.T) {
	list := []StorageFree{{"a", 50}, {"b", 200}, {"c", 200}}
	st, err := ChooseStorage(list, "")
	if err != nil || st.Name != "b" {
		t.Fatalf("most free, first on tie: %+v %v", st, err)
	}
	if st, err = ChooseStorage(list, "a"); err != nil || st.Name != "a" {
		t.Fatalf("named: %+v %v", st, err)
	}
	_, err = ChooseStorage(list, "zzz")
	if err == nil || err.Error() != "unknown storage: zzz" || !errors.Is(err, ErrInvalidSizing) {
		t.Fatalf("unknown: %v", err)
	}
	_, err = ChooseStorage(nil, "")
	if err == nil || err.Error() != "no storage available" || !errors.Is(err, ErrInvalidSizing) {
		t.Fatalf("empty: %v", err)
	}
}

func TestFirstShortage(t *testing.T) {
	pool := NodeSpec{VCPU: 2, MemoryMB: 5120, DiskGB: 50}
	if err := FirstShortage(NodeSpec{2, 5120, 50}, pool); err != nil {
		t.Fatalf("equal fits: %v", err)
	}
	err := FirstShortage(NodeSpec{4, 8192, 100}, pool)
	want := "Not enough cpu: 2 vCPU short; Not enough memory: 3 GiB short; Not enough disk: 50 GiB short"
	if err == nil || err.Error() != want || !errors.Is(err, ErrInsufficientCapacity) {
		t.Fatalf("all short: %v", err)
	}
	err = FirstShortage(NodeSpec{2, 5121, 50}, pool)
	if err == nil || err.Error() != "Not enough memory: 1 GiB short" {
		t.Fatalf("memory rounds up: %v", err)
	}
	var ce *CapacityError
	if !errors.As(FirstShortage(NodeSpec{3, 5120, 50}, pool), &ce) || ce.Resource != "cpu" || ce.Short != 1 || ce.Need != 3 || ce.Have != 2 {
		t.Fatalf("%+v", ce)
	}
}

func TestAutoSize(t *testing.T) {
	def := DefaultPolicy()
	cases := []struct {
		name  string
		pool  NodeSpec
		nodes int
		want  NodeSpec
		err   string
	}{
		{"three nodes divide", NodeSpec{8, 20480, 300}, 3, NodeSpec{2, 6826, 100}, ""},
		{"one node takes all", NodeSpec{8, 20480, 300}, 1, NodeSpec{8, 20480, 300}, ""},
		{"capped by max", NodeSpec{64, 262144, 5000}, 1, NodeSpec{16, 65536, 1000}, ""},
		{"minimum fits exactly", NodeSpec{6, 12288, 60}, 3, NodeSpec{2, 4096, 20}, ""},
		{"memory short", NodeSpec{8, 10000, 300}, 3, NodeSpec{}, "Not enough memory: 3 GiB short"},
		{"cpu and disk short", NodeSpec{4, 20480, 30}, 3, NodeSpec{}, "Not enough cpu: 2 vCPU short; Not enough disk: 30 GiB short"},
	}
	for _, c := range cases {
		got, err := AutoSize(c.pool, c.nodes, def)
		if c.err != "" {
			if err == nil || err.Error() != c.err || !errors.Is(err, ErrInsufficientCapacity) {
				t.Errorf("%s: err=%v", c.name, err)
			}
			continue
		}
		if err != nil || got != c.want {
			t.Errorf("%s: got %+v err %v", c.name, got, err)
		}
	}
	if _, err := AutoSize(NodeSpec{8, 20480, 300}, 0, def); !errors.Is(err, ErrInvalidNodes) {
		t.Errorf("zero nodes: %v", err)
	}
}

func TestAutoSizeZeroMaxMeansNoMaximum(t *testing.T) {
	pol := DefaultPolicy()
	pol.Max = NodeSpec{}
	got, err := AutoSize(NodeSpec{64, 262144, 5000}, 1, pol)
	if err != nil || got != (NodeSpec{64, 262144, 5000}) {
		t.Fatalf("%+v %v", got, err)
	}
}

func TestCheckManual(t *testing.T) {
	pool := NodeSpec{8, 20480, 300}
	if err := CheckManual(NodeSpec{2, 4096, 20}, 3, pool); err != nil {
		t.Fatalf("fits: %v", err)
	}
	for _, bad := range []NodeSpec{{0, 4096, 20}, {2, 0, 20}, {2, 4096, -1}} {
		err := CheckManual(bad, 1, pool)
		if err == nil || err.Error() != "vcpu, memoryMb and diskGb must be greater than 0" || !errors.Is(err, ErrInvalidSizing) {
			t.Errorf("%+v: %v", bad, err)
		}
	}
	err := CheckManual(NodeSpec{4, 4096, 20}, 3, pool)
	if err == nil || err.Error() != "Not enough cpu: 4 vCPU short" || !errors.Is(err, ErrInsufficientCapacity) {
		t.Fatalf("not in pool: %v", err)
	}
}

func TestCheckManualMin(t *testing.T) {
	min := NodeSpec{2, 4096, 20}
	if err := CheckManualMin(NodeSpec{2, 4096, 20}, min); err != nil {
		t.Fatalf("equal: %v", err)
	}
	err := CheckManualMin(NodeSpec{1, 2048, 10}, min)
	want := "vcpu: 1 is below the minimum of 2; memoryMb: 2048 is below the minimum of 4096; diskGb: 10 is below the minimum of 20"
	if err == nil || err.Error() != want || !errors.Is(err, ErrInvalidSizing) {
		t.Fatalf("%v", err)
	}
	err = CheckManualMin(NodeSpec{2, 4096, 19}, min)
	if err == nil || err.Error() != "diskGb: 19 is below the minimum of 20" {
		t.Fatalf("%v", err)
	}
}

func ip(v int) *int { return &v }

func TestMergePolicy(t *testing.T) {
	if p, err := MergePolicy(nil); err != nil || p != DefaultPolicy() {
		t.Fatalf("nil input: %+v %v", p, err)
	}
	full := &PolicyInput{ReserveCores: ip(0), ReserveMemoryGb: ip(4), MinVCPU: ip(1), MinMemoryGb: ip(2), MinDiskGb: ip(10),
		MaxVCPU: ip(8), MaxMemoryGb: ip(32), MaxDiskGb: ip(500)}
	want := Policy{ReserveMemoryMB: 4096, ReserveCores: 0, Min: NodeSpec{1, 2048, 10}, Max: NodeSpec{8, 32768, 500}}
	if p, err := MergePolicy(full); err != nil || p != want {
		t.Fatalf("full: %+v %v", p, err)
	}
	if p, _ := MergePolicy(&PolicyInput{MinVCPU: ip(3)}); p.Min.VCPU != 3 || p.Max != DefaultPolicy().Max {
		t.Fatalf("partial: %+v", p)
	}
}

func TestMergePolicyErrorsNameTheField(t *testing.T) {
	cases := map[string]*PolicyInput{
		"reserveCores":    {ReserveCores: ip(-1)},
		"reserveMemoryGb": {ReserveMemoryGb: ip(-1)},
		"minVcpu":         {MinVCPU: ip(0)},
		"minMemoryGb":     {MinMemoryGb: ip(0)},
		"minDiskGb":       {MinDiskGb: ip(-5)},
		"maxVcpu":         {MaxVCPU: ip(1)},
		"maxMemoryGb":     {MaxMemoryGb: ip(1)},
		"maxDiskGb":       {MaxDiskGb: ip(5)},
	}
	for field, in := range cases {
		_, err := MergePolicy(in)
		if err == nil || !strings.Contains(err.Error(), field) || !errors.Is(err, ErrInvalidSizing) {
			t.Errorf("%s: %v", field, err)
		}
	}
	if _, err := MergePolicy(&PolicyInput{MinVCPU: ip(4), MaxVCPU: ip(4)}); err != nil {
		t.Errorf("max equal to new min must be fine: %v", err)
	}
}

func TestValidateNetworkDefaultsAndDHCP(t *testing.T) {
	n, err := ValidateNetwork(NetworkInput{}, 1)
	if err != nil || n.Bridge != "vmbr0" || n.Mode != "dhcp" || n.IPs != nil {
		t.Fatalf("%+v %v", n, err)
	}
	n, err = ValidateNetwork(NetworkInput{Bridge: "vmbr1", Mode: "dhcp", IPs: []string{"x", "y"}}, 3)
	if err != nil || n.Bridge != "vmbr1" || n.IPs != nil {
		t.Fatalf("dhcp ignores ips: %+v %v", n, err)
	}
}

func TestValidateNetworkStatic(t *testing.T) {
	ok := NetworkInput{Mode: "static", IPs: []string{"10.0.0.5/24", "10.0.0.6/24", "10.0.0.7/24"}, Gateway: "10.0.0.1"}
	n, err := ValidateNetwork(ok, 3)
	if err != nil || n.Bridge != "vmbr0" || !reflect.DeepEqual(n.IPs, ok.IPs) || n.Gateway != "10.0.0.1" {
		t.Fatalf("%+v %v", n, err)
	}
	bad := map[string]NetworkInput{
		"static mode requires 3 IPs, got 2":   {Mode: "static", IPs: []string{"10.0.0.5/24", "10.0.0.6/24"}},
		"invalid CIDR 10.0.0.5":               {Mode: "static", IPs: []string{"10.0.0.5", "10.0.0.6/24", "10.0.0.7/24"}},
		"duplicate IP 10.0.0.5/24":            {Mode: "static", IPs: []string{"10.0.0.5/24", "10.0.0.5/24", "10.0.0.7/24"}},
		"invalid gateway IP nope":             {Mode: "static", IPs: ok.IPs, Gateway: "nope"},
		"network mode must be dhcp or static": {Mode: "pppoe"},
	}
	for msg, in := range bad {
		_, err := ValidateNetwork(in, 3)
		if err == nil || err.Error() != msg || !errors.Is(err, ErrInvalidSizing) {
			t.Errorf("%q: got %v", msg, err)
		}
	}
}

func TestPoolOfSubtractsReserveAndNeverGoesNegative(t *testing.T) {
	h := HostCapacity{Cores: 8, MemFreeMB: 12288}
	got := PoolOf(h, StorageFree{"local", 80}, DefaultPolicy())
	if got != (NodeSpec{7, 10240, 80}) {
		t.Fatalf("%+v", got)
	}
	got = PoolOf(HostCapacity{Cores: 1, MemFreeMB: 1000}, StorageFree{"x", 0}, DefaultPolicy())
	if got != (NodeSpec{}) {
		t.Fatalf("%+v", got)
	}
}

func TestSupportedVersionsReturnsCopy(t *testing.T) {
	v := SupportedVersions()
	if !reflect.DeepEqual(v, []string{"2025.1", "2024.2", "2024.1"}) {
		t.Fatalf("%v", v)
	}
	v[0] = "x"
	if SupportedVersions()[0] != "2025.1" {
		t.Fatal("must be a fresh slice")
	}
}
