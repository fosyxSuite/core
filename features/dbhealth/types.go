package dbhealth

import (
	"time"

	"fosyx-platform/features/hosts"
)

// Tijden en grenzen.
const (
	Interval        = 15 * time.Second // verversing
	ClusterTimeout  = 12 * time.Second // maximale tijd voor het meten van één cluster (< Interval)
	Retention       = 24 * time.Hour   // bewaartermijn van metingen
	PurgeEvery      = 5 * time.Minute  // hoe vaak PurgeOld draait
	PurgeBatch      = 500              // rijen per opruimbatch
	MaxTrendBuckets = 26               // hoogstens zoveel uurbuckets per trendaanvraag
	BucketLayout    = "2006-01-02T15"  // uurbucket in UTC
	MasterPort      = 7000             // YugabyteDB-master webserver
	TserverPort     = 9000             // tserver webserver
	TserversPath    = "/api/v1/tablet-servers"
	MastersPath     = "/api/v1/masters"
	MetricsPath     = "/metrics"
)

// Nodestatussen.
const (
	NodeUp        = "UP"        // container draait en tserver is ALIVE
	NodeDown      = "DOWN"      // container is gestopt
	NodeUnhealthy = "UNHEALTHY" // container draait, maar tserver niet ALIVE of master onbereikbaar
	NodeUnknown   = "UNKNOWN"   // Proxmox gaf geen antwoord (of nog geen meting)
)

// Onderwerp en bron van de events: fosyx.<tenant>.core.dbhealth.<actie>.
const (
	TopicApp      = "core"
	TopicEntity   = "dbhealth"
	ActionNode    = "node-changed"
	ActionCluster = "cluster-changed"
	EventSource   = "/fosyx/core/dbhealth"
	ScopeNode     = "node"
	ScopeCluster  = "cluster"
)

// TserverStat is wat de master over één tserver zegt.
type TserverStat struct {
	Alive   bool
	Leaders int // user- plus system-tablets waarvan deze tserver leider is
}

// MasterView is het resultaat van het bevragen van de masters van één cluster.
type MasterView struct {
	Reachable bool                   // minstens één master gaf een geldig tablet-servers-antwoord
	Stats     map[string]TserverStat // per host (zonder poort)
	Roles     map[string]string      // per host: LEADER of FOLLOWER
}

// NodeProbe is het resultaat van het meten van één node via Proxmox en tserver-metrics.
// PVEErr = Proxmox gaf geen bruikbaar antwoord. Een container die niet in de lijst staat heeft Container.Status "".
type NodeProbe struct {
	Container hosts.Container
	PVEErr    bool
	Tablets   int // aantal tablets volgens tserver /metrics (0 als onbekend)
}

// SampleInput is alles wat nodig is om één Sample te maken. CPU komt uit Container.CPUPct (procenten).
type SampleInput struct {
	TenantID  int64
	ClusterID int64
	NodeID    int64
	At        time.Time
	State     string // NodeUp, NodeDown, ...
	Role      string // LEADER, FOLLOWER of leeg
	Container hosts.Container
	Leaders   int
	Tablets   int
}

// NodeHealth is de laatste meting van één node (geheugen en schijf in bytes).
type NodeHealth struct {
	NodeID      int64   `json:"nodeId"`
	Seq         int     `json:"seq"`
	IP          string  `json:"ip"`
	ProxmoxNode string  `json:"proxmoxNode"`
	ContainerID int     `json:"containerId"`
	Status      string  `json:"status"`
	MasterRole  string  `json:"masterRole"`
	CPUPercent  float64 `json:"cpuPercent"`
	MemUsed     int64   `json:"memUsed"`
	MemFree     int64   `json:"memFree"`
	MemTotal    int64   `json:"memTotal"`
	DiskUsed    int64   `json:"diskUsed"`
	DiskFree    int64   `json:"diskFree"`
	DiskTotal   int64   `json:"diskTotal"`
	Leaders     int     `json:"tabletLeaders"`
	Tablets     int     `json:"tablets"`
	SampledAt   string  `json:"sampledAt"` // RFC3339 UTC; leeg zonder meting
}

// ClusterHealth is de gezondheid van een cluster in de laatste meting. Nodes is nooit null.
type ClusterHealth struct {
	ClusterID int64        `json:"clusterId"`
	Status    string       `json:"status"`
	Nodes     []NodeHealth `json:"nodes"`
	SampledAt string       `json:"sampledAt"`
}

// TrendPoint is één punt in de trend van een node.
type TrendPoint struct {
	NodeID     int64   `json:"nodeId"`
	At         string  `json:"at"` // RFC3339 UTC
	Status     string  `json:"status"`
	CPUPercent float64 `json:"cpuPercent"`
	MemUsed    int64   `json:"memUsed"`
	MemTotal   int64   `json:"memTotal"`
	DiskUsed   int64   `json:"diskUsed"`
	DiskTotal  int64   `json:"diskTotal"`
	Leaders    int     `json:"tabletLeaders"`
}

// TrendPage is één uurbucket aan trendpunten; Next is de cursor (laatst geleverde bucket; leeg = geen volgende pagina).
type TrendPage struct {
	Items []TrendPoint `json:"items"`
	Next  string       `json:"next"`
}

// NodeBrief is de actuele status van één node (voor Core-monitoring).
type NodeBrief struct {
	NodeID int64  `json:"nodeId"`
	Seq    int    `json:"seq"`
	Status string `json:"status"`
}

// ClusterStatus is de actuele clusterstatus met nodestatussen (voor Core-monitoring). Nodes is nooit null.
type ClusterStatus struct {
	ID     int64       `json:"id"`
	Name   string      `json:"name"`
	Status string      `json:"status"`
	Nodes  []NodeBrief `json:"nodes"`
}

// StatusChange is een statuswijziging van een node (Scope ScopeNode) of cluster (Scope ScopeCluster; NodeID 0).
type StatusChange struct {
	Tenant      string
	ClusterID   int64
	ClusterName string
	NodeID      int64
	NodeSeq     int
	Scope       string
	Old         string
	New         string
	At          time.Time
}

// ChangeData is de data van het CloudEvent.
type ChangeData struct {
	Tenant    string    `json:"tenant"`
	ClusterID int64     `json:"clusterId"`
	Cluster   string    `json:"cluster"`
	NodeID    int64     `json:"nodeId,omitempty"`
	Node      int       `json:"node,omitempty"` // volgnummer (seq)
	Scope     string    `json:"scope"`
	OldStatus string    `json:"oldStatus"`
	NewStatus string    `json:"newStatus"`
	At        time.Time `json:"at"`
}
