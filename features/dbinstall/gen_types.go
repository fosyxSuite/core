// Code gegenereerd door DevTeam2 uit spec.yaml. NIET MET DE HAND WIJZIGEN: pas de spec aan.

package dbinstall

import (
	"errors"
	"time"
)

// InstallJob is een rij uit de tabel db_install_jobs.
type InstallJob struct {
	ID          int64     `json:"id" db:"id"`
	TenantID    int64     `json:"tenant_id" db:"tenant_id"`
	HostID      int64     `json:"host_id" db:"host_id"`
	ClusterID   int64     `json:"cluster_id" db:"cluster_id"`
	OperationID string    `json:"operation_id" db:"operation_id"`
	IdemKey     string    `json:"idem_key" db:"idem_key"`
	NameLower   string    `json:"name_lower" db:"name_lower"`
	Storage     string    `json:"storage" db:"storage"`
	Bridge      string    `json:"bridge" db:"bridge"`
	Gateway     string    `json:"gateway" db:"gateway"`
	IPs         string    `json:"ips" db:"ips"`
	BaseVMID    int       `json:"base_vmid" db:"base_vmid"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
}

// CreateClusterRequest is de invoer van POST /api/v1/databases/clusters.
type CreateClusterRequest struct {
	Body ClusterInput // JSON-body
}

// CleanupOperationRequest is de invoer van POST /api/v1/databases/operations/{id}/cleanup.
type CleanupOperationRequest struct {
	ID string // pad
}

// KeepOperationRequest is de invoer van POST /api/v1/databases/operations/{id}/keep.
type KeepOperationRequest struct {
	ID string // pad
}

// Fouten van deze feature; de handler zet ze om naar de HTTP-status uit de spec.
var (
	ErrValidation          = errors.New("validation failed")
	ErrClusterExists       = errors.New("cluster name already exists")
	ErrInvalidState        = errors.New("operation is not failed")
	ErrNotFound      error = notFoundError{}
)

// errorStatus koppelt elke fout aan zijn HTTP-status.
var errorStatus = []struct {
	err    error
	status int
}{
	{ErrValidation, 400},
	{ErrClusterExists, 409},
	{ErrInvalidState, 409},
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
