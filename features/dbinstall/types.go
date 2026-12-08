package dbinstall

import (
	"context"
	"time"

	"fosyx-platform/features/dbpct"
	"fosyx-platform/features/hosts"
)

// OpTypeInstall is het operatietype van een clusterinstallatie; OpCleaned de status na opruimen.
const (
	OpTypeInstall = "db_install"
	OpCleaned     = "CLEANED"
)

// Namen van de 7 stappen, in vaste volgorde.
const (
	StepContainers = "Containers aanmaken"
	StepSystem     = "Systeeminstellingen"
	StepInstall    = "YugabyteDB installeren"
	StepFirstNode  = "Eerste node starten"
	StepJoin       = "Overige nodes joinen"
	StepHealth     = "Gezondheid controleren"
	StepDatabase   = "Database en gebruiker aanmaken"
)

// StepNames zijn de stappen in uitvoervolgorde.
var StepNames = []string{StepContainers, StepSystem, StepInstall, StepFirstNode, StepJoin, StepHealth, StepDatabase}

// Standaardwaarden voor velden die de aanvraag weglaat.
// DefaultVersion is de nieuwste versie van ybcatalog (een test bewaakt dat ze gelijk blijven).
const (
	DefaultVersion  = "2025.1.2.0-b110"
	DefaultStorage  = "local-lvm"
	DefaultBridge   = "vmbr0"
	DefaultVCPU     = 2
	DefaultMemoryMB = 4096
	DefaultDiskGB   = 20
	DefaultBaseVMID = 9000
	// MaxMessage is de maximale lengte (tekens) van een foutmelding in een operatie.
	MaxMessage = 300
)

// ClusterInput is de body van POST /api/v1/databases/clusters.
type ClusterInput struct {
	Host           int64    `json:"host"`
	Name           string   `json:"naam"`
	Nodes          int      `json:"nodes"`
	Version        string   `json:"version"`
	IdempotencyKey string   `json:"idempotency_key"`
	Storage        string   `json:"storage"`
	Bridge         string   `json:"bridge"`
	Gateway        string   `json:"gateway"`
	IPs            []string `json:"ips"` // leeg = DHCP; anders precies één CIDR per node
	VCPU           int      `json:"vcpu"`
	MemoryMB       int      `json:"memory_mb"`
	DiskGB         int      `json:"disk_gb"`
	Database       string   `json:"database"`
	User           string   `json:"user"`
	BaseVMID       int      `json:"base_vmid"` // 0 = kies automatisch
}

// InstallStarted is het antwoord (202): de operatie die de installatie uitvoert.
type InstallStarted struct {
	ID        string `json:"id"`
	ClusterID int64  `json:"cluster_id"`
	Status    string `json:"status"`
	Existing  bool   `json:"bestaand"`
}

// OperationOutcome is het antwoord van opruimen en bewaren.
type OperationOutcome struct {
	ID        string `json:"id"`
	ClusterID int64  `json:"cluster_id"`
	Status    string `json:"status"`
	Reason    string `json:"reason"`
}

// NodePlanItem is de plaatsing van één node: Seq 1.., Hostname, container-ID en IP ("dhcp" of CIDR).
type NodePlanItem struct {
	Seq      int
	Hostname string
	VMID     int
	IP       string
}

// TemplateChoice is de gekozen template: VolID (bv. "local:vztmpl/debian-12-standard_12.7-1_amd64.tar.zst").
// Download is true als hij nog gedownload moet worden naar Storage (File is de bestandsnaam).
type TemplateChoice struct {
	VolID    string
	Download bool
	Storage  string
	File     string
}

// ContainerSpec beschrijft één te maken LXC-container.
type ContainerSpec struct {
	VMID     int
	Hostname string
	Template string
	Storage  string
	Bridge   string
	IP       string // "dhcp" of CIDR
	Gateway  string
	VCPU     int
	MemoryMB int
	DiskGB   int
}

// Containers is de Proxmox-API voor containers van een Core-host (nep in tests: FakeContainers).
type Containers interface {
	// Create maakt de container en wacht op de Proxmox-taak; geeft het container-ID.
	Create(ctx context.Context, c hosts.Conn, spec ContainerSpec) (int, error)
	// Do voert op ("start" of "destroy") uit en wacht op de taak. "destroy" stopt eerst; een container die niet bestaat is geen fout.
	Do(ctx context.Context, c hosts.Conn, vmid int, op string) error
	// Wait wacht tot Proxmox-taak upid klaar is (bv. een template-download); een mislukte taak of time-out is een fout.
	Wait(ctx context.Context, c hosts.Conn, upid string, timeout time.Duration) error
}

// Exec voert toegestane pct-commando's uit; *dbpct.Executor voldoet hieraan.
type Exec interface {
	Do(ctx context.Context, conn hosts.Conn, c dbpct.Command) (dbpct.Result, error)
}

// Fetcher levert het YugabyteDB-tarball op de host (in dir) en de verwachte SHA-256 (hex, evt. "hash  bestandsnaam").
// De echte HTTPFetcher controleert zelf tegen het checksumbestand (SHA-1 of SHA-256) en geeft de SHA-256 van het
// gecontroleerde bestand terug, zodat de stap alleen nog SHA-256 vergelijkt.
type Fetcher interface {
	Fetch(ctx context.Context, version, dir string) (path, expectedSum string, err error)
}

// Getter doet een HTTP GET en geeft de body (alleen status 200 is succes).
type Getter interface {
	Get(ctx context.Context, url string) ([]byte, error)
}

// YSQL voert SQL uit op een YSQL-adres ("host:5433") als beheerder.
type YSQL interface {
	Exec(ctx context.Context, addr, query string) error
	Exists(ctx context.Context, addr, query string, args ...any) (bool, error)
}

// Sealer versleutelt en ontsleutelt geheimen (KeySealer met de Core-sleutel HOSTS_TOKEN_KEY).
type Sealer interface {
	Seal(plaintext string) (string, error)
	Open(token string) (string, error)
}
