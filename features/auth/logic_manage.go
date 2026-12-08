package auth

import "strings"

// ValidateUserUpdate controleert de body van PATCH /api/v1/users/{id}; per veld één uitleg (Engels), geen fouten ->
// lege (niet-nil) map. Sleutels zijn de json-namen:
//   - alle drie velden nil -> fields["body"] = "at least one of email, role, active is required".
//   - "email" (alleen als gezet): na NormalizeEmail leeg -> "is required"; !IsValidEmail(genormaliseerd) ->
//     "must be a valid email address".
//   - "role" (alleen als gezet): leeg na TrimSpace -> "is required"; !IsValidRole(role) -> "must be admin or user".
//   - "active": nooit een fout.
func ValidateUserUpdate(in UpdateUserInput) map[string]string {
	errs := make(map[string]string)

	// Check that at least one field is provided
	if in.Email == nil && in.Role == nil && in.Active == nil {
		errs["body"] = "at least one of email, role, active is required"
		return errs
	}

	// Email validation
	if in.Email != nil {
		email := NormalizeEmail(*in.Email)
		if email == "" {
			errs["email"] = "is required"
		} else if !IsValidEmail(email) {
			errs["email"] = "must be a valid email address"
		}
	}

	// Role validation
	if in.Role != nil {
		role := strings.TrimSpace(*in.Role)
		if role == "" {
			errs["role"] = "is required"
		} else if !IsValidRole(role) {
			errs["role"] = "must be admin or user"
		}
	}

	// Active has no validation errors

	return errs
}

// ApplyUserUpdate geeft een kopie van u met de gezette velden toegepast: Email = NormalizeEmail(*in.Email),
// Role = strings.TrimSpace(*in.Role), Blocked = !*in.Active. Velden die nil zijn blijven ongewijzigd;
// PasswordHash, ID, TenantID, Username en CreatedAt veranderen nooit. Het origineel u wordt niet aangepast.
func ApplyUserUpdate(u User, in UpdateUserInput) User {
	// maak een kopie zodat het origineel niet wordt aangepast
	out := u

	// update email als opgegeven
	if in.Email != nil {
		// trim spaces, lower case, trim again
		e := strings.TrimSpace(*in.Email)
		e = strings.ToLower(e)
		e = strings.TrimSpace(e)
		out.Email = e
	}

	// update role als opgegeven
	if in.Role != nil {
		out.Role = strings.TrimSpace(*in.Role)
	}

	// update blocked status als active opgegeven
	if in.Active != nil {
		out.Blocked = !*in.Active
	}

	return out
}

// WouldRemoveLastAdmin: true als de wijziging van before naar after de enige actieve admin van de tenant zou
// wegnemen. Stappen: (1) before is een actieve admin (Role == RoleAdmin en !Blocked), anders false.
// (2) after is nog een actieve admin (Role == RoleAdmin en !Blocked) -> false (er verandert niets voor het admin-zijn;
// bij verwijderen geeft de aanroeper User{} mee, dat is geen admin). (3) Zoek in admins (alle gebruikers met de rol
// admin) een andere gebruiker (ID != before.ID, TenantID == before.TenantID) die actief is (!Blocked): gevonden ->
// false, anders true.
func WouldRemoveLastAdmin(admins []User, before, after User) bool {
	// (1) before must be an active admin
	if before.Role != RoleAdmin || before.Blocked {
		return false
	}
	// (2) after must not be an active admin
	if after.Role == RoleAdmin && !after.Blocked {
		return false
	}
	// (3) look for another active admin in the same tenant
	for _, u := range admins {
		if u.ID == before.ID {
			continue
		}
		if u.TenantID != before.TenantID {
			continue
		}
		if u.Role == RoleAdmin && !u.Blocked {
			return false
		}
	}
	return true
}
