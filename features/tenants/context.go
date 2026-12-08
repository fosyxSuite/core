package tenants

import (
	"context"
	"errors"
	"log"
	"net/http"
	"strings"
	"time"

	"fosyx-platform/platform"
)

// tenantByToken geeft de tenant van de sessie. Onbekend -> ErrForbidden (een token van een verdwenen tenant is
// niet geldig); geblokkeerd -> ErrForbidden (CheckUsable); andere opslagfouten ongewijzigd.
func tenantByToken(ctx context.Context, store Store, tenantID int64) (Tenant, error) {
	t, err := store.GetTenant(ctx, tenantID)
	if err != nil {
		return Tenant{}, err
	}
	if err := CheckUsable(t); err != nil {
		return Tenant{}, ErrForbidden
	}
	return t, nil
}

// tenantByHost zoekt de tenant met dit domein (store.GetTenantByDomain). Lege host of niet gevonden ->
// (Tenant{}, false, nil), zodat de volgorde doorgaat. Gevonden maar geblokkeerd -> ErrForbidden.
func tenantByHost(ctx context.Context, store Store, host string) (Tenant, bool, error) {
	h := HostName(host)
	if h == "" {
		return Tenant{}, false, nil
	}
	t, err := store.GetTenantByDomain(ctx, h)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return Tenant{}, false, nil
		}
		return Tenant{}, false, err
	}
	if t.Status == StatusBlocked {
		return Tenant{}, true, ErrForbidden
	}
	return t, true, nil
}

// tenantByHeader zoekt de tenant met deze slug (store.GetTenantBySlug). Onbekend -> ErrNotFound (404);
// geblokkeerd -> ErrForbidden.
func tenantByHeader(ctx context.Context, store Store, slug string) (Tenant, error) {
	t, err := store.GetTenantBySlug(ctx, slug)
	if err != nil {
		return Tenant{}, ErrNotFound
	}
	if err := CheckUsable(t); err != nil {
		return Tenant{}, err
	}
	return t, nil
}

// ResolveTenant bepaalt de tenant van een request. Stappen: (1) def = EnsureDefault(ctx, store, in.Now).
// (2) Basis: in.TokenTenantID > 0 -> tenantByToken, Source SourceToken; anders tenantByHost(in.Host) gevonden ->
// SourceHost; anders def met SourceDefault. (3) Is in.HeaderSlug niet leeg én MayUseTenantHeader(in.Role,
// in.TokenTenantID, def.ID): tenantByHeader en die tenant vervangt de basis met Source SourceHeader (een andere aanvrager
// negeert de header). (4) return platform.TenantContext{ID, Slug, Source}. Fouten ongewijzigd teruggeven.
func ResolveTenant(ctx context.Context, store Store, in ContextInput) (platform.TenantContext, error) {
	def, err := EnsureDefault(ctx, store, in.Now)
	if err != nil {
		return platform.TenantContext{}, err
	}
	base := def
	source := platform.SourceDefault
	if in.TokenTenantID > 0 {
		t, err := tenantByToken(ctx, store, in.TokenTenantID)
		if err != nil {
			if errors.Is(err, ErrNotFound) {
				return platform.TenantContext{}, ErrForbidden
			}
			return platform.TenantContext{}, err
		}
		base = t
		source = platform.SourceToken
	} else {
		t, found, err := tenantByHost(ctx, store, in.Host)
		if err != nil {
			return platform.TenantContext{}, err
		}
		if found {
			base = t
			source = platform.SourceHost
		}
	}
	if in.HeaderSlug != "" && MayUseTenantHeader(in.Role, in.TokenTenantID, def.ID) {
		t, err := tenantByHeader(ctx, store, in.HeaderSlug)
		if err != nil {
			return platform.TenantContext{}, err
		}
		base = t
		source = platform.SourceHeader
	}
	return platform.TenantContext{ID: base.ID, Slug: base.Slug, Source: source}, nil
}

// requestPrincipal leest het Bearer-token van r (BearerToken) en geeft de Principal.
// Hersteld: eerst de sessie in KV (opaque tokens, met tenant), daarna pas het JWT (deps.Auth.Verify); eerder werd
// een sessietoken nooit gevonden, waardoor rol en tenant leeg bleven en de X-Tenant-header genegeerd werd.
func requestPrincipal(deps platform.Deps, r *http.Request) (platform.Principal, bool) {
	token := BearerToken(r.Header.Get("Authorization"))
	if token == "" {
		return platform.Principal{}, false
	}
	if deps.KV != nil {
		if p, ok := platform.LoadSession(r.Context(), deps.KV, token); ok {
			return p, true
		}
	}
	if deps.Auth != nil {
		if p, ok := deps.Auth.Verify(token); ok {
			return p, true
		}
	}
	return platform.Principal{}, false
}

func writeTenantError(w http.ResponseWriter, r *http.Request, err error) {
	switch StatusForError(err) {
	case http.StatusNotFound:
		platform.NotFound(w, r)
	case http.StatusForbidden:
		platform.WriteLocalizedError(w, r, http.StatusForbidden, platform.CodeForbidden, nil)
	default:
		log.Printf("fout: tenantcontext bepalen mislukt: %v", err)
		platform.WriteError(w, http.StatusInternalServerError, "internal error")
	}
}

// WithTenantContext zet in elk /api/-request de tenant in de context (platform.WithTenant); paden buiten /api/
// (health, root, openapi) gaan ongemoeid door. Bij een fout van ResolveTenant volgt 403 of 404.
func WithTenantContext(next http.Handler, deps platform.Deps, store Store) http.Handler {
	now := deps.Now
	if now == nil {
		now = time.Now
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasPrefix(r.URL.Path, "/api/") {
			next.ServeHTTP(w, r)
			return
		}
		in := ContextInput{
			Host:       HostName(r.Host),
			HeaderSlug: strings.ToLower(strings.TrimSpace(r.Header.Get(HeaderTenant))),
			Now:        now(),
		}
		if p, ok := requestPrincipal(deps, r); ok {
			in.TokenTenantID, in.Role = p.TenantID, p.Role
		}
		tc, err := ResolveTenant(r.Context(), store, in)
		if err != nil {
			writeTenantError(w, r, err)
			return
		}
		next.ServeHTTP(w, r.WithContext(platform.WithTenant(r.Context(), tc)))
	})
}

// MountContext geeft een mux waarin alles door WithTenantContext naar inner gaat (signatuur blijft *http.ServeMux).
func MountContext(inner http.Handler, deps platform.Deps, store Store) *http.ServeMux {
	outer := http.NewServeMux()
	outer.Handle("/", WithTenantContext(inner, deps, store))
	return outer
}
