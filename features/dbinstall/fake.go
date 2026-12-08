package dbinstall

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"fosyx-platform/features/hosts"
)

// FakeContainers is de nep-Proxmox voor containers (tests): registreert aanroepen, voert niets uit.
type FakeContainers struct {
	mu        sync.Mutex
	Created   []ContainerSpec
	Actions   []string // "start 9000", "destroy 9000"
	Waited    []string // upid's waarop gewacht is
	CreateErr error
}

// Create registreert de spec en geeft spec.VMID terug (of CreateErr).
func (f *FakeContainers) Create(_ context.Context, _ hosts.Conn, spec ContainerSpec) (int, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.CreateErr != nil {
		return 0, f.CreateErr
	}
	f.Created = append(f.Created, spec)
	return spec.VMID, nil
}

// Do registreert "<op> <vmid>".
func (f *FakeContainers) Do(_ context.Context, _ hosts.Conn, vmid int, op string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.Actions = append(f.Actions, fmt.Sprintf("%s %d", op, vmid))
	return nil
}

// Wait registreert upid.
func (f *FakeContainers) Wait(_ context.Context, _ hosts.Conn, upid string, _ time.Duration) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.Waited = append(f.Waited, upid)
	return nil
}

// Count telt de acties die met prefix beginnen ("start", "destroy").
func (f *FakeContainers) Count(prefix string) int {
	f.mu.Lock()
	defer f.mu.Unlock()
	n := 0
	for _, a := range f.Actions {
		if strings.HasPrefix(a, prefix+" ") {
			n++
		}
	}
	return n
}

// FakeFetcher schrijft een klein "tarball" in dir en geeft zijn SHA-256 terug.
type FakeFetcher struct{}

// Fetch maakt dir/yugabyte-<version>.tar.gz.
func (FakeFetcher) Fetch(_ context.Context, version, dir string) (string, string, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", "", err
	}
	data := []byte("tarball " + version)
	path := filepath.Join(dir, "yugabyte-"+version+".tar.gz")
	if err := os.WriteFile(path, data, 0o644); err != nil {
		return "", "", err
	}
	sum := sha256.Sum256(data)
	return path, hex.EncodeToString(sum[:]) + "  " + filepath.Base(path), nil
}

// FakeGetter beantwoordt de master-webserver: alle Hosts zijn master en ALIVE tserver, of Err.
type FakeGetter struct {
	Hosts []string
	Err   error
}

// Get geeft het masters- of tablet-servers-antwoord (aan de URL te herkennen).
func (g *FakeGetter) Get(_ context.Context, url string) ([]byte, error) {
	if g.Err != nil {
		return nil, g.Err
	}
	if strings.Contains(url, "/masters") {
		parts := make([]string, 0, len(g.Hosts))
		for _, h := range g.Hosts {
			parts = append(parts, fmt.Sprintf(`{"registration":{"private_rpc_addresses":[{"host":%q,"port":7100}]},"role":"FOLLOWER"}`, h))
		}
		return []byte(`{"masters":[` + strings.Join(parts, ",") + `]}`), nil
	}
	parts := make([]string, 0, len(g.Hosts))
	for _, h := range g.Hosts {
		parts = append(parts, fmt.Sprintf(`%q:{"status":"ALIVE"}`, h+":9100"))
	}
	return []byte(`{"":{` + strings.Join(parts, ",") + `}}`), nil
}

// FakeSQL is een nep-YSQL: Exists is waar zodra er minstens één statement is uitgevoerd.
type FakeSQL struct {
	mu    sync.Mutex
	Execs []string
	Err   error
}

// Exec registreert query.
func (f *FakeSQL) Exec(_ context.Context, _, query string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.Err != nil {
		return f.Err
	}
	f.Execs = append(f.Execs, query)
	return nil
}

// Exists is true na het eerste uitgevoerde statement.
func (f *FakeSQL) Exists(_ context.Context, _, _ string, _ ...any) (bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.Execs) > 0, nil
}
