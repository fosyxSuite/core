package license

import (
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

// SignBytes tekent de ruwe payload-bytes met priv en geeft de sleutel
// base64.RawURLEncoding(raw) + "." + base64.RawURLEncoding(ed25519.Sign(priv, raw)).
func SignBytes(priv ed25519.PrivateKey, raw []byte) string {
	// Encode the raw payload using RawURLEncoding
	payloadEnc := base64.RawURLEncoding.EncodeToString(raw)

	// Sign the raw payload
	sig := ed25519.Sign(priv, raw)

	// Encode the signature using RawURLEncoding
	sigEnc := base64.RawURLEncoding.EncodeToString(sig)

	// Concatenate with a dot separator
	return payloadEnc + "." + sigEnc
}

// Sign zet p om naar JSON (json.Marshal) en tekent het met SignBytes.
// Fout als customer of key_id leeg is, max_nodes < 1 of expires_at nul is (CheckPayload), of bij een marshalfout.
func Sign(priv ed25519.PrivateKey, p Payload) (string, error) {
	// Validate payload first
	if err := CheckPayload(p); err != nil {
		return "", err
	}
	// Marshal to JSON
	raw, err := json.Marshal(p)
	if err != nil {
		return "", err
	}
	// Sign the raw bytes
	return SignBytes(priv, raw), nil
}

// splitKey splitst key op precies één "." in (payload, handtekening) en decodeert beide met
// base64.RawURLEncoding. Geeft ok=false bij een ander aantal delen, een lege payload,
// ongeldige base64 of een handtekening die geen ed25519.SignatureSize (64) bytes is. Nooit een panic.
func splitKey(key string) (payload, sig []byte, ok bool) {
	parts := strings.SplitN(key, ".", 3)
	if len(parts) != 2 {
		return nil, nil, false
	}
	// Decode payload
	p, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil || len(p) == 0 {
		return nil, nil, false
	}
	// Decode signature
	s, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil || len(s) != ed25519.SignatureSize {
		return nil, nil, false
	}
	return p, s, true
}

// ParsePayload leest JSON naar een Payload (json.Unmarshal). Fout bij ongeldige JSON.
// Daarna CheckPayload; die fout wordt teruggegeven.
func ParsePayload(raw []byte) (Payload, error) {
	var p Payload
	if err := json.Unmarshal(raw, &p); err != nil {
		return p, err
	}
	if err := CheckPayload(p); err != nil {
		return p, err
	}
	return p, nil
}

// CheckPayload valideert: Customer en KeyID niet leeg (na strings.TrimSpace), MaxNodes >= 1,
// ExpiresAt en IssuedAt niet nul, ExpiresAt na IssuedAt. Geeft nil of een fout die het veld noemt.
func CheckPayload(p Payload) error {
	// Customer must not be empty after trimming whitespace
	if s := strings.TrimSpace(p.Customer); s == "" {
		return fmt.Errorf("customer")
	}
	// KeyID must not be empty after trimming whitespace
	if s := strings.TrimSpace(p.KeyID); s == "" {
		return fmt.Errorf("key_id")
	}
	// MaxNodes must be at least 1
	if p.MaxNodes < 1 {
		return fmt.Errorf("max_nodes")
	}
	// IssuedAt must not be the zero value
	if p.IssuedAt.IsZero() {
		return fmt.Errorf("issued_at")
	}
	// ExpiresAt must not be the zero value
	if p.ExpiresAt.IsZero() {
		return fmt.Errorf("expires_at")
	}
	// ExpiresAt must be after IssuedAt
	if !p.ExpiresAt.After(p.IssuedAt) {
		return fmt.Errorf("expires_at")
	}
	return nil
}

// ParsePublicKey decodeert s (spaties eromheen negeren) als base64: eerst RawURLEncoding,
// StdEncoding en RawStdEncoding als terugval. Fout als de lengte niet ed25519.PublicKeySize (32) is.
func ParsePublicKey(s string) (ed25519.PublicKey, error) {
	// Trim surrounding whitespace
	s = strings.TrimSpace(s)
	if s == "" {
		return nil, fmt.Errorf("empty public key")
	}

	// Helper to decode with a given encoding
	tryDecode := func(enc *base64.Encoding) ([]byte, error) {
		b, err := enc.DecodeString(s)
		if err != nil {
			return nil, err
		}
		if len(b) != ed25519.PublicKeySize {
			return nil, fmt.Errorf("invalid key length: %d", len(b))
		}
		return b, nil
	}

	// Try RawURLEncoding first
	if b, err := tryDecode(base64.RawURLEncoding); err == nil {
		return ed25519.PublicKey(b), nil
	}
	// Then StdEncoding
	if b, err := tryDecode(base64.StdEncoding); err == nil {
		return ed25519.PublicKey(b), nil
	}
	// Finally RawStdEncoding
	if b, err := tryDecode(base64.RawStdEncoding); err == nil {
		return ed25519.PublicKey(b), nil
	}

	return nil, fmt.Errorf("invalid public key encoding")
}

// ResolvePublicKey kiest de sleutel: is envValue (getrimd) niet leeg dan ParsePublicKey(envValue),
// anders ParsePublicKey(builtin). Beide leeg -> fout "geen publieke sleutel ingesteld".
// Een ongeldige envValue is een fout (geen stille terugval op builtin).
func ResolvePublicKey(envValue, builtin string) (ed25519.PublicKey, error) {
	// Trim whitespace from the environment value.
	envTrimmed := strings.TrimSpace(envValue)

	// If the trimmed env value is non‑empty, try to parse it.
	if envTrimmed != "" {
		pub, err := ParsePublicKey(envTrimmed)
		if err != nil {
			return nil, err
		}
		return pub, nil
	}

	// If env value is empty, fall back to the builtin value.
	if builtin != "" {
		return ParsePublicKey(builtin)
	}

	// Both values are empty – no public key available.
	return nil, fmt.Errorf("geen publieke sleutel ingesteld")
}

// Verify controleert key offline. Volgorde: splitKey (niet ok -> malformed); een pub met een
// verkeerde lengte -> malformed; ed25519.Verify over de payload-bytes (onjuist -> invalid_signature,
// zonder de JSON te lezen); ParsePayload (fout -> malformed); now >= ExpiresAt -> expired (met Payload);
// anders valid (met Payload). Nooit een panic, ook niet bij lege of rare invoer.
func Verify(key string, pub ed25519.PublicKey, now time.Time) Result {
	// Check public key length
	if len(pub) != ed25519.PublicKeySize {
		return Result{Status: StatusMalformed}
	}

	// Split key into payload and signature
	payload, sig, ok := splitKey(key)
	if !ok {
		return Result{Status: StatusMalformed}
	}

	// Verify signature
	if !ed25519.Verify(pub, payload, sig) {
		return Result{Status: StatusInvalidSignature}
	}

	// Parse payload JSON
	p, err := ParsePayload(payload)
	if err != nil {
		return Result{Status: StatusMalformed}
	}

	// Check expiration
	if !now.Before(p.ExpiresAt) {
		return Result{Status: StatusExpired, Payload: p}
	}

	return Result{Status: StatusValid, Payload: p}
}
