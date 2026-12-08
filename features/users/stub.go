package users

import (
	"context"
	"errors"
	"time"
)

// User represents a user in the system.
type User struct {
	ID        int64     `db:"id"`
	Email     string    `db:"email"`
	Password  string    `db:"password"`
	Name      string    `db:"name"`
	Role      string    `db:"role"`
	Status    string    `db:"status"`
	CreatedAt time.Time `db:"created_at"`
	UpdatedAt time.Time `db:"updated_at"`
}

// Store defines the persistence operations for users.
type Store interface {
	// CreateUser inserts a new user into the store.
	CreateUser(ctx context.Context, user *User) error
	// GetUser retrieves a user by its ID.
	GetUser(ctx context.Context, id int64) (*User, error)
	// ListUsers returns a paginated list of users and the total count.
	ListUsers(ctx context.Context, limit, offset int) ([]User, int, error)
	// UpdateUser updates an existing user.
	UpdateUser(ctx context.Context, user *User) error
	// DeleteUser removes a user by its ID.
	DeleteUser(ctx context.Context, id int64) error
	// GetUserByEmail retrieves a user by its email address.
	GetUserByEmail(ctx context.Context, email string) (*User, error)
}

// Auth defines authentication operations.
type Auth interface {
	// Login authenticates a user and returns a JWT token.
	Login(ctx context.Context, email, password string) (string, error)
	// Logout invalidates a token.
	Logout(ctx context.Context, token string) error
	// Me returns the user associated with a token.
	Me(ctx context.Context, token string) (*User, error)
}

// Common error values used by the users feature.
var (
	ErrNotFound   = errors.New("not found")
	ErrValidation = errors.New("validation failed")
	ErrConflict   = errors.New("conflict")
	ErrForbidden  = errors.New("forbidden")
)
