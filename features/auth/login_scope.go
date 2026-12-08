package auth

import (
	"context"
	"errors"
	"strings"

	"fosyx-platform/platform"
)

// scopedLogin zoekt een gebruikersnaam binnen één tenant (exact, dan kleine letters). Niet gevonden: ErrNotFound.
func scopedLogin(ctx context.Context, env Env, tenantID int64, username string) (User, error) {
	scope := TenantScope{Store: env.Store, TenantID: tenantID}
	user, err := scope.ByUsername(ctx, username)
	if errors.Is(err, ErrNotFound) {
		if lower := strings.ToLower(username); lower != username {
			return scope.ByUsername(ctx, lower)
		}
	}
	return user, err
}

// lookupForLogin zoekt de inloggende gebruiker. Heeft het request een expliciete tenant (Host of X-Tenant), dan
// wordt alleen binnen die tenant gezocht; niet gevonden geeft ErrInvalidCredentials.
// Zonder expliciete tenant (geen middleware, terugval 'default' of token) zoekt hij eerst in de platformtenant (0) en
// de default-tenant, zodat de beginadmin wint van een gelijknamige gebruiker in een andere tenant; daarna geldt het
// oude globale zoeken (findLoginUser).
func lookupForLogin(ctx context.Context, env Env, username string) (User, error) {
	tc, ok := platform.TenantFrom(ctx)
	if !ok {
		return findLoginUser(ctx, env, username)
	}
	if tc.Source == platform.SourceHost || tc.Source == platform.SourceHeader {
		user, err := scopedLogin(ctx, env, tc.ID, username)
		if errors.Is(err, ErrNotFound) {
			return User{}, ErrInvalidCredentials
		}
		return user, err
	}
	for _, id := range []int64{0, tc.ID} {
		user, err := scopedLogin(ctx, env, id, username)
		if err == nil {
			return user, nil
		}
		if !errors.Is(err, ErrNotFound) {
			return User{}, err
		}
	}
	return findLoginUser(ctx, env, username)
}
