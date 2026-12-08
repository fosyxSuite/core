package auth

import "strings"

// NormalizeEmail geeft email zonder omringende spaties en in kleine letters.
func NormalizeEmail(s string) string {
	return strings.ToLower(strings.TrimSpace(s))
}

// ToUserView zet een User om naar UserView (zonder PasswordHash).
func ToUserView(u User) UserView {
	return UserView{ID: u.ID, TenantID: u.TenantID, Username: u.Username, Email: u.Email, Role: u.Role, Blocked: u.Blocked, CreatedAt: u.CreatedAt}
}

// IsValidEmail: true for a simple valid e‑mail address: exactly one '@', a non‑empty local part without
// spaces, and a domain with at least one dot that does not start or end with a dot, without spaces; and
// at most MaxEmailLength characters. The input is not trimmed (spaces inside are invalid).
func IsValidEmail(s string) bool {
	// Quick length check
	if len(s) == 0 || len(s) > MaxEmailLength {
		return false
	}

	// Must contain exactly one '@'
	at := -1
	for i, c := range s {
		if c == '@' {
			if at != -1 {
				return false // second '@'
			}
			at = i
		}
	}
	if at == -1 {
		return false // no '@'
	}

	local := s[:at]
	domain := s[at+1:]

	// Local part must be non‑empty and contain no spaces
	if len(local) == 0 || strings.ContainsAny(local, " \t\r\n") {
		return false
	}

	// Domain must be non‑empty, contain at least one dot,
	// not start or end with a dot, and contain no spaces
	if len(domain) == 0 || strings.ContainsAny(domain, " \t\r\n") {
		return false
	}
	if !strings.Contains(domain, ".") {
		return false
	}
	if domain[0] == '.' || domain[len(domain)-1] == '.' {
		return false
	}

	return true
}

// ValidateNewUser controleert de body van POST /api/v1/users; per veld één uitleg (Engels, eerste fout die geldt),
// geen fouten -> lege (niet-nil) map. Sleutels zijn de json-namen:
//   - "username": na NormalizeUsername leeg -> "is required"; korter dan MinUsernameLength of langer dan
//     MaxUsernameLength -> "must be between 3 and 100 characters"; bevat een spatie -> "must not contain spaces".
//   - "email": na NormalizeEmail leeg -> "is required"; !IsValidEmail(genormaliseerd) -> "must be a valid email address".
//   - "password": leeg -> "is required"; len < MinPasswordLength -> "must be at least 12 characters";
//     len > MaxPasswordLength -> "is too long".
//   - "role": leeg -> "is required"; !IsValidRole(role) -> "must be admin or user".
func ValidateNewUser(in CreateUserInput) map[string]string {
	// Use a map to preserve insertion order of checks (not required but deterministic for tests)
	errs := make(map[string]string)

	// Username
	username := strings.TrimSpace(in.Username)
	if username == "" {
		errs["username"] = "is required"
	} else {
		if len(username) < MinUsernameLength || len(username) > MaxUsernameLength {
			errs["username"] = "must be between 3 and 100 characters"
		} else if strings.Contains(username, " ") {
			errs["username"] = "must not contain spaces"
		}
	}

	// Email
	email := NormalizeEmail(in.Email)
	if email == "" {
		errs["email"] = "is required"
	} else if !IsValidEmail(email) {
		errs["email"] = "must be a valid email address"
	}

	// Password
	pw := in.Password
	if pw == "" {
		errs["password"] = "is required"
	} else {
		if len(pw) < MinPasswordLength {
			errs["password"] = "must be at least 12 characters"
		} else if len(pw) > MaxPasswordLength {
			errs["password"] = "is too long"
		}
	}

	// Role
	role := strings.TrimSpace(in.Role)
	if role == "" {
		errs["role"] = "is required"
	} else if role != RoleAdmin && role != RoleUser {
		errs["role"] = "must be admin or user"
	}

	// Return a non‑nil map even if it is empty
	return errs
}
