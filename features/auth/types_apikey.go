package auth

import "time"

// APIKeyPrefix begint elk API-sleutelgeheim; de middleware herkent hiermee een sleutel (en geen sessietoken of JWT).
const APIKeyPrefix = "fxk_"

// MaxKeyNameLength is de maximale lengte van de naam van een API-sleutel.
const MaxKeyNameLength = 64

// CreateApiKeyInput is de body van POST /api/v1/users/{id}/api-keys.
type CreateApiKeyInput struct {
	Name string `json:"name"`
}

// ApiKeyView is één sleutel in de lijst: nooit hash of geheim. Status is "active" of "revoked".
type ApiKeyView struct {
	ID        int64     `json:"id"`
	UserID    int64     `json:"user_id"`
	Name      string    `json:"name"`
	Prefix    string    `json:"prefix"`
	Revoked   bool      `json:"revoked"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
}

// ApiKeyCreated is het antwoord op het aanmaken: de view plus het geheim, dat alleen hier ooit voorkomt.
type ApiKeyCreated struct {
	ApiKeyView
	Secret string `json:"secret"`
}
