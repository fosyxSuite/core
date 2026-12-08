package tenants

import (
	"context"
	"errors"
	"fmt"
	"fosyx-platform/features/auth"
	"fosyx-platform/platform"
)

// Acties: één functie per endpoint. De HTTP-laag (gen_handler.go) roept ze aan.
// Gebruik env.Store voor opslag, env.Now() voor de tijd en env.Events voor live-events.

// CreateTenant — POST /api/v1/tenants.
// Maakt een tenant aan. Stappen: (1) requirePlatformAdmin(ctx, env, who) (access.go); fout teruggeven (ErrForbidden).
// (2) fields = ValidateNewTenant(req.Body); bij fouten return FieldError{Fields: fields} (400, bv. "slug: ...").
// (3) slug = NormalizeSlug(req.Body.Slug), domain = NormalizeDomain(req.Body.Domain). env.Store.GetTenantBySlug(ctx, slug):
// gevonden -> ErrConflict; andere fout dan errors.Is(err, ErrNotFound) -> die fout teruggeven.
// (4) Is domain niet leeg: env.Store.GetTenantByDomain(ctx, domain): gevonden -> ErrConflict; andere fout dan ErrNotFound -> teruggeven.
// (5) t := NewTenant(req.Body, env.Now()) (logic.go); env.Store.CreateTenant(ctx, &t); return ToTenantView(t) (status "active").
// Fouten: ErrValidation, ErrConflict, ErrForbidden.
func CreateTenant(ctx context.Context, env Env, who platform.Principal, req CreateTenantRequest) (TenantView, error) {
	// (1) access check
	if err := requirePlatformAdmin(ctx, env, who); err != nil {
		return TenantView{}, err
	}

	// (2) validate body
	fields := ValidateNewTenant(req.Body)
	if len(fields) > 0 {
		return TenantView{}, FieldError{Fields: fields}
	}

	// (3) normalize slug and domain
	slug := NormalizeSlug(req.Body.Slug)
	domain := NormalizeDomain(req.Body.Domain)

	// check slug uniqueness
	if _, err := env.Store.GetTenantBySlug(ctx, slug); err == nil {
		return TenantView{}, ErrConflict
	} else if !errors.Is(err, ErrNotFound) {
		return TenantView{}, err
	}

	// (4) check domain uniqueness if provided
	if domain != "" {
		if _, err := env.Store.GetTenantByDomain(ctx, domain); err == nil {
			return TenantView{}, ErrConflict
		} else if !errors.Is(err, ErrNotFound) {
			return TenantView{}, err
		}
	}

	// (5) create tenant
	t := NewTenant(req.Body, env.Now())
	if err := env.Store.CreateTenant(ctx, &t); err != nil {
		return TenantView{}, err
	}
	return ToTenantView(t), nil
}

// ListTenants — GET /api/v1/tenants.
// Pagina van tenants. Stappen: (1) requirePlatformAdmin(ctx, env, who); fout teruggeven. (2) limit, offset, fields =
// ValidatePaging(req.Limit, req.Offset); bij fouten return FieldError{Fields: fields}. (3) items = env.Store.ListTenant(ctx,
// limit, offset), total = env.Store.CountTenant(ctx). (4) return PageTenants(items, total, limit, offset).
// Fouten: ErrValidation, ErrForbidden.
func ListTenants(ctx context.Context, env Env, who platform.Principal, req ListTenantsRequest) (TenantPage, error) {
	// 1. Require platform admin
	if err := requirePlatformAdmin(ctx, env, who); err != nil {
		return TenantPage{}, fmt.Errorf("%w: %v", ErrForbidden, err)
	}

	// 2. Validate paging
	limit, offset, fields := ValidatePaging(req.Limit, req.Offset)
	if len(fields) > 0 {
		return TenantPage{}, fmt.Errorf("%w: %v", ErrValidation, fields)
	}

	// 3. Fetch tenants
	items, err := env.Store.ListTenant(ctx, limit, offset)
	if err != nil {
		return TenantPage{}, err
	}
	total, err := env.Store.CountTenant(ctx)
	if err != nil {
		return TenantPage{}, err
	}

	// 4. Return page
	return PageTenants(items, total, limit, offset), nil
}

// GetTenant — GET /api/v1/tenants/{id}.
// (1) requirePlatformAdmin(ctx, env, who); fout teruggeven. (2) t = env.Store.GetTenant(ctx, req.ID) (ErrNotFound blijft
// ErrNotFound). (3) return ToTenantView(t).
// Fouten: ErrNotFound, ErrForbidden.
func GetTenant(ctx context.Context, env Env, who platform.Principal, req GetTenantRequest) (TenantView, error) {
	// (1) access check
	if err := requirePlatformAdmin(ctx, env, who); err != nil {
		return TenantView{}, err
	}

	// (2) fetch tenant
	t, err := env.Store.GetTenant(ctx, req.ID)
	if err != nil {
		return TenantView{}, err
	}

	// (3) return view
	return ToTenantView(t), nil
}

// UpdateTenant — PATCH /api/v1/tenants/{id}.
// Wijzigt naam en/of domein. Stappen: (1) requirePlatformAdmin(ctx, env, who); fout teruggeven. (2) t =
// env.Store.GetTenant(ctx, req.ID) (ErrNotFound blijft). (3) fields = ValidateTenantUpdate(req.Body); bij fouten return
// FieldError{Fields: fields}. (4) Is req.Body.Domain gezet: d = NormalizeDomain(*req.Body.Domain); is d niet leeg en
// d != t.Domain: env.Store.GetTenantByDomain(ctx, d): gevonden met ander ID -> ErrConflict; andere fout dan ErrNotFound
// -> teruggeven. (5) updated = ApplyTenantUpdate(t, req.Body); env.Store.UpdateTenant(ctx, &updated); return ToTenantView(updated).
// Fouten: ErrNotFound, ErrValidation, ErrConflict, ErrForbidden.
func UpdateTenant(ctx context.Context, env Env, who platform.Principal, req UpdateTenantRequest) (TenantView, error) {
	// 1. only admins
	if err := requirePlatformAdmin(ctx, env, who); err != nil {
		return TenantView{}, err
	}

	// 2. fetch tenant
	t, err := env.Store.GetTenant(ctx, req.ID)
	if err != nil {
		return TenantView{}, err
	}

	// 3. validate body
	fields := ValidateTenantUpdate(req.Body)
	if len(fields) > 0 {
		return TenantView{}, FieldError{Fields: fields}
	}

	// 4. domain conflict check
	if req.Body.Domain != nil {
		d := NormalizeDomain(*req.Body.Domain)
		if d != "" && d != t.Domain {
			// check if another tenant uses this domain
			if other, err := env.Store.GetTenantByDomain(ctx, d); err != nil {
				if !errors.Is(err, ErrNotFound) {
					return TenantView{}, err
				}
			} else if other.ID != t.ID {
				return TenantView{}, fmt.Errorf("%w: domain already in use", ErrConflict)
			}
		}
	}

	// 5. apply update and store
	updated := ApplyTenantUpdate(t, req.Body)
	if err := env.Store.UpdateTenant(ctx, &updated); err != nil {
		return TenantView{}, err
	}

	return ToTenantView(updated), nil
}

// BlockTenant — POST /api/v1/tenants/{id}/block.
// Blokkeert een tenant. Stappen: (1) requirePlatformAdmin(ctx, env, who); fout teruggeven. (2) t =
// env.Store.GetTenant(ctx, req.ID) (ErrNotFound blijft). (3) CheckBlockable(t) (logic.go): fout teruggeven (ErrDefaultTenant,
// de tenant blijft dan actief). (4) t.Status = StatusBlocked; env.Store.UpdateTenant(ctx, &t). (5)
// auth.RevokeTenantSessions(ctx, env.Deps.KV, t.ID) (fout teruggeven). (6) return ToTenantView(t). Al geblokkeerd is geen fout.
// Fouten: ErrNotFound, ErrDefaultTenant, ErrForbidden.
func BlockTenant(ctx context.Context, env Env, who platform.Principal, req BlockTenantRequest) (TenantView, error) {
	// 1. Require platform admin
	if err := requirePlatformAdmin(ctx, env, who); err != nil {
		return TenantView{}, fmt.Errorf("%w: %v", ErrForbidden, err)
	}

	// 2. Get tenant
	t, err := env.Store.GetTenant(ctx, req.ID)
	if err != nil {
		return TenantView{}, err // ErrNotFound stays unchanged
	}

	// 3. Check if blockable
	if err := CheckBlockable(t); err != nil {
		return TenantView{}, fmt.Errorf("%w: %v", ErrDefaultTenant, err)
	}

	// 4. Update status and persist
	t.Status = StatusBlocked
	if err := env.Store.UpdateTenant(ctx, &t); err != nil {
		return TenantView{}, err
	}

	// 5. Revoke sessions
	if err := auth.RevokeTenantSessions(ctx, env.Deps.KV, t.ID); err != nil {
		return TenantView{}, err
	}

	// 6. Return view
	return ToTenantView(t), nil
}

// UnblockTenant — POST /api/v1/tenants/{id}/unblock.
// Heft de blokkade op. (1) requirePlatformAdmin(ctx, env, who); fout teruggeven. (2) t = env.Store.GetTenant(ctx, req.ID)
// (ErrNotFound blijft). (3) t.Status = StatusActive; env.Store.UpdateTenant(ctx, &t). (4) return ToTenantView(t).
// Fouten: ErrNotFound, ErrForbidden.
func UnblockTenant(ctx context.Context, env Env, who platform.Principal, req UnblockTenantRequest) (TenantView, error) {
	// 1. alleen platform admins mogen
	if err := requirePlatformAdmin(ctx, env, who); err != nil {
		return TenantView{}, fmt.Errorf("%w: %w", ErrForbidden, err)
	}

	// 2. haal tenant op
	t, err := env.Store.GetTenant(ctx, req.ID)
	if err != nil {
		return TenantView{}, err // ErrNotFound blijft intact
	}

	// 3. wijzig status en sla op
	t.Status = StatusActive
	if err := env.Store.UpdateTenant(ctx, &t); err != nil {
		return TenantView{}, err
	}

	// 4. teruggeven
	return ToTenantView(t), nil
}
