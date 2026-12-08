package edition

import (
	"context"
	"crypto/rand"
	"log"
	"os"
	"strings"
	"sync/atomic"
	"time"

	"fosyx-platform/features/license"
	"fosyx-platform/platform"
)

var current atomic.Pointer[Runtime]

// SetRuntime zet de runtime die de acties gebruiken (nil = CE zonder activatiemogelijkheid).
func SetRuntime(rt *Runtime) { current.Store(rt) }

func currentRuntime() *Runtime { return current.Load() }

func nodeID() string {
	if id := strings.TrimSpace(os.Getenv("NODE_ID")); id != "" {
		return id
	}
	if h, err := os.Hostname(); err == nil && h != "" {
		return h
	}
	return "node"
}

// Start zet de runtime op: publieke sleutel via resolveKeys (LICENSE_PUBLIC_KEY, ingebouwde sleutel, afgeleid van
// LICENSE_PRIVATE_KEY, of in testmodus een tijdelijk paar), Redis-ledenlijst als deps.KV gezet is (anders geheugen),
// een eventuele LICENSE_KEY uit de omgeving, en de heartbeat-lus tot ctx eindigt. In testmodus werken ook de vaste
// testsleutels (testkeys.go). Mislukt iets, dan volgt een waarschuwing en blijft de editie CE; de server stopt nooit.
func Start(ctx context.Context, deps platform.Deps) {
	now := deps.Now
	if now == nil {
		now = time.Now
	}
	testMode := isTestMode(os.Getenv)
	pub, gen, err := resolveKeys(os.Getenv("LICENSE_PUBLIC_KEY"), license.BuiltinPublicKey,
		os.Getenv("LICENSE_PRIVATE_KEY"), testMode, rand.Reader, osReadFile)
	if err != nil {
		log.Printf("waarschuwing: editie blijft CE, geen bruikbare publieke sleutel: %v", err)
		pub = nil
	}
	if gen != "" {
		os.Setenv("LICENSE_PRIVATE_KEY", gen)
		log.Printf("testmodus: tijdelijk licentiesleutelpaar aangemaakt (alleen geldig tot herstart)")
	}
	var members ClusterMembership = NewMemMembership(now, NodeTTL)
	if deps.KV != nil {
		members = NewRedisMembership(deps.KV, NodeTTL)
	}
	mgr := NewManager(nodeID(), members, now)
	SetRuntime(&Runtime{Manager: mgr, Pub: pub, TestMode: testMode})
	applyEnvKey(ctx, mgr, pub, now)
	go heartbeat(ctx, mgr)
}

func applyEnvKey(ctx context.Context, mgr *Manager, pub []byte, now func() time.Time) {
	key := strings.TrimSpace(os.Getenv("LICENSE_KEY"))
	if key == "" {
		return
	}
	payload, err := EvaluateKey(key, pub, now())
	if err != nil {
		log.Printf("waarschuwing: LICENSE_KEY afgewezen, editie blijft CE: %v", err)
		return
	}
	if err := mgr.Activate(ctx, payload); err != nil {
		log.Printf("waarschuwing: clusteraanmelding mislukt, node draait standalone: %v", err)
	}
}

func heartbeat(ctx context.Context, mgr *Manager) {
	t := time.NewTicker(HeartbeatInterval)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			if err := mgr.Tick(ctx); err != nil {
				log.Printf("waarschuwing: editie-heartbeat mislukt: %v", err)
			}
		}
	}
}
