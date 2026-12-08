package operations

import (
	"context"
	"time"
)

// Operatiestatussen (gelden ook voor stappen).
const (
	OpPending = "PENDING"
	OpRunning = "RUNNING"
	OpDone    = "DONE"
	OpFailed  = "FAILED"
)

// StepSkipped is de extra stapstatus.
const StepSkipped = "SKIPPED"

// Herstelacties na een herstart.
const (
	RecoverNone   = "none"
	RecoverResume = "resume"
	RecoverFail   = "fail"
)

// Paginagroottes van de logregels en bewaartermijn (dagen, instelbaar met OPERATIONS_LOG_RETENTION_DAYS).
const (
	DefaultLimit     = 50
	MaxLimit         = 200
	LogRetentionDays = 30
)

// StepFunc voert één stap uit. Moet idempotent zijn als de stap Resumable is.
// log schrijft een logregel bij deze stap.
type StepFunc func(ctx context.Context, log func(level, msg string)) error

// StepDef beschrijft één stap van een operatie.
type StepDef struct {
	Name      string
	Resumable bool
	Run       StepFunc
}

// Recovery is de beslissing voor één operatie na een herstart.
type Recovery struct {
	Action  string // RecoverNone, RecoverResume of RecoverFail
	StepSeq int    // de onderbroken stap (0 = geen)
	Reason  string // leesbare reden bij RecoverFail
}

// RecoverResult telt wat Recover deed; ResumeIDs zijn de operaties die opnieuw gestart moeten worden.
type RecoverResult struct {
	Resumed   int
	Failed    int
	ResumeIDs []string
}

// OperationView is een operatie voor de API.
type OperationView struct {
	ID        string    `json:"id"`
	ClusterID int64     `json:"clusterId"`
	Type      string    `json:"type"`
	Status    string    `json:"status"`
	Reason    string    `json:"reason"`
	Progress  int       `json:"progress"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

// StepView is een stap met zijn laatste logregel.
type StepView struct {
	Seq       int    `json:"seq"`
	Name      string `json:"name"`
	Status    string `json:"status"`
	Resumable bool   `json:"resumable"`
	LastLog   string `json:"lastLog"`
}

// LogView is één logregel.
type LogView struct {
	ID        string    `json:"id"`
	StepSeq   int       `json:"stepSeq"`
	Level     string    `json:"level"`
	Message   string    `json:"message"`
	CreatedAt time.Time `json:"createdAt"`
}

// OperationDetail is een operatie met zijn stappen (Steps nooit null).
type OperationDetail struct {
	OperationView
	Steps []StepView `json:"steps"`
}

// LogPage is één pagina logregels; Next leeg = geen volgende pagina. Geen totaal.
type LogPage struct {
	Items []LogView `json:"items"`
	Next  string    `json:"next"`
}
