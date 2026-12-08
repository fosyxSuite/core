package auth

import (
	"context"
	"errors"
)

// seedTestAccount maakt een testaccount aan of werkt het bij (APP-CONTRACT: idempotent, nooit dubbel).
// Een bestaand account krijgt het opgegeven wachtwoord, de opgegeven rol en wordt gedeblokkeerd,
// zodat de testgebruikers uit TEST_ACCOUNTS altijd bekende, werkende logins zijn.
func seedTestAccount(ctx context.Context, env Env, a SeedAccount) error {
	u, err := env.Store.GetUserByUsername(ctx, a.Username)
	if errors.Is(err, ErrNotFound) {
		return createSeedUser(ctx, env, a)
	}
	if err != nil {
		return err
	}
	if VerifyPassword(a.Password, u.PasswordHash) && u.Role == a.Role && !u.Blocked {
		return nil
	}
	hash, err := newPasswordHash(a.Password)
	if err != nil {
		return err
	}
	u.PasswordHash, u.Role, u.Blocked = hash, a.Role, false
	return env.Store.UpdateUser(ctx, &u)
}
