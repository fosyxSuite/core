package platform

import (
	"context"
	"errors"
	"time"
)

// Fouten van een KeyValueStore.
var (
	// ErrKeyNotFound: de sleutel bestaat niet (of is verlopen), of de lijst is leeg bij LPop/RPop.
	ErrKeyNotFound = errors.New("key not found")
	// ErrNotInteger: Incr op een waarde die geen geheel getal is.
	ErrNotInteger = errors.New("value is not an integer")
	// ErrWrongType: een tekstoperatie op een lijst of andersom.
	ErrWrongType = errors.New("wrong type for key")
)

// KeyValueStore is de opslag-interface boven Redis. Er zijn twee implementaties:
// RedisKV (productie) en MemoryKV (unit-tests). Gedrag volgt Redis:
//   - Set zonder ttl (ttl <= 0) wist een bestaande vervaltijd.
//   - Expire met ttl <= 0 verwijdert de sleutel direct.
//   - Lijsten: LPush/RPush maken de lijst aan; een lege lijst bestaat niet meer.
//   - LRange gebruikt Redis-indexen (negatief telt vanaf het einde, stop is inclusief).
//
// Elk record dat een feature opslaat bevat een tenant_id; gebruik de sleutelvorm
// "<tenant_id>:<soort>:<id>" zodat tenants gescheiden blijven.
type KeyValueStore interface {
	// Get geeft de tekstwaarde of ErrKeyNotFound.
	Get(ctx context.Context, key string) (string, error)
	// Set bewaart value; ttl <= 0 betekent geen vervaltijd.
	Set(ctx context.Context, key, value string, ttl time.Duration) error
	// Delete verwijdert sleutels en geeft het aantal werkelijk verwijderde terug.
	Delete(ctx context.Context, keys ...string) (int, error)
	// Incr verhoogt een geheel getal met 1 (ontbrekend = 0) en geeft de nieuwe waarde.
	Incr(ctx context.Context, key string) (int64, error)
	// Expire zet de vervaltijd; false als de sleutel niet bestaat.
	Expire(ctx context.Context, key string, ttl time.Duration) (bool, error)
	// LPush/RPush voegen waarden voor/achter in de lijst toe en geven de nieuwe lengte.
	LPush(ctx context.Context, key string, values ...string) (int64, error)
	RPush(ctx context.Context, key string, values ...string) (int64, error)
	// LPop/RPop halen een element weg; ErrKeyNotFound als de lijst leeg is.
	LPop(ctx context.Context, key string) (string, error)
	RPop(ctx context.Context, key string) (string, error)
	// LRange geeft elementen start..stop (inclusief); lege slice als er niets is.
	LRange(ctx context.Context, key string, start, stop int) ([]string, error)
	// LLen geeft de lijstlengte (0 als de sleutel ontbreekt).
	LLen(ctx context.Context, key string) (int64, error)
	// Ping controleert de verbinding.
	Ping(ctx context.Context) error
	// Close sluit de verbinding.
	Close() error
}

// normalizeRange zet Redis-indexen (start, stop inclusief, negatief vanaf het einde) om naar
// een halfopen bereik [from, to) voor een lijst van lengte n. ok=false als het bereik leeg is.
// Voorbeelden n=5: (0,-1)→(0,5,true); (1,2)→(1,3,true); (-2,-1)→(3,5,true); (3,100)→(3,5,true);
// (-100,1)→(0,2,true); (3,1)→ok=false; (5,6)→ok=false; n=0→ok=false.
func normalizeRange(start, stop, n int) (from, to int, ok bool) {
	if n <= 0 {
		return 0, 0, false
	}
	// Convert negative indices
	if start < 0 {
		start = n + start
	}
	if stop < 0 {
		stop = n + stop
	}
	// Clamp to bounds
	if start < 0 {
		start = 0
	}
	if stop >= n {
		stop = n - 1
	}
	// If after conversion indices are out of bounds or reversed, empty
	if start > stop || start >= n || stop < 0 {
		return 0, 0, false
	}
	from = start
	to = stop + 1 // inclusive stop to half-open
	return from, to, true
}
