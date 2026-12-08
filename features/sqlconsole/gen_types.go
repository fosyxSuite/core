// Code gegenereerd door DevTeam2 uit spec.yaml. NIET MET DE HAND WIJZIGEN: pas de spec aan.

package sqlconsole

import (
	"errors"
	"time"
)

// ConsoleHistory is een rij uit de tabel sqlconsole_history.
type ConsoleHistory struct {
	ID         int64     `json:"id" db:"id"`
	TenantID   int64     `json:"tenant_id" db:"tenant_id"`
	UserID     int64     `json:"user_id" db:"user_id"`
	ClusterID  int64     `json:"cluster_id" db:"cluster_id"`
	Database   string    `json:"database_name" db:"database_name"`
	DBUser     string    `json:"db_user" db:"db_user"`
	SQLText    string    `json:"sql_text" db:"sql_text"`
	Status     string    `json:"status" db:"status"`
	Rows       int       `json:"row_count" db:"row_count"`
	DurationMS int       `json:"duration_ms" db:"duration_ms"`
	CreatedAt  time.Time `json:"created_at" db:"created_at"`
}

// OpenSessionRequest is de invoer van POST /api/v1/databases/sqlconsole/sessions.
type OpenSessionRequest struct {
	Body OpenInput // JSON-body
}

// RunQueryRequest is de invoer van POST /api/v1/databases/sqlconsole/sessions/{id}/query.
type RunQueryRequest struct {
	ID   string     // pad
	Body QueryInput // JSON-body
}

// CloseSessionRequest is de invoer van DELETE /api/v1/databases/sqlconsole/sessions/{id}.
type CloseSessionRequest struct {
	ID string // pad
}

// ListHistoryRequest is de invoer van GET /api/v1/databases/sqlconsole/history.
type ListHistoryRequest struct {
	Cluster int64 // query ?cluster=
	After   int64 // query ?after=
	Limit   int   // query ?limit=
}

// Fouten van deze feature; de handler zet ze om naar de HTTP-status uit de spec.
var (
	ErrInvalidSQL            = errors.New("sql is empty or too long")
	ErrInvalidTarget         = errors.New("invalid database or user for this cluster")
	ErrClusterNotReady       = errors.New("cluster is not running")
	ErrConnectFailed         = errors.New("could not connect to the cluster")
	ErrNotFound        error = notFoundError{}
)

// errorStatus koppelt elke fout aan zijn HTTP-status.
var errorStatus = []struct {
	err    error
	status int
}{
	{ErrInvalidSQL, 400},
	{ErrInvalidTarget, 400},
	{ErrClusterNotReady, 409},
	{ErrConnectFailed, 502},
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
