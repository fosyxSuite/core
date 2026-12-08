package hosttoken

import "context"

// runSetup voert de hele inrichting uit met client c voor de al gevalideerde invoer in (standaardwaarden ingevuld).
// Volgorde (stopt bij de eerste fout; maakt NIETS aan als stap 1 mislukt):
// (1) c.Authenticate. (2) tokenExists via c.TokenExists(in.User, in.TokenName): bestaat het en !in.Replace => return
// ErrTokenExists, VÓÓR elke wijziging. (3) ensureAccess(ctx, c, in). (4) issueToken(ctx, c, in) geeft het geheim.
// (5) connectionOK := c.VerifyToken(ctx, id, secret) == nil (een mislukte test is GEEN fout). Return
// TokenSetupResult{TokenID: TokenIDFor(...), TokenSecret: secret, ConnectionOK: connectionOK}.
func runSetup(ctx context.Context, c AdminClient, in TokenSetupInput) (TokenSetupResult, error) {
	if err := c.Authenticate(ctx); err != nil {
		return TokenSetupResult{}, err
	}

	exists, err := c.TokenExists(ctx, in.User, in.TokenName)
	if err != nil {
		return TokenSetupResult{}, err
	}
	if exists && !in.Replace {
		return TokenSetupResult{}, ErrTokenExists
	}

	if err := ensureAccess(ctx, c, in); err != nil {
		return TokenSetupResult{}, err
	}

	secret, err := issueToken(ctx, c, in)
	if err != nil {
		return TokenSetupResult{}, err
	}

	tokenID := TokenIDFor(in.User, in.TokenName)
	connectionOK := c.VerifyToken(ctx, tokenID, secret) == nil

	return TokenSetupResult{
		TokenID:      tokenID,
		TokenSecret:  secret,
		ConnectionOK: connectionOK,
	}, nil
}

// ensureAccess maakt idempotent de gebruiker (c.EnsureUser), de rol met RolePrivileges() (c.EnsureRole) en de ACL
// op ACLPath met propagate (c.SetACL(ctx, ACLPath, in.Role, in.User)). Fouten ongewijzigd teruggeven.
func ensureAccess(ctx context.Context, c AdminClient, in TokenSetupInput) error {
	if err := c.EnsureUser(ctx, in.User); err != nil {
		return err
	}
	if err := c.EnsureRole(ctx, in.Role, RolePrivileges()); err != nil {
		return err
	}
	return c.SetACL(ctx, ACLPath, in.Role, in.User)
}

// issueToken maakt het token: bestaat het al en in.Replace, dan eerst c.DeleteToken; daarna c.CreateToken.
// (Bestaat het al en !in.Replace: ErrTokenExists, ook als runSetup dat al controleerde.) Geeft het geheim terug.
func issueToken(ctx context.Context, c AdminClient, in TokenSetupInput) (string, error) {
	exists, err := c.TokenExists(ctx, in.User, in.TokenName)
	if err != nil {
		return "", err
	}
	if exists {
		if !in.Replace {
			return "", ErrTokenExists
		}
		if err := c.DeleteToken(ctx, in.User, in.TokenName); err != nil {
			return "", err
		}
	}
	return c.CreateToken(ctx, in.User, in.TokenName)
}
