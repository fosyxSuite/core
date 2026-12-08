package platform

import (
	"context"
	"crypto"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"strings"
	"sync"
	"time"
)

// RoleFosyxAdmin is de FosyxID-rol die in Core de rol admin geeft; alle andere rollen worden user.
const RoleFosyxAdmin = "fosyx-admin"

const (
	jwksTTL        = 10 * time.Minute // zo lang blijft de sleutelset in de cache
	jwksMinRefresh = time.Minute      // een onbekende kid laat hoogstens 1x per minuut opnieuw ophalen
)

// ErrFosyxID is de basisfout van elk afgewezen FosyxID-token; de tekst zegt waarom.
var ErrFosyxID = errors.New("fosyxid: token rejected")

// Identity is de gebruiker uit een geldig FosyxID-token. ID en TenantID zijn strings
// (na #3481 is dit één-op-één om te zetten naar Principal).
type Identity struct {
	ID       string `json:"id"`
	Username string `json:"username"`
	Role     string `json:"role"`
	TenantID string `json:"tenant_id"`
}

// FosyxIDConfig is de instelling van de verifier. Issuer is verplicht; Audience is de verwachte aud.
type FosyxIDConfig struct {
	Issuer   string
	Audience string
	Client   *http.Client     // nil = client met 5 s time-out
	Now      func() time.Time // nil = time.Now
}

type jwtHeader struct {
	Alg string `json:"alg"`
	Kid string `json:"kid"`
}

// fosyxClaims zijn de claims die we lezen. Rollen komen uit role, roles of realm_access.roles.
type fosyxClaims struct {
	Iss         string          `json:"iss"`
	Sub         string          `json:"sub"`
	Aud         json.RawMessage `json:"aud"`
	Exp         int64           `json:"exp"`
	Nbf         int64           `json:"nbf"`
	Tenant      string          `json:"tenant"`
	Username    string          `json:"preferred_username"`
	Role        string          `json:"role"`
	Roles       []string        `json:"roles"`
	RealmAccess struct {
		Roles []string `json:"roles"`
	} `json:"realm_access"`
}

// FosyxIDVerifier controleert FosyxID-tokens (RS256) tegen de JWKS van de issuer.
type FosyxIDVerifier struct {
	cfg       FosyxIDConfig
	mu        sync.Mutex
	keys      map[string]*rsa.PublicKey
	fetchedAt time.Time // tijdstip van de laatste (poging tot) ophalen
}

// NewFosyxIDVerifier vult de standaardwaarden in (Client, Now).
func NewFosyxIDVerifier(cfg FosyxIDConfig) *FosyxIDVerifier {
	if cfg.Client == nil {
		cfg.Client = &http.Client{Timeout: 5 * time.Second}
	}
	if cfg.Now == nil {
		cfg.Now = time.Now
	}
	return &FosyxIDVerifier{cfg: cfg}
}

// VerifyRS256 controleert een RSASSA-PKCS1-v1_5 SHA-256 handtekening.
func VerifyRS256(pub *rsa.PublicKey, signingInput, sig []byte) bool {
	if pub == nil {
		return false
	}
	sum := sha256.Sum256(signingInput)
	return rsa.VerifyPKCS1v15(pub, crypto.SHA256, sum[:], sig) == nil
}

// MapRole: bevat roles "fosyx-admin" dan "admin", anders altijd "user".
func MapRole(roles []string) string {
	for _, r := range roles {
		if r == RoleFosyxAdmin {
			return "admin"
		}
	}
	return "user"
}

// ShouldRefresh: moet de sleutelset opnieuw worden opgehaald voor een onbekende kid?
// Nooit opgehaald (haveKeys=false) -> altijd; anders alleen als de vorige poging minstens jwksMinRefresh geleden is.
func ShouldRefresh(last, now time.Time, haveKeys bool) bool {
	if !haveKeys {
		return true
	}
	return now.Sub(last) >= jwksMinRefresh
}

// AudienceList geeft de aud-claim als lijst: aud mag een string of een lijst strings zijn; leeg/ongeldig geeft nil.
func AudienceList(raw json.RawMessage) []string {
	var one string
	if json.Unmarshal(raw, &one) == nil && one != "" {
		return []string{one}
	}
	var many []string
	if json.Unmarshal(raw, &many) == nil {
		return many
	}
	return nil
}

// ParseJWT splitst token in drie delen (anders fout) en decodeert header en claims (base64url zonder padding, JSON).
// Geeft ook signingInput (= "<deel1>.<deel2>" als bytes) en de gedecodeerde handtekening. Elke fout wikkelt ErrFosyxID
// met een korte reden ("malformed token", "bad header", "bad claims", "bad signature encoding").
func ParseJWT(token string) (jwtHeader, fosyxClaims, []byte, []byte, error) {
	var h jwtHeader
	var c fosyxClaims
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return h, c, nil, nil, fmt.Errorf("%w: malformed token", ErrFosyxID)
	}
	hb, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return h, c, nil, nil, fmt.Errorf("%w: bad header", ErrFosyxID)
	}
	if err := json.Unmarshal(hb, &h); err != nil {
		return jwtHeader{}, c, nil, nil, fmt.Errorf("%w: bad header", ErrFosyxID)
	}
	cb, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return jwtHeader{}, c, nil, nil, fmt.Errorf("%w: bad claims", ErrFosyxID)
	}
	if err := json.Unmarshal(cb, &c); err != nil {
		return jwtHeader{}, fosyxClaims{}, nil, nil, fmt.Errorf("%w: bad claims", ErrFosyxID)
	}
	sig, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil {
		return jwtHeader{}, fosyxClaims{}, nil, nil, fmt.Errorf("%w: bad signature encoding", ErrFosyxID)
	}
	return h, c, []byte(parts[0] + "." + parts[1]), sig, nil
}

// CheckClaims controleert met errors die ErrFosyxID wikkelen: iss moet gelijk zijn aan issuer; aud (AudienceList) moet
// audience bevatten; exp moet gezet zijn en > now.Unix() ("token expired"); nbf (als gezet) <= now.Unix(); sub niet leeg.
func CheckClaims(c fosyxClaims, issuer, audience string, now time.Time) error {
	if c.Iss != issuer {
		return fmt.Errorf("%w: wrong issuer", ErrFosyxID)
	}
	found := false
	for _, a := range AudienceList(c.Aud) {
		if a == audience {
			found = true
			break
		}
	}
	if !found {
		return fmt.Errorf("%w: wrong audience", ErrFosyxID)
	}
	if c.Exp == 0 {
		return fmt.Errorf("%w: missing exp", ErrFosyxID)
	}
	if c.Exp <= now.Unix() {
		return fmt.Errorf("%w: token expired", ErrFosyxID)
	}
	if c.Nbf != 0 && c.Nbf > now.Unix() {
		return fmt.Errorf("%w: token not yet valid", ErrFosyxID)
	}
	if c.Sub == "" {
		return fmt.Errorf("%w: missing sub", ErrFosyxID)
	}
	return nil
}

// IdentityFromClaims maakt de Identity: ID = sub; Username = preferred_username, anders sub; TenantID = tenant
// (leeg -> fout die ErrFosyxID wikkelt, "missing tenant"); Role = MapRole over role, roles en realm_access.roles samen.
func IdentityFromClaims(c fosyxClaims) (Identity, error) {
	if c.Tenant == "" {
		return Identity{}, fmt.Errorf("%w: missing tenant", ErrFosyxID)
	}
	username := c.Username
	if username == "" {
		username = c.Sub
	}
	var all []string
	if c.Role != "" {
		all = append(all, c.Role)
	}
	all = append(all, c.Roles...)
	all = append(all, c.RealmAccess.Roles...)
	return Identity{
		ID:       c.Sub,
		Username: username,
		Role:     MapRole(all),
		TenantID: c.Tenant,
	}, nil
}

// ParseJWKS leest een JWKS-document ({"keys":[{kty,kid,n,e,...}]}) en geeft kid -> RSA-sleutel.
// Alleen kty "RSA" met niet-lege kid, n en e (base64url, big-endian) telt; andere sleutels worden overgeslagen.
// Ongeldige JSON geeft een fout.
func ParseJWKS(raw []byte) (map[string]*rsa.PublicKey, error) {
	var doc struct {
		Keys []struct {
			Kty string `json:"kty"`
			Kid string `json:"kid"`
			N   string `json:"n"`
			E   string `json:"e"`
		} `json:"keys"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		return nil, err
	}
	out := make(map[string]*rsa.PublicKey)
	for _, k := range doc.Keys {
		if k.Kty != "RSA" || k.Kid == "" || k.N == "" || k.E == "" {
			continue
		}
		nb, err := base64.RawURLEncoding.DecodeString(strings.TrimRight(k.N, "="))
		if err != nil || len(nb) == 0 {
			continue
		}
		eb, err := base64.RawURLEncoding.DecodeString(strings.TrimRight(k.E, "="))
		if err != nil || len(eb) == 0 {
			continue
		}
		e := new(big.Int).SetBytes(eb)
		if !e.IsInt64() || e.Int64() <= 0 || e.Int64() > 1<<31-1 {
			continue
		}
		out[k.Kid] = &rsa.PublicKey{N: new(big.Int).SetBytes(nb), E: int(e.Int64())}
	}
	return out, nil
}

// fetchKeys doet OIDC-discovery (GET <issuer zonder slot-/>/.well-known/openid-configuration, veld jwks_uri), haalt
// daarna de JWKS op met v.cfg.Client (alleen status 200, body max 1 MiB) en geeft ParseJWKS ervan.
func (v *FosyxIDVerifier) fetchKeys(ctx context.Context) (map[string]*rsa.PublicKey, error) {
	get := func(url string) ([]byte, error) {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
		if err != nil {
			return nil, err
		}
		resp, err := v.cfg.Client.Do(req)
		if err != nil {
			return nil, err
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			return nil, fmt.Errorf("fosyxid: GET %s: status %d", url, resp.StatusCode)
		}
		return io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	}
	base := strings.TrimSuffix(v.cfg.Issuer, "/")
	raw, err := get(base + "/.well-known/openid-configuration")
	if err != nil {
		return nil, err
	}
	var disc struct {
		JWKSURI string `json:"jwks_uri"`
	}
	if err := json.Unmarshal(raw, &disc); err != nil {
		return nil, fmt.Errorf("fosyxid: discovery: %w", err)
	}
	if disc.JWKSURI == "" {
		return nil, errors.New("fosyxid: discovery: missing jwks_uri")
	}
	jwks, err := get(disc.JWKSURI)
	if err != nil {
		return nil, err
	}
	return ParseJWKS(jwks)
}

// keyFor geeft de sleutel voor kid, onder v.mu. Cache leeg of ouder dan jwksTTL: ophalen via fetchKeys. Kid onbekend:
// alleen opnieuw ophalen als ShouldRefresh(v.fetchedAt, nu, true). Zet v.fetchedAt = nu bij elke poging (ook een mislukte).
// Mislukt ophalen: bestaande cache blijft bewaard. Kid nog onbekend -> fout die ErrFosyxID wikkelt ("unknown kid").
func (v *FosyxIDVerifier) keyFor(ctx context.Context, kid string) (*rsa.PublicKey, error) {
	v.mu.Lock()
	defer v.mu.Unlock()
	now := v.cfg.Now()
	fetched := false
	refresh := func() {
		keys, err := v.fetchKeys(ctx)
		v.fetchedAt = now
		fetched = true
		if err == nil && keys != nil {
			v.keys = keys
		}
	}
	if len(v.keys) == 0 || now.Sub(v.fetchedAt) >= jwksTTL {
		refresh()
	}
	if k, ok := v.keys[kid]; ok && k != nil {
		return k, nil
	}
	if !fetched && ShouldRefresh(v.fetchedAt, now, true) {
		refresh()
		if k, ok := v.keys[kid]; ok && k != nil {
			return k, nil
		}
	}
	return nil, fmt.Errorf("%w: unknown kid", ErrFosyxID)
}

// Verify controleert een token volledig: ParseJWT; alg moet "RS256" zijn en kid niet leeg; keyFor; VerifyRS256
// (anders "bad signature"); CheckClaims met v.cfg.Issuer, Audience en Now(); IdentityFromClaims.
// Elke fout wikkelt ErrFosyxID.
func (v *FosyxIDVerifier) Verify(ctx context.Context, token string) (Identity, error) {
	h, c, signingInput, sig, err := ParseJWT(token)
	if err != nil {
		return Identity{}, err
	}
	if h.Alg != "RS256" {
		return Identity{}, fmt.Errorf("%w: unsupported alg", ErrFosyxID)
	}
	if h.Kid == "" {
		return Identity{}, fmt.Errorf("%w: missing kid", ErrFosyxID)
	}
	key, err := v.keyFor(ctx, h.Kid)
	if err != nil {
		if !errors.Is(err, ErrFosyxID) {
			err = fmt.Errorf("%w: %v", ErrFosyxID, err)
		}
		return Identity{}, err
	}
	if !VerifyRS256(key, signingInput, sig) {
		return Identity{}, fmt.Errorf("%w: bad signature", ErrFosyxID)
	}
	if err := CheckClaims(c, v.cfg.Issuer, v.cfg.Audience, v.cfg.Now()); err != nil {
		if !errors.Is(err, ErrFosyxID) {
			err = fmt.Errorf("%w: %v", ErrFosyxID, err)
		}
		return Identity{}, err
	}
	id, err := IdentityFromClaims(c)
	if err != nil {
		if !errors.Is(err, ErrFosyxID) {
			err = fmt.Errorf("%w: %v", ErrFosyxID, err)
		}
		return Identity{}, err
	}
	return id, nil
}
