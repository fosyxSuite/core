package platform

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"time"
)

// sessionKey is de Redis-sleutel van een token. Alleen de SHA-256 van het token wordt bewaard,
// zodat een uitgelezen Redis geen bruikbare tokens oplevert.
func sessionKey(token string) string {
	sum := sha256.Sum256([]byte(token))
	return "session:" + hex.EncodeToString(sum[:])
}

// NewToken maakt een ondoorzichtig token van 32 willekeurige bytes (64 hex-tekens).
func NewToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

// SaveSession bewaart p onder token met de gegeven geldigheidsduur.
func SaveSession(ctx context.Context, kv KeyValueStore, token string, p Principal, ttl time.Duration) error {
	raw, err := json.Marshal(p)
	if err != nil {
		return err
	}
	return kv.Set(ctx, sessionKey(token), string(raw), ttl)
}

// LoadSession geeft de Principal bij token (met Token ingevuld); false als onbekend of verlopen.
func LoadSession(ctx context.Context, kv KeyValueStore, token string) (Principal, bool) {
	if kv == nil || token == "" {
		return Principal{}, false
	}
	raw, err := kv.Get(ctx, sessionKey(token))
	if err != nil {
		return Principal{}, false
	}
	var p Principal
	if json.Unmarshal([]byte(raw), &p) != nil {
		return Principal{}, false
	}
	p.Token = token
	return p, true
}

// DeleteSession beëindigt de sessie van token (geen fout als hij al weg is).
func DeleteSession(ctx context.Context, kv KeyValueStore, token string) error {
	_, err := kv.Delete(ctx, sessionKey(token))
	return err
}
