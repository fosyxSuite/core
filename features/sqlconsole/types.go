package sqlconsole

import (
	"context"
	"time"
)

// Vaste waarden.
const (
	DefaultLimit   = 1000 // standaard en maximum aantal rijen
	DefaultTimeout = 30 * time.Second
	MaxTimeout     = 300 * time.Second
	DefaultIdle    = 15 * time.Minute
	MaxIdleMinutes = 240
	MaxSQLLen      = 100000 // tekens (runes) per opdracht
	MaxHistorySQL  = 10000  // tekens in de geschiedenis
	MaxAuditSQL    = 1000   // tekens in de auditregel
	DefaultPage    = 50
	MaxPage        = 200
	AdminUser      = "yugabyte" // beheerdersaccount van YugabyteDB (lokale trust, zonder wachtwoord)

	StatusOK    = "OK"
	StatusError = "ERROR"

	ActionOpen  = "sqlconsole.open"
	ActionQuery = "sqlconsole.query"
	ActionClose = "sqlconsole.close"
)

// OpenInput is de invoer van OpenSession; database en user mogen leeg zijn (clusterstandaard).
type OpenInput struct {
	ClusterID int64  `json:"cluster_id"`
	Database  string `json:"database"`
	User      string `json:"user"`
}

// SessionView is het antwoord van OpenSession.
type SessionView struct {
	ID        string    `json:"id"`
	ClusterID int64     `json:"cluster_id"`
	Database  string    `json:"database"`
	User      string    `json:"user"`
	ExpiresAt time.Time `json:"expires_at"`
}

// QueryInput is de invoer van RunQuery; 0 = standaard.
type QueryInput struct {
	SQL            string `json:"sql"`
	Limit          int    `json:"limit"`
	TimeoutSeconds int    `json:"timeout_seconds"`
}

// QueryResult is het antwoord van RunQuery (ook bij een SQL-fout).
type QueryResult struct {
	Status     string   `json:"status"` // OK of ERROR
	Columns    []string `json:"columns"`
	Rows       [][]any  `json:"rows"`
	RowCount   int      `json:"row_count"`
	Truncated  bool     `json:"truncated"`
	Message    string   `json:"message"`
	Error      string   `json:"error"`
	DurationMS int64    `json:"duration_ms"`
}

// HistoryItem is één eerdere opdracht.
type HistoryItem struct {
	ID         int64     `json:"id"`
	Database   string    `json:"database"`
	User       string    `json:"user"`
	SQL        string    `json:"sql"`
	Status     string    `json:"status"`
	Rows       int       `json:"rows"`
	DurationMS int       `json:"duration_ms"`
	CreatedAt  time.Time `json:"created_at"`
}

// HistoryPage is een pagina geschiedenis, nieuwste eerst; Next is de cursor voor "after" (leeg = einde).
type HistoryPage struct {
	Items []HistoryItem `json:"items"`
	Next  string        `json:"next"`
}

// RawResult is wat een Executor teruggeeft.
type RawResult struct {
	Columns  []string
	Rows     [][]any
	Affected int64
}

// Executor voert SQL uit op één verbindingspool.
type Executor interface {
	// Query voert q uit en geeft HOOGUIT maxRows rijen.
	Query(ctx context.Context, q string, maxRows int) (RawResult, error)
	Close() error
}

// Opener maakt een Executor (pool) voor een DSN.
type Opener interface {
	Open(ctx context.Context, dsn string) (Executor, error)
}

// SessionInfo is wat de registry per sessie weet. Secret komt nooit in een antwoord, audit of log.
type SessionInfo struct {
	ID        string
	UserID    int64
	Username  string
	TenantID  int64
	ClusterID int64
	Database  string
	DBUser    string
	Secret    string
	CreatedAt time.Time
}
