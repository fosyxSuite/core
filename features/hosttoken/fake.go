package hosttoken

import (
	"context"
	"crypto/sha256"
	"fmt"
	"os"
	"strings"
	"sync"
)

// fakeFingerprint is de vaste SHA-256-vingerafdruk van het nep-certificaat (hoofdletters, dubbele punten).
func fakeFingerprint() string {
	sum := sha256.Sum256([]byte("fosyx-nep-proxmox"))
	parts := make([]string, len(sum))
	for i, b := range sum {
		parts[i] = fmt.Sprintf("%02X", b)
	}
	return strings.Join(parts, ":")
}

func normFP(s string) string {
	return strings.ToUpper(strings.ReplaceAll(strings.TrimSpace(s), ":", ""))
}

// fakeState is de gedeelde staat van de nep-Proxmox (PROXMOX_FAKE=1): blijft bewaard tussen aanroepen.
type fakeState struct {
	mu     sync.Mutex
	users  map[string]bool
	roles  map[string][]string
	acls   map[string]string
	tokens map[string]string
	seq    int
}

func newFakeState() *fakeState {
	return &fakeState{users: map[string]bool{}, roles: map[string][]string{}, acls: map[string]string{}, tokens: map[string]string{}}
}

// fakeClient is een AdminClient zonder netwerk. Gedrag via hostnaam en wachtwoord (zie README).
type fakeClient struct {
	st *fakeState
	sp ClientSpec
}

func hasAny(s string, words ...string) bool {
	s = strings.ToLower(s)
	for _, w := range words {
		if strings.Contains(s, w) {
			return true
		}
	}
	return false
}

func (c *fakeClient) Authenticate(_ context.Context) error {
	if hasAny(c.sp.BaseURL, "onbereikbaar", "unreachable") {
		return ErrHostUnreachable
	}
	if hasAny(c.sp.BaseURL, "selfsigned", "zelfondertekend") && normFP(c.sp.TrustFingerprint) != normFP(fakeFingerprint()) {
		return CertError{Fingerprint: fakeFingerprint()}
	}
	if hasAny(c.sp.AdminPassword, "fout", "wrong", "verkeerd") || hasAny(c.sp.AdminToken, "fout", "wrong", "verkeerd") {
		return ErrAdminLogin
	}
	return nil
}

func (c *fakeClient) EnsureUser(_ context.Context, userID string) error {
	c.st.mu.Lock()
	defer c.st.mu.Unlock()
	c.st.users[userID] = true
	return nil
}

func (c *fakeClient) EnsureRole(_ context.Context, role string, privs []string) error {
	c.st.mu.Lock()
	defer c.st.mu.Unlock()
	c.st.roles[role] = append([]string(nil), privs...)
	return nil
}

func (c *fakeClient) SetACL(_ context.Context, path, role, userID string) error {
	c.st.mu.Lock()
	defer c.st.mu.Unlock()
	c.st.acls[path+"|"+userID] = role
	return nil
}

func (c *fakeClient) TokenExists(_ context.Context, userID, name string) (bool, error) {
	c.st.mu.Lock()
	defer c.st.mu.Unlock()
	_, ok := c.st.tokens[userID+"!"+name]
	return ok, nil
}

func (c *fakeClient) DeleteToken(_ context.Context, userID, name string) error {
	c.st.mu.Lock()
	defer c.st.mu.Unlock()
	delete(c.st.tokens, userID+"!"+name)
	return nil
}

func (c *fakeClient) CreateToken(_ context.Context, userID, name string) (string, error) {
	c.st.mu.Lock()
	defer c.st.mu.Unlock()
	c.st.seq++
	secret := fmt.Sprintf("00000000-0000-4000-8000-%012d", c.st.seq)
	c.st.tokens[userID+"!"+name] = secret
	return secret, nil
}

func (c *fakeClient) VerifyToken(_ context.Context, tokenID, secret string) error {
	c.st.mu.Lock()
	defer c.st.mu.Unlock()
	if c.st.tokens[tokenID] != secret || secret == "" {
		return ErrProxmoxFailed
	}
	return nil
}

// fakeRuntimeFromEnv geeft de nep-runtime als PROXMOX_FAKE=1, anders ok=false.
func fakeRuntimeFromEnv() (Runtime, bool) {
	if os.Getenv("PROXMOX_FAKE") != "1" {
		return Runtime{}, false
	}
	st := newFakeState()
	return Runtime{NewClient: func(s ClientSpec) AdminClient { return &fakeClient{st: st, sp: s} }}, true
}
