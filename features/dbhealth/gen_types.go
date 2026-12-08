// Code gegenereerd door DevTeam2 uit spec.yaml. NIET MET DE HAND WIJZIGEN: pas de spec aan.

package dbhealth

import (
	"errors"
	"time"
)

// Sample is een rij uit de tabel health_samples.
type Sample struct {
	ID         int64     `json:"id" db:"id"`
	TenantID   int64     `json:"tenant_id" db:"tenant_id"`
	ClusterID  int64     `json:"cluster_id" db:"cluster_id"`
	NodeID     int64     `json:"node_id" db:"node_id"`
	Bucket     string    `json:"bucket" db:"bucket"`
	At         time.Time `json:"sampled_at" db:"sampled_at"`
	Status     string    `json:"node_status" db:"node_status"`
	MasterRole string    `json:"master_role" db:"master_role"`
	CPU        float64   `json:"cpu_pct" db:"cpu_pct"`
	MemUsed    int64     `json:"mem_used" db:"mem_used"`
	MemMax     int64     `json:"mem_max" db:"mem_max"`
	DiskUsed   int64     `json:"disk_used" db:"disk_used"`
	DiskMax    int64     `json:"disk_max" db:"disk_max"`
	Leaders    int       `json:"tablet_leaders" db:"tablet_leaders"`
	Tablets    int       `json:"tablets" db:"tablets"`
}

// NodeMark is een rij uit de tabel health_node_marks.
type NodeMark struct {
	ID        int64     `json:"id" db:"id"`
	TenantID  int64     `json:"tenant_id" db:"tenant_id"`
	ClusterID int64     `json:"cluster_id" db:"cluster_id"`
	NodeID    int64     `json:"node_id" db:"node_id"`
	Status    string    `json:"node_status" db:"node_status"`
	UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
}

// GetClusterHealthRequest is de invoer van GET /api/v1/databases/clusters/{id}/health.
type GetClusterHealthRequest struct {
	ID int64 // pad
}

// GetClusterTrendRequest is de invoer van GET /api/v1/databases/clusters/{id}/health/trend.
type GetClusterTrendRequest struct {
	ID    int64  // pad
	Node  string // query ?node=
	After string // query ?after=
}

// Fouten van deze feature; de handler zet ze om naar de HTTP-status uit de spec.
var (
	ErrInvalidCursor       = errors.New("invalid trend cursor")
	ErrNotFound      error = notFoundError{}
)

// errorStatus koppelt elke fout aan zijn HTTP-status.
var errorStatus = []struct {
	err    error
	status int
}{
	{ErrInvalidCursor, 400},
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
