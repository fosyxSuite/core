package dbclusters

// Clusterstatussen.
const (
	StatusProvisioning = "PROVISIONING"
	StatusRunning      = "RUNNING"
	StatusDegraded     = "DEGRADED"
	StatusStopped      = "STOPPED"
	StatusFailed       = "FAILED"
	StatusDeleting     = "DELETING"
)

// Nodestatussen (NodeRunning en NodeStopped zijn gelijk aan de clusterstatussen; een node kan ook PENDING zijn).
const (
	NodePending = "PENDING"
	NodeRunning = "RUNNING"
	NodeStopped = "STOPPED"
)

// Containeracties.
const (
	OpStart  = "start"
	OpStop   = "stop"
	OpDelete = "delete"
)

// Provisioning: YSQL-poort, lengte en alfabet van gegenereerde wachtwoorden (geen tekens die quoting nodig hebben).
const (
	YSQLPort         = 5433
	PasswordLen      = 24
	PasswordAlphabet = "ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnpqrstuvwxyz23456789"
)

// Paginagroottes van de lijst.
const (
	DefaultLimit = 50
	MaxLimit     = 200
)

// ClusterView is een cluster zonder geheimen. CreatedAt is RFC3339 in UTC.
type ClusterView struct {
	ID                int64  `json:"id"`
	Name              string `json:"name"`
	Version           string `json:"version"`
	NodeCount         int    `json:"nodeCount"`
	ReplicationFactor int    `json:"replicationFactor"`
	Status            string `json:"status"`
	Owner             string `json:"owner"`
	Database          string `json:"database"`
	User              string `json:"user"`
	CreatedAt         string `json:"createdAt"`
}

// NodeView is een node met plaatsing.
type NodeView struct {
	ID          int64  `json:"id"`
	Seq         int    `json:"seq"`
	ProxmoxNode string `json:"proxmoxNode"`
	ContainerID int    `json:"containerId"`
	IP          string `json:"ip"`
	VCPU        int    `json:"vcpu"`
	MemoryMB    int    `json:"memoryMb"`
	DiskGB      int    `json:"diskGb"`
	Status      string `json:"status"`
}

// ClusterPage is één pagina uit de lijst; Next is "" als er geen volgende pagina is.
type ClusterPage struct {
	Items []ClusterView `json:"items"`
	Next  string        `json:"next"`
}

// ClusterDetail is een cluster met zijn nodes (nooit null).
type ClusterDetail struct {
	ClusterView
	Nodes []NodeView `json:"nodes"`
}

// LifecycleResult is het antwoord op start/stop van een cluster.
type LifecycleResult struct {
	ClusterID int64  `json:"clusterId"`
	Status    string `json:"status"`
}

// NodeLifecycleResult is het antwoord op start/stop van één node.
type NodeLifecycleResult struct {
	ClusterID     int64  `json:"clusterId"`
	NodeID        int64  `json:"nodeId"`
	NodeStatus    string `json:"nodeStatus"`
	ClusterStatus string `json:"clusterStatus"`
}

// CreateDatabaseInput is de invoer om een database met eigenaar aan te maken.
type CreateDatabaseInput struct {
	Database string `json:"database"`
	User     string `json:"user"`
}

// DatabaseCredentials is het antwoord op het aanmaken van een database; het wachtwoord staat alleen hier.
type DatabaseCredentials struct {
	Database string `json:"database"`
	User     string `json:"user"`
	Password string `json:"password"`
	Host     string `json:"host"`
	Port     int    `json:"port"`
}
