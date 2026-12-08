package auth

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"fosyx-platform/platform"
)

// ValidateKeyName controleert de naam van een sleutel (na TrimSpace): leeg -> "is required"; langer dan
// MaxKeyNameLength tekens (runes tellen, niet bytes) -> "must be at most 64 characters". Geldig -> "".
func ValidateKeyName(name string) string {
	name = strings.TrimSpace(name)
	if name == "" {
		return "is required"
	}
	if utf8.RuneCountInString(name) > MaxKeyNameLength {
		return "must be at most 64 characters"
	}
	return ""
}

// NewAPIKey maakt uit random bytes (de aanroeper levert die) het geheim APIKeyPrefix + hex(random) en de prefix
// die in lijsten getoond wordt: de eerste 12 tekens van het geheim. Deterministisch: dezelfde bytes geven hetzelfde.
func NewAPIKey(random []byte) (secret, prefix string) {
	secret = APIKeyPrefix + hex.EncodeToString(random)
	if len(secret) > 12 {
		prefix = secret[:12]
	} else {
		prefix = secret
	}
	return secret, prefix
}

// HashAPIKey geeft de SHA-256 van het geheim als 64 tekens kleine hex (zo staat een sleutel opgeslagen).
func HashAPIKey(secret string) string {
	sum := sha256.Sum256([]byte(secret))
	return hex.EncodeToString(sum[:])
}

// ToKeyView zet een ApiKey om naar ApiKeyView; Status is "revoked" als Revoked, anders "active". Geen hash.
func ToKeyView(k ApiKey) ApiKeyView {
	status := "active"
	if k.Revoked {
		status = "revoked"
	}
	return ApiKeyView{
		ID:        k.ID,
		UserID:    k.UserID,
		Name:      k.Name,
		Prefix:    k.Prefix,
		Revoked:   k.Revoked,
		Status:    status,
		CreatedAt: k.CreatedAt,
	}
}

// FilterUsersByQuery houdt de gebruikers over waarvan Username of Email de tekst q bevat (deelstring,
// hoofdletterongevoelig, q eerst getrimd). Lege q geeft alle gebruikers. Volgorde blijft; geeft altijd een
// niet-nil slice; wijzigt de invoer niet.
func FilterUsersByQuery(users []User, q string) []User {
	out := []User{}
	q = strings.ToLower(strings.TrimSpace(q))
	for _, u := range users {
		if q == "" ||
			strings.Contains(strings.ToLower(u.Username), q) ||
			strings.Contains(strings.ToLower(u.Email), q) {
			out = append(out, u)
		}
	}
	return out
}

// ResolveAPIKey zoekt de sleutel op HashAPIKey(secret) (store.GetApiKeyByHash) en geeft de Principal van de eigenaar
// {ID, Username, Role, TenantID} (store.GetUser(key.UserID)). ErrInvalidCredentials als: het geheim niet met
// APIKeyPrefix begint, de sleutel onbekend of Revoked is, de eigenaar niet meer bestaat of Blocked is. Andere
// opslagfouten (niet ErrNotFound) worden teruggegeven.
func ResolveAPIKey(ctx context.Context, store Store, secret string) (platform.Principal, error) {
	if !strings.HasPrefix(secret, APIKeyPrefix) {
		return platform.Principal{}, ErrInvalidCredentials
	}
	key, err := store.GetApiKeyByHash(ctx, HashAPIKey(secret))
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return platform.Principal{}, ErrInvalidCredentials
		}
		return platform.Principal{}, err
	}
	if key.Revoked {
		return platform.Principal{}, ErrInvalidCredentials
	}
	owner, err := store.GetUser(ctx, key.UserID)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return platform.Principal{}, ErrInvalidCredentials
		}
		return platform.Principal{}, err
	}
	if owner.Blocked {
		return platform.Principal{}, ErrInvalidCredentials
	}
	return platform.Principal{
		ID:       owner.ID,
		Username: owner.Username,
		Role:     owner.Role,
		TenantID: owner.TenantID,
	}, nil
}

// APIKeyLayer is middleware vóór de routes. Heeft het verzoek Authorization "Bearer fxk_..." : p, err =
// ResolveAPIKey; bij een fout 401 via platform.WriteLocalizedError(w, r, http.StatusUnauthorized,
// platform.CodeUnauthorized, nil) en next NIET aanroepen. Anders token = "key-" + HashAPIKey(secret); bewaar
// platform.SaveSession(ctx, deps.KV, token, p, time.Minute) (deps.KV nil -> 401), zet de header op
// "Bearer "+token en roep next aan. Andere Authorization-waarden en verzoeken zonder header gaan ongewijzigd door.
// De sleutel wordt dus bij elk verzoek opnieuw gecontroleerd; het geheim komt nooit in de KV.
func APIKeyLayer(store Store, deps platform.Deps) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			unauthorized := func() {
				platform.WriteLocalizedError(w, r, http.StatusUnauthorized, platform.CodeUnauthorized, nil)
			}
			secret := platform.BearerToken(r.Header.Get("Authorization"))
			if !strings.HasPrefix(secret, APIKeyPrefix) {
				next.ServeHTTP(w, r)
				return
			}
			ctx := r.Context()
			p, err := ResolveAPIKey(ctx, store, secret)
			if err != nil {
				unauthorized()
				return
			}
			if deps.KV == nil {
				unauthorized()
				return
			}
			token := "key-" + HashAPIKey(secret)
			if err := platform.SaveSession(ctx, deps.KV, token, p, time.Minute); err != nil {
				unauthorized()
				return
			}
			r.Header.Set("Authorization", "Bearer "+token)
			next.ServeHTTP(w, r)
		})
	}
}
