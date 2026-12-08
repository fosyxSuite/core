package auth

import "context"

// LookupLoginUser zoekt een gebruiker precies zoals Login dat doet: eerst NormalizeUsername (TrimSpace), dan
// exact zoeken en daarna nog eens met strings.ToLower (zie getByLoginName). Andere features (bv. de tenant-loginguard)
// gebruiken deze functie zodat hoofdletters en spaties rond de naam dezelfde gebruiker vinden.
// Niet gevonden geeft ErrNotFound.
func LookupLoginUser(ctx context.Context, store Store, username string) (User, error) {
	return getByLoginName(ctx, Env{Store: store}, NormalizeUsername(username))
}
