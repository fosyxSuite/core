package monitoring

import (
	"context"
	"time"

	"fosyx-platform/features/dbhealth"
	"fosyx-platform/features/hosts"
)

// Containerstatus, gezondheid en hoststatus zoals ze in de API staan.
const (
	ContainerRunning = "running"
	ContainerStopped = "stopped"
	ContainerUnknown = "unknown"

	HealthHealthy   = "healthy"
	HealthUnhealthy = "unhealthy"
	HealthUnknown   = "unknown"

	HostOnline      = "online"
	HostUnreachable = "onbereikbaar"
)

// Onderwerp en bron van de events: fosyx.<tenant>.core.monitoring.<actie>.
const (
	TopicApp        = "core"
	TopicEntity     = "monitoring"
	ActionUnhealthy = "unhealthy"
	ActionRecovered = "recovered"
	EventSource     = "/fosyx/core/monitoring"
	DefaultTenant   = "default"
)

// Time-outs: per host (alle containers) en per gezondheidscheck.
const (
	HostTimeout  = 12 * time.Second
	ProbeTimeout = 3 * time.Second
)

// HostRef is een geregistreerde host.
type HostRef struct {
	ID   int64  `json:"id"`
	Naam string `json:"naam"`
}

// ModuleRef is een geregistreerde module (gateway-register).
type ModuleRef struct {
	Name     string
	Upstream string
	Version  string
}

// AppStatus is één applicatie (container) op een host.
type AppStatus struct {
	Naam             string  `json:"naam"`
	Containerstatus  string  `json:"containerstatus"`
	Gezondheid       string  `json:"gezondheid"`
	CPUProcent       float64 `json:"cpu_procent"`
	GeheugenGebruikt uint64  `json:"geheugen_gebruikt"`
	GeheugenTotaal   uint64  `json:"geheugen_totaal"`
	SchijfGebruikt   uint64  `json:"schijf_gebruikt"`
	SchijfTotaal     uint64  `json:"schijf_totaal"`
	Versie           string  `json:"versie"`
	NietGezond       bool    `json:"niet_gezond"`
}

// HostMonitor is een host met zijn applicaties. Status is HostOnline of HostUnreachable.
// Databases bevat de databaseclusters van de eigen tenant met actuele cluster- en nodestatus (nooit null na AttachDatabases).
type HostMonitor struct {
	ID          int64                    `json:"id"`
	Naam        string                   `json:"naam"`
	Status      string                   `json:"status"`
	Applicaties []AppStatus              `json:"applicaties"`
	Databases   []dbhealth.ClusterStatus `json:"databases"`
}

// StatusChange is een overgang van gezond naar niet gezond of terug (Old/New zijn HealthHealthy of HealthUnhealthy).
type StatusChange struct {
	Tenant string
	Host   HostRef
	App    string
	Versie string
	Old    string
	New    string
	At     time.Time
}

// ChangeData is de data van het CloudEvent.
type ChangeData struct {
	Host         HostRef   `json:"host"`
	Applicatie   string    `json:"applicatie"`
	Tenant       string    `json:"tenant"`
	Versie       string    `json:"versie,omitempty"`
	OudeStatus   string    `json:"oude_status"`
	NieuweStatus string    `json:"nieuwe_status"`
	Tijdstip     time.Time `json:"tijdstip"`
}

// Source levert de gegevens van hosts en modules.
type Source interface {
	Hosts(ctx context.Context) ([]HostRef, error)
	// Containers geeft de containers van een host; een fout betekent: host onbereikbaar.
	Containers(ctx context.Context, hostID int64) ([]hosts.Container, error)
	Modules(ctx context.Context) ([]ModuleRef, error)
}

// Prober meet de gezondheid van een geregistreerde module: HealthHealthy, HealthUnhealthy of HealthUnknown.
type Prober interface {
	Health(ctx context.Context, m ModuleRef) string
}

// Emitter publiceert een bericht (CloudEvent-JSON) via de outbox.
type Emitter interface {
	Emit(ctx context.Context, tenant, topic string, payload []byte) error
}

// DBSource levert de databaseclusters van een tenant met cluster- en nodestatus (dbhealth.StatusSource). Optioneel.
type DBSource interface {
	DBClusters(ctx context.Context, tenantID int64) ([]dbhealth.ClusterStatus, error)
}
