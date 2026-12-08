package auth

import "time"

// Rollen: precies admin en user.
const (
	RoleAdmin = "admin"
	RoleUser  = "user"
)

// DefaultTokenTTLSeconds is de geldigheid van een token als AUTH_TOKEN_TTL_SECONDS ontbreekt of ongeldig is.
const DefaultTokenTTLSeconds = 3600

// Wachtwoordregels en paginering.
const (
	MinPasswordLength = 12
	MaxPasswordLength = 200
	DefaultListLimit  = 50
	MaxListLimit      = 200
)

// Grenzen voor nieuwe gebruikers.
const (
	MinUsernameLength = 3
	MaxUsernameLength = 100
	MaxEmailLength    = 255
)

// PasswordIterations is het aantal PBKDF2-rondes voor nieuwe hashes (een var zodat tests het kunnen verlagen).
// De hash bevat zijn eigen aantal, dus verifiëren blijft werken als dit later verandert.
var PasswordIterations = 600000

// LoginInput is de body van POST /api/v1/auth/login.
type LoginInput struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

// LoginResult is het antwoord op een geslaagde login. TenantID is de tenant van de sessie.
type LoginResult struct {
	Token     string `json:"token"`
	ExpiresIn int64  `json:"expires_in"`
	Role      string `json:"role"`
	TenantID  int64  `json:"tenant_id"`
}

// CurrentUser is het antwoord van GET /api/v1/auth/me.
type CurrentUser struct {
	ID       int64  `json:"id"`
	Username string `json:"username"`
	Role     string `json:"role"`
	TenantID int64  `json:"tenant_id"`
}

// CreateUserInput is de body van POST /api/v1/users.
type CreateUserInput struct {
	Username string `json:"username"`
	Email    string `json:"email"`
	Password string `json:"password"`
	Role     string `json:"role"`
}

// UpdateUserInput is de body van PATCH /api/v1/users/{id}. Alleen meegegeven velden (niet nil) worden gewijzigd.
// Active=false blokkeert de gebruiker (Blocked=true), Active=true deblokkeert.
type UpdateUserInput struct {
	Email  *string `json:"email"`
	Role   *string `json:"role"`
	Active *bool   `json:"active"`
}

// UserView is het enige weergavetype voor één gebruiker in POST en GET /api/v1/users[/{id}]. Nooit wachtwoord of hash.
type UserView struct {
	ID        int64     `json:"id"`
	TenantID  int64     `json:"tenant_id"`
	Username  string    `json:"username"`
	Email     string    `json:"email"`
	Role      string    `json:"role"`
	Blocked   bool      `json:"blocked"`
	CreatedAt time.Time `json:"created_at"`
}

// UserPage is het antwoord van GET /api/v1/users: {items,total,limit,offset}.
// Total is het aantal gebruikers dat aan het filter voldoet (los van limit/offset).
type UserPage struct {
	Items  []UserView `json:"items"`
	Total  int        `json:"total"`
	Limit  int        `json:"limit"`
	Offset int        `json:"offset"`
}

// ChangePasswordInput is de body van POST /api/v1/auth/password.
type ChangePasswordInput struct {
	CurrentPassword string `json:"current_password"`
	NewPassword     string `json:"new_password"`
}

// SeedAccount is een account dat bij de eerste inlogpoging wordt aangemaakt.
type SeedAccount struct {
	Username string
	Password string
	Role     string
}

// SeedConfig bundelt de omgevingsvariabelen die auth gebruikt.
type SeedConfig struct {
	ExplicitAdmin     bool   // true als ADMIN_PASSWORD gezet is: beginadmin wordt altijd aangemaakt
	BootstrapUser     string // ADMIN_USERNAME, anders BOOTSTRAP_ADMIN_USER
	BootstrapPassword string // ADMIN_PASSWORD, anders BOOTSTRAP_ADMIN_PASSWORD
	TestAccounts      string // TEST_ACCOUNTS
	TokenTTLSeconds   string // AUTH_TOKEN_TTL_SECONDS
}
