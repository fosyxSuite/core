// Code gegenereerd door DevTeam2 uit spec.yaml. NIET MET DE HAND WIJZIGEN: pas de spec aan.

package auth

import (
	"errors"
	"time"
)

// User is een rij uit de tabel users.
type User struct {
	ID           int64     `json:"id" db:"id"`
	TenantID     int64     `json:"tenant_id" db:"tenant_id"`
	Username     string    `json:"username" db:"username"`
	Email        string    `json:"email" db:"email"`
	PasswordHash string    `json:"password_hash" db:"password_hash"`
	Role         string    `json:"role" db:"role"`
	Blocked      bool      `json:"blocked" db:"blocked"`
	CreatedAt    time.Time `json:"created_at" db:"created_at"`
}

// ApiKey is een rij uit de tabel api_keys.
type ApiKey struct {
	ID        int64     `json:"id" db:"id"`
	TenantID  int64     `json:"tenant_id" db:"tenant_id"`
	UserID    int64     `json:"user_id" db:"user_id"`
	Name      string    `json:"name" db:"name"`
	Prefix    string    `json:"prefix" db:"prefix"`
	KeyHash   string    `json:"key_hash" db:"key_hash"`
	Revoked   bool      `json:"revoked" db:"revoked"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

// LoginRequest is de invoer van POST /api/v1/auth/login.
type LoginRequest struct {
	Body LoginInput // JSON-body
}

// MeRequest is de invoer van GET /api/v1/auth/me.
type MeRequest struct {
}

// LogoutRequest is de invoer van POST /api/v1/auth/logout.
type LogoutRequest struct {
}

// ChangePasswordRequest is de invoer van POST /api/v1/auth/password.
type ChangePasswordRequest struct {
	Body ChangePasswordInput // JSON-body
}

// ListUsersRequest is de invoer van GET /api/v1/users.
type ListUsersRequest struct {
	Limit  int    // query ?limit=
	Offset int    // query ?offset=
	Role   string // query ?role=
	Q      string // query ?q=
}

// CreateUserRequest is de invoer van POST /api/v1/users.
type CreateUserRequest struct {
	Body CreateUserInput // JSON-body
}

// GetUserRequest is de invoer van GET /api/v1/users/{id}.
type GetUserRequest struct {
	ID int64 // pad
}

// UpdateUserRequest is de invoer van PATCH /api/v1/users/{id}.
type UpdateUserRequest struct {
	ID   int64           // pad
	Body UpdateUserInput // JSON-body
}

// DeleteUserRequest is de invoer van DELETE /api/v1/users/{id}.
type DeleteUserRequest struct {
	ID int64 // pad
}

// CreateApiKeyRequest is de invoer van POST /api/v1/users/{id}/api-keys.
type CreateApiKeyRequest struct {
	ID   int64             // pad
	Body CreateApiKeyInput // JSON-body
}

// ListApiKeysRequest is de invoer van GET /api/v1/users/{id}/api-keys.
type ListApiKeysRequest struct {
	ID int64 // pad
}

// RevokeApiKeyRequest is de invoer van DELETE /api/v1/users/{id}/api-keys/{keyId}.
type RevokeApiKeyRequest struct {
	ID    int64 // pad
	KeyId int64 // pad
}

// Fouten van deze feature; de handler zet ze om naar de HTTP-status uit de spec.
var (
	ErrValidation               = errors.New("validation failed")
	ErrInvalidCredentials       = errors.New("invalid username or password")
	ErrWrongPassword            = errors.New("current password is incorrect")
	ErrConflict                 = errors.New("username or email already exists")
	ErrLastAdmin                = errors.New("the last active admin cannot be removed, blocked or demoted")
	ErrNotFound           error = notFoundError{}
)

// errorStatus koppelt elke fout aan zijn HTTP-status.
var errorStatus = []struct {
	err    error
	status int
}{
	{ErrValidation, 400},
	{ErrInvalidCredentials, 401},
	{ErrWrongPassword, 400},
	{ErrConflict, 409},
	{ErrLastAdmin, 409},
	{ErrNotFound, 404},
}

// notFoundError is ErrNotFound. Elke feature heeft er een; ze zijn voor errors.Is aan elkaar gelijk, zodat
// "niet gevonden" uit de store van een andere feature ook als ErrNotFound (404) telt.
type notFoundError struct{}

func (notFoundError) Error() string { return "not found" }

// IsNotFound markeert dit als de gedeelde niet-gevonden-fout.
func (notFoundError) IsNotFound() bool { return true }

// Is maakt errors.Is(err, X.ErrNotFound) waar voor de ErrNotFound van elke feature.
func (notFoundError) Is(target error) bool {
	t, ok := target.(interface{ IsNotFound() bool })
	return ok && t.IsNotFound()
}
