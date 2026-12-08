package audit

import (
	"context"
	"fosyx-platform/platform"
)

// Acties: één functie per endpoint. De HTTP-laag (gen_handler.go) roept ze aan.
// Gebruik env.Store voor opslag, env.Now() voor de tijd en env.Events voor live-events.

// CreateEvent — POST /api/v1/audit/events.
// Legt een auditregel vast. Stappen: (1) fields = ValidateEventInput(req.Body); bij fouten return
// FieldError{Fields: fields} (400 met uitleg per veld, bv. "action: is required"). (2) e = BuildEvent(ctx, who,
// env.Now(), req.Body) (logger.go; zet id, tenant, actor, tijdstip, request_id en ip uit de context, niet uit de body).
// (3) env.Store.CreateAuditEvent(ctx, &e); return e.
// Fouten: ErrValidation.
func CreateEvent(ctx context.Context, env Env, who platform.Principal, req CreateEventRequest) (AuditEvent, error) {
	// Validate input
	fields := ValidateEventInput(req.Body)
	if len(fields) > 0 {
		return AuditEvent{}, FieldError{Fields: fields}
	}

	// Build event
	e := BuildEvent(ctx, who, env.Now(), req.Body)

	// Store event
	if err := env.Store.CreateAuditEvent(ctx, &e); err != nil {
		return AuditEvent{}, err
	}

	return e, nil
}

// ListEvents — GET /api/v1/audit/events.
// Bladert door de auditregels van de EIGEN tenant, nieuwste eerst. Stappen: (1) q, fields =
// ValidateEventQuery(req.Limit, req.After, req.Actor, req.Action, req.Entity, req.EntityID, req.From, req.Tot); bij
// fouten return FieldError{Fields: fields}. (2) tenant = TenantOf(ctx, who) (scope.go). (3) items, err =
// SearchEvents(ctx, env, tenant, q) (search.go; haalt q.Limit+1 regels op); fout teruggeven. (4) return
// PageEvents(items, q.Limit). Geen total.
// Fouten: ErrValidation.
func ListEvents(ctx context.Context, env Env, who platform.Principal, req ListEventsRequest) (EventPage, error) {
	q, fields := ValidateEventQuery(req.Limit, req.After, req.Actor, req.Action, req.Entity, req.EntityID, req.From, req.Tot)
	if len(fields) > 0 {
		return EventPage{}, FieldError{Fields: fields}
	}
	tenant := TenantOf(ctx, who)
	items, err := SearchEvents(ctx, env, tenant, q)
	if err != nil {
		return EventPage{}, err
	}
	return PageEvents(items, q.Limit), nil
}

// ReplaceEvent — PUT /api/v1/audit/events/{id}.
// Auditregels zijn onveranderlijk. Geef altijd ErrMethodNotAllowed (405).
// Fouten: ErrMethodNotAllowed.
func ReplaceEvent(ctx context.Context, env Env, who platform.Principal, req ReplaceEventRequest) error {
	return ErrMethodNotAllowed
}

// PatchEvent — PATCH /api/v1/audit/events/{id}.
// Auditregels zijn onveranderlijk. Geef altijd ErrMethodNotAllowed (405).
// Fouten: ErrMethodNotAllowed.
func PatchEvent(ctx context.Context, env Env, who platform.Principal, req PatchEventRequest) error {
	return ErrMethodNotAllowed
}

// DeleteEvent — DELETE /api/v1/audit/events/{id}.
// Auditregels worden niet verwijderd via de API. Geef altijd ErrMethodNotAllowed (405).
// Fouten: ErrMethodNotAllowed.
func DeleteEvent(ctx context.Context, env Env, who platform.Principal, req DeleteEventRequest) error {
	return ErrMethodNotAllowed
}
