package license

import (
	"context"
	"errors"
	"fmt"
	"fosyx-platform/platform"
)

// Acties: één functie per endpoint. De HTTP-laag (gen_handler.go) roept ze aan.
// Gebruik env.Store voor opslag, env.Now() voor de tijd en env.Events voor live-events.

// IssueLicense — POST /api/v1/licenses.
// Geeft een getekende licentiesleutel uit. Stappen: (1) fields = ValidateCreateLicense(req.Body, env.Now()) (logic_issue.go);
// bij fouten return FieldError{Fields: fields} (400 met uitleg per veld). (2) value = LookupEnv("LICENSE_PRIVATE_KEY")
// (types.go); priv, err = LoadPrivateKey(value, ReadFile); bij een fout return ErrNotConfigured (503). (3) keyID, err =
// NewKeyID(RandSource); payload, err = BuildPayload(IssueInput{Customer: req.Body.Customer, Expires: req.Body.ExpiresAt,
// MaxNodes: req.Body.MaxNodes}, env.Now().UTC(), keyID); key, err = Sign(priv, payload). (4) rec = NewLicenseRecord(payload, key);
// createLicense(ctx, env.Deps.KV, &rec) (kvstore.go; zet rec.ID). (5) return ToLicenseView(rec, env.Now()).
// Fouten: ErrValidation, ErrNotConfigured.
func IssueLicense(ctx context.Context, env Env, who platform.Principal, req IssueLicenseRequest) (LicenseView, error) {
	// 1. Validate body
	fields := ValidateCreateLicense(req.Body, env.Now())
	if len(fields) > 0 {
		return LicenseView{}, FieldError{Fields: fields}
	}

	// 2. Load private key
	value := LookupEnv(PrivateKeyEnvName)
	priv, err := LoadPrivateKey(value, ReadFile)
	if err != nil {
		return LicenseView{}, fmt.Errorf("%w: %v", ErrNotConfigured, err)
	}

	// 3. Build payload and sign
	keyID, err := NewKeyID(RandSource)
	if err != nil {
		return LicenseView{}, err
	}
	payload, err := BuildPayload(IssueInput{
		Customer: req.Body.Customer,
		Expires:  req.Body.ExpiresAt,
		MaxNodes: req.Body.MaxNodes,
	}, env.Now().UTC(), keyID)
	if err != nil {
		return LicenseView{}, err
	}
	key, err := Sign(priv, payload)
	if err != nil {
		return LicenseView{}, err
	}

	// 4. Persist record
	rec := NewLicenseRecord(payload, key)
	if err := createLicense(ctx, env.Deps.KV, &rec); err != nil {
		return LicenseView{}, err
	}

	// 5. Return view
	return ToLicenseView(rec, env.Now()), nil
}

// ListLicenses — GET /api/v1/licenses.
// Pagina met uitgegeven licenties, nieuwste eerst, zonder privésleutel. Stappen: (1) limit, offset, fields =
// ValidatePaging(req.Limit, req.Offset); bij fouten return FieldError{Fields: fields}. (2) recs, total, err =
// listLicenses(ctx, env.Deps.KV, limit, offset) (kvstore.go). (3) zet elke rec om met ToLicenseView(rec, env.Now()) naar een
// []LicenseView (niet-nil). (4) return PageLicenses(views, total, limit, offset).
// Fouten: ErrValidation.
func ListLicenses(ctx context.Context, env Env, who platform.Principal, req ListLicensesRequest) (LicensePage, error) {
	// 1. Validate paging
	limit, offset, fields := ValidatePaging(req.Limit, req.Offset)
	if len(fields) > 0 {
		return PageLicenses(nil, 0, limit, offset), fmt.Errorf("%w: %v", ErrValidation, fields)
	}

	// 2. List from KV
	recs, total, err := listLicenses(ctx, env.Deps.KV, limit, offset)
	if err != nil {
		return PageLicenses(nil, 0, limit, offset), err
	}

	// 3. Convert records to views
	views := make([]LicenseView, 0, len(recs))
	for _, rec := range recs {
		views = append(views, ToLicenseView(rec, env.Now()))
	}

	// 4. Return paginated result
	return PageLicenses(views, total, limit, offset), nil
}

// GetLicense — GET /api/v1/licenses/{id}.
// (1) rec, err = loadLicense(ctx, env.Deps.KV, req.ID) (kvstore.go; onbekend geeft ErrNotFound; fout teruggeven).
// (2) return ToLicenseView(rec, env.Now()).
// Fouten: ErrNotFound.
func GetLicense(ctx context.Context, env Env, who platform.Principal, req GetLicenseRequest) (LicenseView, error) {
	rec, err := loadLicense(ctx, env.Deps.KV, req.ID)
	if err != nil {
		// propagate ErrNotFound or other errors unchanged
		return LicenseView{}, err
	}
	return ToLicenseView(rec, env.Now()), nil
}

// RevokeLicense — POST /api/v1/licenses/{id}/revoke.
// Registreert dat een licentie is ingetrokken (alleen een registratie; offline verificatie kent geen intrekking).
// (1) rec, err = loadLicense(ctx, env.Deps.KV, req.ID); fout teruggeven (ErrNotFound blijft). (2) rec = RevokeRecord(rec, env.Now())
// (houdt een eerdere RevokedAt vast, dus twee keer intrekken is geen fout). (3) saveLicense(ctx, env.Deps.KV, rec); fout
// teruggeven. (4) return ToLicenseView(rec, env.Now()).
// Fouten: ErrNotFound.
func RevokeLicense(ctx context.Context, env Env, who platform.Principal, req RevokeLicenseRequest) (LicenseView, error) {
	// (1) load the license record
	rec, err := loadLicense(ctx, env.Deps.KV, req.ID)
	if err != nil {
		// preserve ErrNotFound
		if errors.Is(err, ErrNotFound) {
			return LicenseView{}, fmt.Errorf("%w: %v", ErrNotFound, err)
		}
		return LicenseView{}, err
	}

	// (2) mark as revoked
	rec = RevokeRecord(rec, env.Now())

	// (3) persist the updated record
	if err := saveLicense(ctx, env.Deps.KV, rec); err != nil {
		return LicenseView{}, err
	}

	// (4) return the view
	return ToLicenseView(rec, env.Now()), nil
}
