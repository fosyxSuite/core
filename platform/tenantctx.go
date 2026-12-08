package platform

import "context"

// Bronnen waaruit de tenant van een request is bepaald.
const (
	SourceToken   = "token"   // tenant van de sessie (token)
	SourceHost    = "host"    // domein van een tenant in de Host-header
	SourceHeader  = "header"  // X-Tenant, alleen voor een platformadmin
	SourceDefault = "default" // terugval: tenant 'default'
)

// TenantContext is de tenant waarvoor dit request draait. De middleware zet hem; acties lezen hem met TenantFrom.
type TenantContext struct {
	ID     int64
	Slug   string
	Source string
}

type tenantKey struct{}

// WithTenant zet tc in de context.
func WithTenant(ctx context.Context, tc TenantContext) context.Context {
	return context.WithValue(ctx, tenantKey{}, tc)
}

// TenantFrom haalt de tenant uit de context; ok is false als de middleware niet gelopen heeft.
func TenantFrom(ctx context.Context) (TenantContext, bool) {
	tc, ok := ctx.Value(tenantKey{}).(TenantContext)
	return tc, ok
}
