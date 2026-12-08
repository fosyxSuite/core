package hosttoken

import (
	"context"
	"fosyx-platform/platform"
)

// Acties: één functie per endpoint. De HTTP-laag (gen_handler.go) roept ze aan.
// Gebruik env.Store voor opslag, env.Now() voor de tijd en env.Events voor live-events.

// SetupToken — POST /api/v1/hosts/token-setup.
// Maakt op een Proxmox-host het API-token voor Core aan, alleen admin, zonder SSH. Stappen:
// (1) in, fields := ValidateSetupInput(req.Body); bij fouten return TokenSetupResult{}, FieldError{Fields: fields}
// (vóór elke netwerkaanroep). (2) rt, err := needRuntime(ctx) (runtime.go); fout teruggeven.
// (3) c := rt.NewClient(ClientSpec{BaseURL: in.HostURL, AdminUser: in.AdminUser, AdminPassword: in.AdminPassword,
// AdminToken: in.AdminToken, TrustFingerprint: in.TrustFingerprint}). (4) res, err := runSetup(ctx, c, in) (setup.go);
// bij een fout: rt.logf("hosttoken: setup mislukt: %s", RedactSecrets(err.Error(), in.AdminPassword, in.AdminToken))
// en geef err ongewijzigd terug (de client-fouten bevatten nooit geheimen). (5) return res, nil.
// Het beheerderswachtwoord of -token wordt nergens bewaard, gelogd of teruggegeven; ook niet bij fouten.
// Fouten: ErrValidation, ErrAdminLogin, ErrHostUnreachable, ErrCertUntrusted, ErrTokenExists, ErrProxmoxFailed.
func SetupToken(ctx context.Context, env Env, who platform.Principal, req SetupTokenRequest) (TokenSetupResult, error) {
	in, fields := ValidateSetupInput(req.Body)
	if len(fields) > 0 {
		return TokenSetupResult{}, FieldError{Fields: fields}
	}

	rt, err := needRuntime(ctx)
	if err != nil {
		return TokenSetupResult{}, err
	}

	c := rt.NewClient(ClientSpec{
		BaseURL:          in.HostURL,
		AdminUser:        in.AdminUser,
		AdminPassword:    in.AdminPassword,
		AdminToken:       in.AdminToken,
		TrustFingerprint: in.TrustFingerprint,
	})

	res, err := runSetup(ctx, c, in)
	if err != nil {
		rt.logf("hosttoken: setup mislukt: %s", RedactSecrets(err.Error(), in.AdminPassword, in.AdminToken))
		return TokenSetupResult{}, err
	}

	return res, nil
}
