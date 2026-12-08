package audit

import (
	"context"
	"strings"
	"time"

	"fosyx-platform/platform"
)

// AuditLogger is de interne API voor het platform: legt een gebeurtenis vast met actor, tenant, request_id en ip
// uit de context (zonder ingelogde gebruiker is de actor "system").
type AuditLogger interface {
	Log(ctx context.Context, action, entity, entityID string) error
}

type storeLogger struct{ env Env }

// NewLogger geeft een AuditLogger die in env.Store schrijft.
func NewLogger(env Env) AuditLogger { return storeLogger{env: env} }

func (l storeLogger) Log(ctx context.Context, action, entity, entityID string) error {
	who, _ := platform.PrincipalFrom(ctx)
	e := BuildEvent(ctx, who, l.env.Now(), AuditEventInput{Action: action, Entity: entity, EntityID: entityID})
	return l.env.Store.CreateAuditEvent(ctx, &e)
}

// BuildEvent maakt de regel: nieuw UUIDv7-id, tenant en actor uit who/ctx, tijd in UTC, request_id en ip uit ctx.
func BuildEvent(ctx context.Context, who platform.Principal, now time.Time, in AuditEventInput) AuditEvent {
	reqID, ip := MetaFrom(ctx)
	return AuditEvent{
		ID:         NewUUIDv7(now),
		TenantID:   TenantOf(ctx, who),
		Actor:      ActorOf(who),
		Action:     strings.TrimSpace(in.Action),
		Entity:     strings.TrimSpace(in.Entity),
		EntityID:   strings.TrimSpace(in.EntityID),
		OccurredAt: now.UTC(),
		RequestID:  reqID,
		IP:         ip,
		Detail:     in.Detail,
	}
}
