package auth

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"time"

	"fosyx-platform/platform"
)

// SessionIndexKey is de KV-sleutel van de lijst met sessies van één gebruiker.
func SessionIndexKey(tenantID, userID int64) string {
	return fmt.Sprintf("%d:usersessions:%d", tenantID, userID)
}

// TenantIndexKey is de KV-sleutel van de lijst met sessies van één tenant.
func TenantIndexKey(tenantID int64) string {
	return fmt.Sprintf("%d:tenantsessions", tenantID)
}

// sessionHash is de SHA-256 (hex) van een token; zo staat er nooit een bruikbaar token in de index.
func sessionHash(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

// TrackSession zet sessionHash(token) achteraan de lijst SessionIndexKey(p.TenantID, p.ID) (kv.RPush) en zet daarna
// de vervaltijd van die lijst op ttl (kv.Expire). Is p.TenantID niet 0, dan komt dezelfde hash ook in de lijst
// TenantIndexKey(p.TenantID), met dezelfde vervaltijd (zo kan een hele tenant ingetrokken worden). Fouten geef je terug.
func TrackSession(ctx context.Context, kv platform.KeyValueStore, p platform.Principal, token string, ttl time.Duration) error {
	hash := sessionHash(token)
	keys := []string{SessionIndexKey(p.TenantID, p.ID)}
	if p.TenantID != 0 {
		keys = append(keys, TenantIndexKey(p.TenantID))
	}
	for _, key := range keys {
		if _, err := kv.RPush(ctx, key, hash); err != nil {
			return err
		}
		if _, err := kv.Expire(ctx, key, ttl); err != nil {
			return err
		}
	}
	return nil
}

// deleteIndexed verwijdert alle sessies uit de lijst met sleutel indexKey en daarna de lijst zelf.
func deleteIndexed(ctx context.Context, kv platform.KeyValueStore, indexKey string) error {
	hashes, err := kv.LRange(ctx, indexKey, 0, -1)
	if err != nil {
		return err
	}
	for _, h := range hashes {
		if _, err := kv.Delete(ctx, "session:"+h); err != nil {
			return err
		}
	}
	_, err = kv.Delete(ctx, indexKey)
	return err
}

// RevokeUserSessions trekt alle sessies van de gebruiker in (sleutelvorm "session:"+hash, zoals platform.sessionKey).
// Een lege of ontbrekende index is geen fout. kv == nil -> nil.
func RevokeUserSessions(ctx context.Context, kv platform.KeyValueStore, tenantID, userID int64) error {
	if kv == nil {
		return nil
	}
	return deleteIndexed(ctx, kv, SessionIndexKey(tenantID, userID))
}

// RevokeTenantSessions trekt alle sessies in die via TrackSession in de index van de tenant staan. Sessies van vóór
// deze index staan er niet in en lopen af op hun TTL. Lege index is geen fout. kv == nil -> nil.
func RevokeTenantSessions(ctx context.Context, kv platform.KeyValueStore, tenantID int64) error {
	if kv == nil {
		return nil
	}
	return deleteIndexed(ctx, kv, TenantIndexKey(tenantID))
}
