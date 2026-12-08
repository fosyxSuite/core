package auth

import (
	"context"

	"fosyx-platform/platform"
)

// TenantScope is de enige toegang tot gebruikers vanuit acties: elke aanroep gebruikt TenantID.
// Een gebruiker van een andere tenant telt als niet gevonden (ErrNotFound).
type TenantScope struct {
	Store    Store
	TenantID int64
}

// ScopeFor bepaalt de tenant van een ingelogde aanvraag: de tenant van de sessie (who.TenantID), tenzij een
// platformadmin met X-Tenant een andere tenant koos (TenantContext.Source == SourceHeader).
func ScopeFor(ctx context.Context, store Store, who platform.Principal) TenantScope {
	id := who.TenantID
	if tc, ok := platform.TenantFrom(ctx); ok && tc.Source == platform.SourceHeader {
		id = tc.ID
	}
	return TenantScope{Store: store, TenantID: id}
}

// Get geeft de gebruiker met dit ID, alleen als hij bij de tenant hoort.
func (s TenantScope) Get(ctx context.Context, id int64) (User, error) {
	u, err := s.Store.GetUser(ctx, id)
	if err != nil {
		return User{}, err
	}
	if u.TenantID != s.TenantID {
		return User{}, ErrNotFound
	}
	return u, nil
}

// List geeft alle gebruikers van de tenant, op ID; met een niet-lege role alleen die rol.
func (s TenantScope) List(ctx context.Context, role string) ([]User, error) {
	if role == "" {
		return s.Store.ListUsersByTenant(ctx, s.TenantID)
	}
	return s.Store.ListUsersByTenantRole(ctx, s.TenantID, role)
}

// ByUsername zoekt een gebruikersnaam binnen de tenant.
func (s TenantScope) ByUsername(ctx context.Context, username string) (User, error) {
	return s.Store.GetUserByTenantUsername(ctx, s.TenantID, username)
}

// ByEmail zoekt een e-mailadres binnen de tenant.
func (s TenantScope) ByEmail(ctx context.Context, email string) (User, error) {
	return s.Store.GetUserByTenantEmail(ctx, s.TenantID, email)
}
