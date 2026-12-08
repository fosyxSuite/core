package license

import (
	"crypto/ed25519"
	"crypto/rand"
	"io"
	"os"
	"time"
)

// Status is de uitkomst van een verificatie.
type Status string

const (
	StatusValid            Status = "valid"
	StatusExpired          Status = "expired"
	StatusInvalidSignature Status = "invalid_signature"
	StatusMalformed        Status = "malformed"
)

// Payload is de ondertekende inhoud van een licentiesleutel.
type Payload struct {
	Customer  string    `json:"customer"`
	IssuedAt  time.Time `json:"issued_at"`
	ExpiresAt time.Time `json:"expires_at"`
	MaxNodes  int       `json:"max_nodes"`
	KeyID     string    `json:"key_id"`
}

// Result is wat Verify teruggeeft. Payload is gevuld bij valid en expired.
type Result struct {
	Status  Status
	Payload Payload
}

// BuiltinPublicKey is de ingebouwde publieke sleutel (base64, standaard of url). Leeg in de repo.
// Bij het bouwen te zetten met -ldflags "-X fosyx-platform/features/license.BuiltinPublicKey=...".
var BuiltinPublicKey = ""

// PublicKey is een alias voor leesbaarheid.
type PublicKey = ed25519.PublicKey

// Statussen van een uitgegeven licentie in de API.
const (
	LicenseActive  = "active"
	LicenseExpired = "expired"
	LicenseRevoked = "revoked"
)

// Grenzen voor de lijst.
const (
	DefaultListLimit = 50
	MaxListLimit     = 200
)

// PrivateKeyEnvName is de omgevingsvariabele met pad of waarde van de PEM-privésleutel.
const PrivateKeyEnvName = "LICENSE_PRIVATE_KEY"

// Vervangbare bronnen van de uitgeversfunctie; tests zetten ze om (geen globale staat in logic.go zelf).
var (
	LookupEnv            = os.Getenv
	ReadFile             = os.ReadFile
	RandSource io.Reader = rand.Reader
)

// CreateLicenseInput is de body van POST /api/v1/licenses. ExpiresAt is "YYYY-MM-DD".
type CreateLicenseInput struct {
	Customer  string `json:"customer"`
	ExpiresAt string `json:"expires_at"`
	MaxNodes  int    `json:"max_nodes"`
}

// LicenseRecord is wat in Redis staat (JSON). Bevat nooit de privésleutel.
type LicenseRecord struct {
	ID        int64      `json:"id"`
	Customer  string     `json:"customer"`
	MaxNodes  int        `json:"max_nodes"`
	KeyID     string     `json:"key_id"`
	IssuedAt  time.Time  `json:"issued_at"`
	ExpiresAt time.Time  `json:"expires_at"`
	Key       string     `json:"key"`
	RevokedAt *time.Time `json:"revoked_at,omitempty"`
}

// LicenseView is de API-uitvoer van een licentie.
type LicenseView struct {
	ID        int64      `json:"id"`
	Customer  string     `json:"customer"`
	MaxNodes  int        `json:"max_nodes"`
	KeyID     string     `json:"key_id"`
	IssuedAt  time.Time  `json:"issued_at"`
	ExpiresAt time.Time  `json:"expires_at"`
	Status    string     `json:"status"`
	RevokedAt *time.Time `json:"revoked_at,omitempty"`
	Key       string     `json:"key"`
}

// LicensePage is een pagina licenties met tellers.
type LicensePage struct {
	Items  []LicenseView `json:"items"`
	Total  int           `json:"total"`
	Limit  int           `json:"limit"`
	Offset int           `json:"offset"`
}
