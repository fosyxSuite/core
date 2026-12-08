package dbhealth

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"time"

	"fosyx-platform/features/dbclusters"
	"fosyx-platform/features/hosts"
	"fosyx-platform/features/outbox"
	"fosyx-platform/platform"
)

// Mount koppelt de endpoints en start (alleen met een echte database) de collector op de achtergrond.
func Mount(mux *http.ServeMux, deps platform.Deps, hostsRT hosts.Runtime) {
	rt := ProductionRuntime(deps, hostsRT)
	MountWith(mux, deps, rt)
	if deps.DB != nil {
		go Start(context.Background(), EnvFor(deps), rt)
	}
}

// MountWith koppelt ALLE routes uit Routes achter een middleware die rt in de context zet (ook voor tests).
func MountWith(mux *http.ServeMux, deps platform.Deps, rt Runtime) {
	inner := http.NewServeMux()
	Register(inner, deps)
	h := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		inner.ServeHTTP(w, r.WithContext(WithRuntime(r.Context(), rt)))
	})
	for _, p := range Routes {
		mux.Handle(p, h)
	}
}

// EnvFor bouwt de Env van dbhealth uit deps (SQL-opslag met database, anders geheugen).
func EnvFor(deps platform.Deps) Env {
	var st Store = NewMemStore()
	if deps.DB != nil {
		st = NewSQLStore(deps.DB)
	}
	now := deps.Now
	if now == nil {
		now = time.Now
	}
	return Env{Store: st, Now: now, Events: deps.Events, Deps: deps}
}

// ProductionRuntime bouwt de echte koppelingen: clusteropslag, Core-host, HTTP en outbox.
func ProductionRuntime(deps platform.Deps, hostsRT hosts.Runtime) Runtime {
	var cs dbclusters.Store = dbclusters.NewMemStore()
	var hs hosts.Store = hosts.NewMemStore()
	if deps.DB != nil {
		cs = dbclusters.NewSQLStore(deps.DB)
		hs = hosts.NewSQLStore(deps.DB)
	}
	now := deps.Now
	if now == nil {
		now = time.Now
	}
	return Runtime{
		Clusters: cs,
		Hosts:    CoreHosts{Store: hs, RT: hostsRT},
		HTTP:     HTTPGetter{Client: &http.Client{Timeout: ClusterTimeout}},
		Emit:     OutboxEmitter{Now: now},
	}
}

// Start draait de collector tot ctx stopt: meting elke Interval, opruimen elke PurgeEvery.
func Start(ctx context.Context, env Env, rt Runtime) {
	tick := time.NewTicker(Interval)
	purge := time.NewTicker(PurgeEvery)
	defer tick.Stop()
	defer purge.Stop()
	log.Printf("dbhealth: collector gestart")
	(&Collector{Env: env, RT: rt}).Run(ctx, tick.C, purge.C)
}

// CoreHosts geeft de containers van de (eerste) Core-host via de hosts-adapter.
type CoreHosts struct {
	Store hosts.Store
	RT    hosts.Runtime
}

// Containers leest de containers van de geregistreerde host; zonder host of bij een fout volgt een fout (geen token in de fout).
func (g CoreHosts) Containers(ctx context.Context) ([]hosts.Container, error) {
	hs, err := g.Store.ListHost(ctx, 1, 0)
	if err != nil {
		return nil, err
	}
	if len(hs) == 0 {
		return nil, errors.New("dbhealth: geen host geregistreerd")
	}
	conn, err := hosts.ConnFor(g.RT, hs[0])
	if err != nil {
		return nil, errors.New("dbhealth: hostverbinding niet beschikbaar")
	}
	return g.RT.Adapter.Containers(ctx, conn)
}

// HTTPGetter is een Getter met een http.Client.
type HTTPGetter struct{ Client *http.Client }

// Get geeft de body (hoogstens 4 MB) bij status 200, anders een fout.
func (g HTTPGetter) Get(ctx context.Context, url string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	resp, err := g.Client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("status %d", resp.StatusCode)
	}
	return io.ReadAll(io.LimitReader(resp.Body, 4<<20))
}

// OutboxEmitter zet berichten in de outbox van dit proces.
type OutboxEmitter struct{ Now func() time.Time }

// Emit voegt het bericht toe aan de actieve outbox-wachtrij.
func (e OutboxEmitter) Emit(ctx context.Context, tenant, topic string, payload []byte) error {
	_, err := outbox.NewWriter(outbox.CurrentQueue(), e.Now).Add(ctx, tenant, topic, payload)
	return err
}

// StatusSource levert de actuele databasestatus aan Core-monitoring.
type StatusSource struct {
	Env Env
	RT  Runtime
}

// NewStatusSource bouwt een StatusSource uit deps (alleen clusteropslag en dbhealth-opslag nodig).
func NewStatusSource(deps platform.Deps) StatusSource {
	var cs dbclusters.Store = dbclusters.NewMemStore()
	if deps.DB != nil {
		cs = dbclusters.NewSQLStore(deps.DB)
	}
	return StatusSource{Env: EnvFor(deps), RT: Runtime{Clusters: cs}}
}

// DBClusters geeft de clusters met nodestatus van tenantID.
func (s StatusSource) DBClusters(ctx context.Context, tenantID int64) ([]ClusterStatus, error) {
	return TenantStatuses(ctx, s.Env, s.RT, tenantID)
}

var _ = os.Getenv // (os blijft beschikbaar voor toekomstige instellingen)
