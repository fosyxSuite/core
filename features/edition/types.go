package edition

import (
	"context"
	"crypto/ed25519"
	"time"

	"fosyx-platform/features/license"
)

// Namen van de edities.
const (
	EditionCE = "CE"
	EditionEE = "EE"
)

// Tijden van het cluster: elke node meldt zich elke HeartbeatInterval opnieuw aan; na NodeTTL zonder melding
// telt hij niet meer mee.
const (
	HeartbeatInterval = 10 * time.Second
	NodeTTL           = 30 * time.Second
)

// ActivateInput is de body van POST /api/v1/edition/activate.
type ActivateInput struct {
	Key string `json:"key"`
}

// EditionView is de API-uitvoer. Bij CE staan alleen edition en cluster_mode in de JSON.
type EditionView struct {
	Edition     string     `json:"edition"`
	Customer    string     `json:"customer,omitempty"`
	MaxNodes    int        `json:"max_nodes,omitempty"`
	ClusterMode bool       `json:"cluster_mode"`
	ExpiresAt   *time.Time `json:"expires_at,omitempty"`
}

// State is de toestand van de editie van één node. Payload nil = CE.
type State struct {
	Payload     *license.Payload
	ClusterMode bool
}

// Runtime bundelt wat de acties nodig hebben: de manager, de publieke sleutel (leeg = niet ingesteld) en of de
// testmodus aan staat (dan werken de vaste testsleutels uit testkeys.go).
type Runtime struct {
	Manager  *Manager
	Pub      ed25519.PublicKey
	TestMode bool
}

// ClusterMembership houdt bij welke nodes actief zijn. Implementaties: MemMembership en RedisMembership.
type ClusterMembership interface {
	// Register meldt nodeID aan of vernieuwt zijn aanmelding (geldig NodeTTL).
	Register(ctx context.Context, nodeID string) error
	// Active geeft de id's van alle nodes met een geldige aanmelding (gesorteerd, niet-nil).
	Active(ctx context.Context) ([]string, error)
	// Leave verwijdert nodeID direct.
	Leave(ctx context.Context, nodeID string) error
}
