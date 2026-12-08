package dbsizing

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	"fosyx-platform/features/hosts"
	"fosyx-platform/features/ybcatalog"
	"fosyx-platform/platform"
)

var t0 = time.Date(2026, 12, 8, 10, 0, 0, 0, time.UTC)

var admin = platform.Principal{ID: 1, Username: "root", Role: "admin"}

type scene struct {
	ctx  context.Context
	env  Env
	fake *hosts.FakeAdapter
	rt   Runtime
}

// bigSnap: 16 kernen, 30 GiB vrij geheugen, opslag "local" 300 GiB en "fast" 400 GiB vrij.
func bigSnap() hosts.Snapshot {
	return hosts.Snapshot{
		CPU:    hosts.CPUInfo{Cores: 16},
		Memory: hosts.MemInfo{Total: 32 << 30, Used: 2 << 30},
		Storage: []hosts.StorageInfo{
			{Name: "local", Total: 300 << 30},
			{Name: "fast", Used: 100 << 30, Total: 500 << 30},
		},
	}
}

func newScene(t *testing.T, snap hosts.Snapshot, withHost bool) *scene {
	t.Helper()
	key := bytes.Repeat([]byte{7}, 32)
	fake := &hosts.FakeAdapter{Snap: snap}
	hs := hosts.NewMemStore()
	if withHost {
		nonce, err := hosts.NewNonce()
		if err != nil {
			t.Fatal(err)
		}
		enc, err := hosts.EncryptSecret(key, "s3cret-token", nonce)
		if err != nil {
			t.Fatal(err)
		}
		h := hosts.Host{Name: "pve", Address: "https://pve:8006", TokenID: "root@pam!core", TokenSecretEnc: enc, Status: hosts.StatusOnline, CreatedAt: t0}
		if err := hs.CreateHost(context.Background(), &h); err != nil {
			t.Fatal(err)
		}
	}
	rt := Runtime{Hosts: hs, HostsRT: hosts.Runtime{Adapter: fake, Key: key}}
	return &scene{ctx: WithRuntime(context.Background(), rt), env: NewTestEnv(t0), fake: fake, rt: rt}
}

func (s *scene) propose(in ProposalInput) (Proposal, error) {
	return ProposeSizing(s.ctx, s.env, admin, ProposeSizingRequest{Body: in})
}

func TestListSupportedVersionsIsTheCatalogNewestFirst(t *testing.T) {
	s := newScene(t, bigSnap(), false)
	got, err := ListSupportedVersions(s.ctx, s.env, admin, ListSupportedVersionsRequest{})
	if err != nil || !reflect.DeepEqual(got, ybcatalog.Versions()) {
		t.Fatalf("%v %v", got, err)
	}
	if len(got) < 2 || got[0] != "2025.1.2.0-b110" || got[1] != "2025.1.0.0-b168" {
		t.Fatalf("catalogus onvolledig: %v", got)
	}
}

func TestGetHostCapacityFromCoreHost(t *testing.T) {
	s := newScene(t, hosts.SampleSnapshot(), true)
	got, err := GetHostCapacity(s.ctx, s.env, admin, GetHostCapacityRequest{})
	want := HostCapacity{Cores: 8, MemFreeMB: 12288, Storages: []StorageFree{{"local", 80}}}
	if err != nil || got == nil || !reflect.DeepEqual(*got, want) {
		t.Fatalf("%+v %v", got, err)
	}
	if s.fake.LastCon.TokenSecret != "s3cret-token" || s.fake.LastCon.Address != "https://pve:8006" {
		t.Fatalf("must use the Core host connection: %v", s.fake.LastCon)
	}
	if got, err = GetHostCapacity(s.ctx, s.env, admin, GetHostCapacityRequest{Host: 1}); err != nil || got == nil {
		t.Fatalf("explicit host id: %+v %v", got, err)
	}
}

func TestGetHostCapacityNoHostIsNilWithoutError(t *testing.T) {
	s := newScene(t, hosts.SampleSnapshot(), false)
	got, err := GetHostCapacity(s.ctx, s.env, admin, GetHostCapacityRequest{})
	if err != nil || got != nil {
		t.Fatalf("%+v %v", got, err)
	}
	if s.fake.Calls != 0 {
		t.Fatal("no host: nothing may be called")
	}
}

func TestGetHostCapacityUnknownHostAndUnreachable(t *testing.T) {
	s := newScene(t, hosts.SampleSnapshot(), true)
	if _, err := GetHostCapacity(s.ctx, s.env, admin, GetHostCapacityRequest{Host: 99}); !errors.Is(err, ErrNotFound) {
		t.Fatalf("unknown host: %v", err)
	}
	s.fake.CapE = hosts.ErrHostUnreachable
	_, err := GetHostCapacity(s.ctx, s.env, admin, GetHostCapacityRequest{})
	if !errors.Is(err, ErrHostUnavailable) || strings.Contains(err.Error(), "s3cret") {
		t.Fatalf("unreachable: %v", err)
	}
}

func TestProposeOneNodeAutoTakesWholePool(t *testing.T) {
	s := newScene(t, bigSnap(), true)
	p, err := s.propose(ProposalInput{Nodes: 1})
	if err != nil {
		t.Fatal(err)
	}
	if p.Nodes != 1 || p.ReplicationFactor != 1 || p.Mode != "auto" || p.PerNode != (NodeSpec{15, 28672, 400}) || p.Storage != "fast" {
		t.Fatalf("%+v", p)
	}
	if p.Network.Mode != "dhcp" || p.Network.Bridge != "vmbr0" {
		t.Fatalf("network: %+v", p.Network)
	}
	if !reflect.DeepEqual(p.Warnings, []string{SingleHostWarning}) {
		t.Fatalf("warnings: %v", p.Warnings)
	}
	if p.Host.Cores != 16 || p.Host.MemFreeMB != 30720 || len(p.Host.Storages) != 2 {
		t.Fatalf("host: %+v", p.Host)
	}
}

func TestProposeThreeNodesSplitsPoolOfChosenStorage(t *testing.T) {
	s := newScene(t, bigSnap(), true)
	p, err := s.propose(ProposalInput{Nodes: 3, Storage: "local", Mode: "auto"})
	if err != nil || p.ReplicationFactor != 3 || p.Storage != "local" || p.PerNode != (NodeSpec{5, 9557, 100}) {
		t.Fatalf("%+v %v", p, err)
	}
	p, err = s.propose(ProposalInput{Nodes: 5, Storage: "local"})
	if err != nil || p.ReplicationFactor != 3 || p.Nodes != 5 || p.PerNode.VCPU != 3 {
		t.Fatalf("five nodes: %+v %v", p, err)
	}
}

func TestProposeInvalidNodeCounts(t *testing.T) {
	s := newScene(t, bigSnap(), true)
	for n, msg := range map[int]string{2: "Only 1 or 3+ nodes possible.", 0: "Number of nodes must be 1 or 3+", -1: "Number of nodes must be 1 or 3+"} {
		_, err := s.propose(ProposalInput{Nodes: n})
		if err == nil || err.Error() != msg || !errors.Is(err, ErrInvalidNodes) {
			t.Errorf("n=%d: %v", n, err)
		}
	}
	if s.fake.Calls != 0 {
		t.Fatal("invalid input must not reach the host")
	}
}

func TestProposeShortageListsEveryResource(t *testing.T) {
	s := newScene(t, hosts.SampleSnapshot(), true) // pool 7 / 10240 / 80
	_, err := s.propose(ProposalInput{Nodes: 3})
	if err == nil || err.Error() != "Not enough memory: 2 GiB short" || !errors.Is(err, ErrInsufficientCapacity) {
		t.Fatalf("%v", err)
	}
	_, err = s.propose(ProposalInput{Nodes: 5})
	if err == nil || !strings.Contains(err.Error(), "Not enough cpu: 3 vCPU short; Not enough memory: 10 GiB short; Not enough disk: 20 GiB short") {
		t.Fatalf("%v", err)
	}
}

func TestProposeManualMode(t *testing.T) {
	s := newScene(t, bigSnap(), true)
	p, err := s.propose(ProposalInput{Nodes: 3, Mode: "manual", Storage: "local", Resources: &NodeSpec{4, 8192, 50}})
	if err != nil || p.Mode != "manual" || p.PerNode != (NodeSpec{4, 8192, 50}) {
		t.Fatalf("%+v %v", p, err)
	}
	bad := map[string]ProposalInput{
		"resources":    {Nodes: 1, Mode: "manual"},
		"greater than": {Nodes: 1, Mode: "manual", Resources: &NodeSpec{0, 4096, 20}},
		"minimum":      {Nodes: 1, Mode: "manual", Resources: &NodeSpec{1, 4096, 20}},
		"Not enough":   {Nodes: 3, Mode: "manual", Resources: &NodeSpec{8, 8192, 50}, Storage: "local"},
		"mode":         {Nodes: 1, Mode: "turbo"},
	}
	for frag, in := range bad {
		_, err := s.propose(in)
		if err == nil || !strings.Contains(err.Error(), frag) {
			t.Errorf("%s: %v", frag, err)
		}
	}
}

func TestProposeStorageErrors(t *testing.T) {
	s := newScene(t, bigSnap(), true)
	if _, err := s.propose(ProposalInput{Nodes: 1, Storage: "nope"}); err == nil || err.Error() != "unknown storage: nope" || !errors.Is(err, ErrInvalidSizing) {
		t.Fatalf("unknown: %v", err)
	}
	none := newScene(t, hosts.Snapshot{CPU: hosts.CPUInfo{Cores: 8}, Memory: hosts.MemInfo{Total: 16 << 30}}, true)
	if _, err := none.propose(ProposalInput{Nodes: 1}); err == nil || err.Error() != "no storage available" || !errors.Is(err, ErrInvalidSizing) {
		t.Fatalf("none: %v", err)
	}
}

func TestProposeNetwork(t *testing.T) {
	s := newScene(t, bigSnap(), true)
	in := ProposalInput{Nodes: 3, Storage: "local", Network: NetworkInput{Mode: "static", IPs: []string{"10.0.0.5/24", "10.0.0.6/24", "10.0.0.7/24"}, Gateway: "10.0.0.1"}}
	p, err := s.propose(in)
	if err != nil || len(p.Network.IPs) != 3 || p.Network.Gateway != "10.0.0.1" {
		t.Fatalf("%+v %v", p, err)
	}
	in.Network.IPs = in.Network.IPs[:2]
	if _, err = s.propose(in); !errors.Is(err, ErrInvalidSizing) {
		t.Fatalf("too few ips: %v", err)
	}
	p, err = s.propose(ProposalInput{Nodes: 1, Network: NetworkInput{Mode: "dhcp", IPs: []string{"junk"}}})
	if err != nil || p.Network.IPs != nil {
		t.Fatalf("dhcp ignores ips: %+v %v", p, err)
	}
}

func TestProposeWithoutHostAndPolicyAndLeak(t *testing.T) {
	none := newScene(t, bigSnap(), false)
	if _, err := none.propose(ProposalInput{Nodes: 1}); !errors.Is(err, ErrNotConfigured) {
		t.Fatalf("no host: %v", err)
	}
	s := newScene(t, bigSnap(), true)
	p, err := s.propose(ProposalInput{Nodes: 1, Storage: "local", Policy: &PolicyInput{ReserveCores: ip(0), ReserveMemoryGb: ip(0), MaxVCPU: ip(4)}})
	if err != nil || p.PerNode.VCPU != 4 || p.PerNode.MemoryMB != 30720 {
		t.Fatalf("policy: %+v %v", p, err)
	}
	if _, err = s.propose(ProposalInput{Nodes: 1, Policy: &PolicyInput{MinVCPU: ip(0)}}); !errors.Is(err, ErrInvalidSizing) {
		t.Fatalf("bad policy: %v", err)
	}
	raw, _ := json.Marshal(p)
	if strings.Contains(string(raw), "s3cret") {
		t.Fatalf("token in response: %s", raw)
	}
}
