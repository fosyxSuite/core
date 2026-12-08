package audit

import "time"

// Limieten voor bladeren.
const (
	DefaultLimit = 50
	MaxLimit     = 200
)

// AuditEventInput is de body van POST /api/v1/audit/events. Actor, tenant, tijd, request_id en ip komen uit de context.
// Detail is optionele extra informatie (bv. JSON van de SQL-console).
type AuditEventInput struct {
	Action   string `json:"action"`
	Entity   string `json:"entity"`
	EntityID string `json:"entity_id"`
	Detail   string `json:"detail"`
}

// EventQuery zijn de gevalideerde filters. Lege tekst of nul-tijd = geen filter. Limit is al genormaliseerd.
type EventQuery struct {
	Limit    int
	After    string
	Actor    string
	Action   string
	Entity   string
	EntityID string
	From     time.Time
	To       time.Time
}

// EventPage is de respons van de lijst: Items nieuwste eerst, Next leeg als er niets meer is.
type EventPage struct {
	Items []AuditEvent `json:"items"`
	Next  string       `json:"next"`
}
