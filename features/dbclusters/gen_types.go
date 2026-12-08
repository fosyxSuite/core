// Code gegenereerd door DevTeam2 uit spec.yaml. NIET MET DE HAND WIJZIGEN: pas de spec aan.

package dbclusters

import (
	"errors"
	"time"
)

// Cluster is een rij uit de tabel db_clusters.
type Cluster struct {
	ID                int64     `json:"id" db:"id"`
	TenantID          int64     `json:"tenant_id" db:"tenant_id"`
	Name              string    `json:"name" db:"name"`
	NameLower         string    `json:"name_lower" db:"name_lower"`
	Version           string    `json:"version" db:"version"`
	NodeCount         int       `json:"node_count" db:"node_count"`
	ReplicationFactor int       `json:"replication_factor" db:"replication_factor"`
	Status            string    `json:"status" db:"status"`
	OwnerToken        string    `json:"owner_token" db:"owner_token"`
	Database          string    `json:"database_name" db:"database_name"`
	DBUser            string    `json:"db_user" db:"db_user"`
	PasswordCipher    string    `json:"password_cipher" db:"password_cipher"`
	CreatedAt         time.Time `json:"created_at" db:"created_at"`
	UpdatedAt         time.Time `json:"updated_at" db:"updated_at"`
}

// Node is een rij uit de tabel db_nodes.
type Node struct {
	ID          int64     `json:"id" db:"id"`
	ClusterID   int64     `json:"cluster_id" db:"cluster_id"`
	Seq         int       `json:"seq" db:"seq"`
	ProxmoxNode string    `json:"proxmox_node" db:"proxmox_node"`
	ContainerID int       `json:"container_id" db:"container_id"`
	IP          string    `json:"ip" db:"ip"`
	VCPU        int       `json:"vcpu" db:"vcpu"`
	MemoryMB    int       `json:"memory_mb" db:"memory_mb"`
	DiskGB      int       `json:"disk_gb" db:"disk_gb"`
	Status      string    `json:"status" db:"status"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
}

// ListClustersRequest is de invoer van GET /api/v1/databases/clusters.
type ListClustersRequest struct {
	Limit int   // query ?limit=
	After int64 // query ?after=
}

// GetClusterRequest is de invoer van GET /api/v1/databases/clusters/{id}.
type GetClusterRequest struct {
	ID int64 // pad
}

// StartClusterRequest is de invoer van POST /api/v1/databases/clusters/{id}/start.
type StartClusterRequest struct {
	ID int64 // pad
}

// StopClusterRequest is de invoer van POST /api/v1/databases/clusters/{id}/stop.
type StopClusterRequest struct {
	ID int64 // pad
}

// DeleteClusterRequest is de invoer van DELETE /api/v1/databases/clusters/{id}.
type DeleteClusterRequest struct {
	ID int64 // pad
}

// StartNodeRequest is de invoer van POST /api/v1/databases/clusters/{id}/nodes/{node}/start.
type StartNodeRequest struct {
	ID   int64 // pad
	Node int64 // pad
}

// StopNodeRequest is de invoer van POST /api/v1/databases/clusters/{id}/nodes/{node}/stop.
type StopNodeRequest struct {
	ID   int64 // pad
	Node int64 // pad
}

// CreateClusterDatabaseRequest is de invoer van POST /api/v1/databases/clusters/{id}/databases.
type CreateClusterDatabaseRequest struct {
	ID   int64               // pad
	Body CreateDatabaseInput // JSON-body
}

// Fouten van deze feature; de handler zet ze om naar de HTTP-status uit de spec.
var (
	ErrInvalidClusterName       = errors.New("invalid cluster name")
	ErrClusterExists            = errors.New("cluster name already exists")
	ErrInvalidTransition        = errors.New("invalid status transition")
	ErrHostUnreachable          = errors.New("proxmox host unreachable")
	ErrContainerAction          = errors.New("container action failed")
	ErrBadIdentifier            = errors.New("invalid database or user name")
	ErrNotRunning               = errors.New("cluster is not running")
	ErrAlreadyExists            = errors.New("database or user already exists")
	ErrDatabaseAdmin            = errors.New("database administration failed")
	ErrNotFound           error = notFoundError{}
)

// errorStatus koppelt elke fout aan zijn HTTP-status.
var errorStatus = []struct {
	err    error
	status int
}{
	{ErrInvalidClusterName, 400},
	{ErrClusterExists, 409},
	{ErrInvalidTransition, 409},
	{ErrHostUnreachable, 502},
	{ErrContainerAction, 502},
	{ErrBadIdentifier, 400},
	{ErrNotRunning, 409},
	{ErrAlreadyExists, 409},
	{ErrDatabaseAdmin, 502},
	{ErrNotFound, 404},
}

// notFoundError is ErrNotFound. Elke feature heeft er een; ze zijn voor errors.Is aan elkaar gelijk, zodat
// "niet gevonden" uit de store van een andere feature ook als ErrNotFound (404) telt.
type notFoundError struct{}

func (notFoundError) Error() string { return "not found" }

// IsNotFound markeert dit als de gedeelde niet-gevonden-fout.
func (notFoundError) IsNotFound() bool { return true }

// Is maakt errors.Is(err, X.ErrNotFound) waar voor de ErrNotFound van elke feature.
func (notFoundError) Is(target error) bool {
	t, ok := target.(interface{ IsNotFound() bool })
	return ok && t.IsNotFound()
}
