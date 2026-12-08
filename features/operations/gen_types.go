// Code gegenereerd door DevTeam2 uit spec.yaml. NIET MET DE HAND WIJZIGEN: pas de spec aan.

package operations

import (
	"errors"
	"time"
)

// Operation is een rij uit de tabel operations.
type Operation struct {
	ID        string    `json:"id" db:"id"`
	TenantID  int64     `json:"tenant_id" db:"tenant_id"`
	ClusterID int64     `json:"cluster_id" db:"cluster_id"`
	Type      string    `json:"op_type" db:"op_type"`
	Status    string    `json:"status" db:"status"`
	Reason    string    `json:"reason" db:"reason"`
	Progress  int       `json:"progress" db:"progress"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
	UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
}

// OpStep is een rij uit de tabel op_steps.
type OpStep struct {
	ID          string    `json:"id" db:"id"`
	OperationID string    `json:"operation_id" db:"operation_id"`
	Seq         int       `json:"seq" db:"seq"`
	Name        string    `json:"name" db:"name"`
	Status      string    `json:"status" db:"status"`
	Resumable   bool      `json:"resumable" db:"resumable"`
	UpdatedAt   time.Time `json:"updated_at" db:"updated_at"`
}

// OpLog is een rij uit de tabel op_logs.
type OpLog struct {
	ID          string    `json:"id" db:"id"`
	OperationID string    `json:"operation_id" db:"operation_id"`
	StepSeq     int       `json:"step_seq" db:"step_seq"`
	Level       string    `json:"level" db:"level"`
	Message     string    `json:"message" db:"message"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
}

// GetOperationRequest is de invoer van GET /api/v1/operations/{id}.
type GetOperationRequest struct {
	ID string // pad
}

// ListOperationLogsRequest is de invoer van GET /api/v1/operations/{id}/logs.
type ListOperationLogsRequest struct {
	ID    string // pad
	Step  string // query ?step=
	After string // query ?after=
	Limit string // query ?limit=
}

// RetryOperationRequest is de invoer van POST /api/v1/operations/{id}/retry.
type RetryOperationRequest struct {
	ID string // pad
}

// Fouten van deze feature; de handler zet ze om naar de HTTP-status uit de spec.
var (
	ErrInvalidTransition       = errors.New("status transition not allowed")
	ErrNotFound          error = notFoundError{}
)

// errorStatus koppelt elke fout aan zijn HTTP-status.
var errorStatus = []struct {
	err    error
	status int
}{
	{ErrInvalidTransition, 409},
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
