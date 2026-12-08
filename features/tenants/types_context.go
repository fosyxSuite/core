package tenants

import "time"

// HeaderTenant is de header waarmee een platformadmin een tenant kiest (slug).
const HeaderTenant = "X-Tenant"

// ContextInput is alles wat nodig is om de tenant van één request te bepalen.
// TokenTenantID is de tenant van de sessie (0 = geen token of tenant 0); Role is de rol van het token ("" zonder token).
// Host is al schoongemaakt met HostName; HeaderSlug is de waarde van X-Tenant (kleine letters, zonder spaties).
type ContextInput struct {
	TokenTenantID int64
	Role          string
	Host          string
	HeaderSlug    string
	Now           time.Time
}
