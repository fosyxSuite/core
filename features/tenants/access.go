package tenants

import (
	"context"
	"errors"
	"time"

	"fosyx-platform/platform"
)

// EnsureDefault zorgt dat de tenant 'default' bestaat (idempotent) en geeft hem terug.
func EnsureDefault(ctx context.Context, store Store, now time.Time) (Tenant, error) {
	t, err := store.GetTenantBySlug(ctx, DefaultSlug)
	if err == nil {
		return t, nil
	}
	if !errors.Is(err, ErrNotFound) {
		return Tenant{}, err
	}
	t = Tenant{Name: DefaultName, Slug: DefaultSlug, Status: StatusActive, CreatedAt: now}
	if err := store.CreateTenant(ctx, &t); err != nil {
		return Tenant{}, err
	}
	return t, nil
}

// requirePlatformAdmin geeft ErrForbidden tenzij who tenant 0 heeft of tot de tenant 'default' hoort.
// De tenant 'default' wordt zo nodig aangemaakt.
func requirePlatformAdmin(ctx context.Context, env Env, who platform.Principal) error {
	def, err := EnsureDefault(ctx, env.Store, env.Now())
	if err != nil {
		return err
	}
	if !CanManageTenants(who.TenantID, def.ID) {
		return ErrForbidden
	}
	return nil
}
