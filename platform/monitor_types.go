package platform

import (
	"context"
	"sync"
	"time"
)

// Pinger is het enige wat de monitoring van Redis nodig heeft. KeyValueStore voldoet er al aan;
// een unit-test geeft een nep-implementatie.
type Pinger interface {
	Ping(ctx context.Context) error
}

// Namen van de metrics.
const (
	MetricRequests   = "http_requests_total"
	MetricDuration   = "http_request_duration_seconds"
	MetricRateLimit  = "fosyx_ratelimit_rejections_total"
	MetricAuditWrite = "fosyx_audit_writes_total"
	MetricEdition    = "fosyx_edition_info"
	MetricNodes      = "fosyx_nodes_max"
	MetricOutbox     = "fosyx_outbox_items"
)

// DefaultBuckets zijn de duurgrenzen (seconden) van het verzoek-histogram.
var DefaultBuckets = []float64{0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1, 2.5, 5, 10}

// Labels zijn de labels van één reeks (naam -> waarde).
type Labels map[string]string

type metricMeta struct{ help, kind string }

// series is één reeks. Counter/gauge gebruiken value; een histogram gebruikt buckets (NIET cumulatief,
// één teller per grens uit Registry.bounds, plus een laatste voor alles daarboven), sum en count.
type series struct {
	labels  Labels
	value   float64
	buckets []uint64
	sum     float64
	count   uint64
}

// Registry bewaart metrics en schrijft ze in Prometheus-tekstformaat (0.0.4). Veilig voor gelijktijdig gebruik.
// data: metricnaam -> labelKey -> reeks.
type Registry struct {
	mu     sync.Mutex
	bounds []float64
	meta   map[string]metricMeta
	data   map[string]map[string]*series
}

// ReadyBody is het antwoord van GET /readyz: "status" plus per onderdeel "ok" of "down".
type ReadyBody map[string]string

// StatusView is het antwoord van GET /api/v1/status (publiek, zonder adressen of sleutels).
type StatusView struct {
	Status     string            `json:"status"` // ok | degraded
	Version    string            `json:"version"`
	Components map[string]string `json:"components"` // api, redis, bus: ok | down
}

// Monitor bundelt de monitoring: registry, controles en middleware.
type Monitor struct {
	Reg     *Registry
	Redis   Pinger      // nil = redis "down"
	BusUp   func() bool // nil = bus "down"
	Now     func() time.Time
	Version string
	Timeout time.Duration // per controle-ronde
	// Collectors vullen gauges vlak voor elke scrape van /metrics.
	Collectors []func(ctx context.Context, r *Registry)
}
