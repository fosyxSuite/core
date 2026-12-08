package hosts

import (
	"context"
	"crypto/rand"
	"errors"
)

// Runtime is wat de acties naast Env nodig hebben: de Proxmox-adapter en de AES-sleutel.
// InUse (optioneel) geeft de namen van de applicaties (modules, databaseclusternodes) die op host hostID draaien of staan;
// DeleteHost weigert zolang er applicaties zijn. Mount zet de Runtime per verzoek in de context.
type Runtime struct {
	Adapter Adapter
	Key     []byte
	InUse   func(ctx context.Context, hostID int64) ([]string, error)
}

type runtimeKey struct{}

// WithRuntime geeft een context met rt (ook voor tests).
func WithRuntime(ctx context.Context, rt Runtime) context.Context {
	return context.WithValue(ctx, runtimeKey{}, rt)
}

// needRuntime haalt de Runtime uit ctx; zonder runtime of adapter volgt een interne fout (500).
func needRuntime(ctx context.Context) (Runtime, error) {
	rt, ok := ctx.Value(runtimeKey{}).(Runtime)
	if !ok || rt.Adapter == nil {
		return Runtime{}, errors.New("hosts: runtime ontbreekt")
	}
	return rt, nil
}

// connFor ontsleutelt het token van h en neemt de node van h over. Zonder sleutel: ErrNoKey. Een onleesbaar token geeft een fout zonder inhoud.
// Het opgeslagen adres wordt bij gebruik genormaliseerd (NormalizeAddress, idempotent): een expliciete poort (ook 443)
// blijft, een adres zonder poort wordt :8006 (zie LegacyFallback voor oude rijen).
func connFor(rt Runtime, h Host) (Conn, error) {
	if len(rt.Key) == 0 {
		return Conn{}, ErrNoKey
	}
	secret, err := DecryptSecret(rt.Key, h.TokenSecretEnc)
	if err != nil {
		return Conn{}, errors.New("hosts: token kan niet worden ontsleuteld")
	}
	// Herstel: een opgeslagen zelfondertekend certificaat blijft bij latere verbindingen geaccepteerd.
	return Conn{Address: NormalizeAddress(h.Address), TokenID: h.TokenID, TokenSecret: secret, Node: h.Node, SkipTLSVerify: h.SelfSigned}, nil
}

// ConnFor is connFor voor andere features (bv. installs): de verbindingsgegevens met het ontsleutelde token van h.
// Alleen rt.Key wordt gebruikt; rt.Adapter mag nil zijn.
func ConnFor(rt Runtime, h Host) (Conn, error) { return connFor(rt, h) }

// AuthHeader is de waarde van de Authorization-header voor de Proxmox API ("PVEAPIToken=<id>=<geheim>").
func AuthHeader(c Conn) string { return authHeader(c) }

// NewNonce geeft 12 willekeurige bytes voor AES-GCM.
func NewNonce() ([]byte, error) {
	n := make([]byte, 12)
	if _, err := rand.Read(n); err != nil {
		return nil, err
	}
	return n, nil
}
