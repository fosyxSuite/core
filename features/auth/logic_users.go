package auth

import "strings"

// FieldError is een validatiefout met een uitleg per veld. Error() is bv. "new_password: must be at least 12 characters"
// en bevat bewust NIET de tekst "validation failed", zodat de HTTP-laag de veldnaam in het antwoord laat staan.
// errors.Is(err, ErrValidation) is true, dus de status is 400.
type FieldError struct {
	Fields map[string]string
}

func (e FieldError) Error() string { return FormatFieldErrors(e.Fields) }

// Is laat errors.Is(e, ErrValidation) slagen.
func (e FieldError) Is(target error) bool { return target == ErrValidation }

// ValidatePasswordChange controleert de body van POST /api/v1/auth/password; geeft per veld een uitleg
// (Engels), geen fouten -> lege (niet-nil) map.
//   - "current_password": leeg -> "is required".
//   - "new_password": leeg -> "is required"; korter dan MinPasswordLength tekens (bytes via len) ->
//     "must be at least 12 characters"; langer dan MaxPasswordLength -> "is too long";
//     gelijk aan current_password -> "must differ from current_password".
//     Eén fout per veld (eerste die geldt, in deze volgorde).
func ValidatePasswordChange(in ChangePasswordInput) map[string]string {
	// always return a non-nil map
	errs := make(map[string]string)

	// current_password must not be empty
	if strings.TrimSpace(in.CurrentPassword) == "" {
		errs["current_password"] = "is required"
	}

	// new_password validations
	if strings.TrimSpace(in.NewPassword) == "" {
		errs["new_password"] = "is required"
	} else {
		if len(in.NewPassword) < MinPasswordLength {
			errs["new_password"] = "must be at least 12 characters"
		} else if len(in.NewPassword) > MaxPasswordLength {
			errs["new_password"] = "is too long"
		} else if in.NewPassword == in.CurrentPassword {
			errs["new_password"] = "must differ from current_password"
		}
	}

	return errs
}

// ValidatePaging controleert limit en offset van GET /api/v1/users en geeft de te gebruiken waarden.
// limit 0 (niet opgegeven) -> DefaultListLimit; limit < 0 of > MaxListLimit -> fields["limit"] = "must be between 1 and 200";
// offset < 0 -> fields["offset"] = "must be 0 or more". Bij fouten is fields gevuld (niet-nil); zonder fouten is
// fields een lege (niet-nil) map.
func ValidatePaging(limit, offset int) (int, int, map[string]string) {
	fields := map[string]string{}
	// Validate limit
	if limit == 0 {
		limit = DefaultListLimit
	} else if limit < 1 || limit > MaxListLimit {
		fields["limit"] = "must be between 1 and 200"
	}
	// Validate offset
	if offset < 0 {
		fields["offset"] = "must be 0 or more"
	}
	return limit, offset, fields
}
