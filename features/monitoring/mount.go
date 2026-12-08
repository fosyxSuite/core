package monitoring

import (
	"context"
	"net/http"
	"os"
	"strings"
	"time"

	"fosyx-platform/features/dbhealth"
	"fosyx-platform/features/gateway"
	"fosyx-platform/features/hosts"
	"fosyx-platform/features/outbox"
	"fosyx-platform/platform"
)

// Mount koppelt GET /api/v1/monitoring met de echte bronnen en de databasehealth-endpoints met hun collector
// (dbhealth.Mount; start alleen met een echte database).
func Mount(mux *http.ServeMux, deps platform.Deps) {
	dbhealth.Mount(mux, deps, hosts.RuntimeFromEnv(os.Getenv))
	MountWith(mux, deps, DefaultRuntime(deps))
}

// MountWith koppelt de gegenereerde routes achter een middleware die rt in de context zet.
func MountWith(mux *http.ServeMux, deps platform.Deps, rt Runtime) {
	inner := http.NewServeMux()
	Register(inner, deps)
	mux.Handle("/api/v1/monitoring", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		inner.ServeHTTP(w, r.WithContext(WithRuntime(r.Context(), rt)))
	}))
}

// DefaultRuntime bouwt de echte bronnen: hosts-feature, gateway-register, HTTP-gezondheidscheck, outbox en databasestatus.
func DefaultRuntime(deps platform.Deps) Runtime {
	var hs hosts.Store = hosts.NewMemStore()
	if deps.DB != nil {
		hs = hosts.NewSQLStore(deps.DB)
	}
	henv := hosts.Env{Store: hs, Now: deps.Now, Events: deps.Events, Deps: deps}
	return Runtime{
		Source: LiveSource{Env: henv, RT: hosts.RuntimeFromEnv(os.Getenv), KV: deps.KV},
		Prober: HTTPProber{Client: &http.Client{Timeout: ProbeTimeout}},
		Emit:   OutboxEmitter{Now: deps.Now},
		DB:     dbhealth.NewStatusSource(deps),
	}
}

var internalAdmin = platform.Principal{Username: "monitoring", Role: "admin"}

// LiveSource leest hosts en containers via de acties van de hosts-feature en modules uit het gateway-register.
type LiveSource struct {
	Env hosts.Env
	RT  hosts.Runtime
	KV  platform.KeyValueStore
}

// Hosts geeft de geregistreerde hosts.
func (s LiveSource) Hosts(ctx context.Context) ([]HostRef, error) {
	list, err := hosts.ListHosts(ctx, s.Env, internalAdmin, hosts.ListHostsRequest{})
	if err != nil {
		return nil, err
	}
	out := make([]HostRef, 0, len(list))
	for _, h := range list {
		out = append(out, HostRef{ID: h.ID, Naam: h.Naam})
	}
	return out, nil
}

// Containers geeft de containers van een host (fout = onbereikbaar).
func (s LiveSource) Containers(ctx context.Context, hostID int64) ([]hosts.Container, error) {
	ctx = hosts.WithRuntime(ctx, s.RT)
	return hosts.ListContainers(ctx, s.Env, internalAdmin, hosts.ListContainersRequest{ID: hostID})
}

// Modules geeft de apps uit het gateway-register.
func (s LiveSource) Modules(ctx context.Context) ([]ModuleRef, error) {
	apps, err := gateway.LoadApps(ctx, s.KV)
	if err != nil {
		return nil, err
	}
	out := make([]ModuleRef, 0, len(apps))
	for _, a := range apps {
		out = append(out, ModuleRef{Name: a.Name, Upstream: a.Upstream, Version: a.Version})
	}
	return out, nil
}

// HTTPProber vraagt <upstream>/health: 2xx is gezond, alles anders (ook een fout) niet gezond.
type HTTPProber struct{ Client *http.Client }

// Health meet de gezondheid van m; zonder upstream is die onbekend.
func (p HTTPProber) Health(ctx context.Context, m ModuleRef) string {
	if strings.TrimSpace(m.Upstream) == "" {
		return HealthUnknown
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, strings.TrimRight(m.Upstream, "/")+"/health", nil)
	if err != nil {
		return HealthUnknown
	}
	resp, err := p.Client.Do(req)
	if err != nil {
		return HealthUnhealthy
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		return HealthHealthy
	}
	return HealthUnhealthy
}

// OutboxEmitter zet berichten in de outbox van dit proces.
type OutboxEmitter struct{ Now func() time.Time }

// Emit voegt het bericht toe aan de actieve outbox-wachtrij.
func (e OutboxEmitter) Emit(ctx context.Context, tenant, topic string, payload []byte) error {
	_, err := outbox.NewWriter(outbox.CurrentQueue(), e.Now).Add(ctx, tenant, topic, payload)
	return err
}
