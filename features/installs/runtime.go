package installs

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"sync"
	"time"

	"fosyx-platform/features/hosts"
	"fosyx-platform/features/modules"
	"fosyx-platform/platform"
)

// Queue is de wachtrij van installatie-id's (Redis in productie).
type Queue interface {
	Push(ctx context.Context, id int64) error
	// Pop haalt het oudste id weg; ok is false bij een lege wachtrij.
	Pop(ctx context.Context) (id int64, ok bool, err error)
}

// Runtime is wat acties en werker naast Env nodig hebben. De mount-laag zet hem per verzoek in de context.
type Runtime struct {
	Hosts   hosts.Store   // geregistreerde Proxmox-host(s)
	HostsRT hosts.Runtime // sleutel om het token te ontsleutelen (Adapter wordt niet gebruikt)
	Modules modules.Store // tabel installed_modules (installatiestatus van de module)
	Prov    Provisioner
	Queue   Queue
	Probe   func(ctx context.Context, target string) error // GET /health; nil bij HTTP 200
	Sleep   func(ctx context.Context, d time.Duration) error
	Spec    SpecDefaults
	ModDB   ModDB // eigen database per module; nil = geen database aanmaken
	// PushEnv zet content als env-bestand in de container (vóór Start); alleen nodig met ModDB.
	PushEnv func(ctx context.Context, c hosts.Conn, vmid int64, content string) error
}

type runtimeKey struct{}

// WithRuntime geeft een context met rt (ook voor tests).
func WithRuntime(ctx context.Context, rt Runtime) context.Context {
	return context.WithValue(ctx, runtimeKey{}, rt)
}

// needRuntime haalt de Runtime uit ctx; zonder runtime of provisioner volgt een interne fout (500).
func needRuntime(ctx context.Context) (Runtime, error) {
	rt, ok := ctx.Value(runtimeKey{}).(Runtime)
	if !ok || rt.Prov == nil || rt.Hosts == nil || rt.Queue == nil {
		return Runtime{}, errors.New("installs: runtime ontbreekt")
	}
	return rt, nil
}

// startMu maakt "controleer of er al een installatie is" en "maak de installatie" één ondeelbare stap (StartInstall).
var startMu sync.Mutex

// KVQueue is de wachtrij op een platform.KeyValueStore (Redis; MemoryKV in tests): een lijst onder QueueKey.
type KVQueue struct {
	KV platform.KeyValueStore
}

// Push zet id achteraan. Zonder KV een fout.
func (q KVQueue) Push(ctx context.Context, id int64) error {
	if q.KV == nil {
		return errors.New("installs: geen wachtrij (Redis) beschikbaar")
	}
	_, err := q.KV.RPush(ctx, QueueKey, strconv.FormatInt(id, 10))
	return err
}

// Pop haalt het voorste id weg. Lege wachtrij (of geen KV): ok=false. Een onleesbaar item geeft een fout (het item is dan weg).
func (q KVQueue) Pop(ctx context.Context) (int64, bool, error) {
	if q.KV == nil {
		return 0, false, nil
	}
	s, err := q.KV.LPop(ctx, QueueKey)
	if errors.Is(err, platform.ErrKeyNotFound) {
		return 0, false, nil
	}
	if err != nil {
		return 0, false, err
	}
	id, err := strconv.ParseInt(s, 10, 64)
	if err != nil || id <= 0 {
		return 0, false, fmt.Errorf("installs: ongeldig wachtrij-item %q", s)
	}
	return id, true, nil
}

// SleepCtx wacht d of tot ctx klaar is (dan ctx.Err()).
func SleepCtx(ctx context.Context, d time.Duration) error {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}

// HTTPProbe geeft een Probe die GET target doet met client en alleen bij HTTP 200 slaagt.
func HTTPProbe(client *http.Client) func(ctx context.Context, target string) error {
	return func(ctx context.Context, target string) error {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
		if err != nil {
			return err
		}
		resp, err := client.Do(req)
		if err != nil {
			return err
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			return fmt.Errorf("/health gaf status %d", resp.StatusCode)
		}
		return nil
	}
}

// SpecDefaultsFromEnv leest PROXMOX_TEMPLATE_STORAGE, PROXMOX_ROOTFS_STORAGE en PROXMOX_BRIDGE (leeg = standaard in BuildSpec).
func SpecDefaultsFromEnv(getenv func(string) string) SpecDefaults {
	return SpecDefaults{
		TemplateStorage: getenv("PROXMOX_TEMPLATE_STORAGE"),
		RootfsStorage:   getenv("PROXMOX_ROOTFS_STORAGE"),
		Bridge:          getenv("PROXMOX_BRIDGE"),
	}
}
