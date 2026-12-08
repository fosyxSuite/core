package edition

import (
	"crypto/ed25519"
	"sort"
	"time"

	"fosyx-platform/features/license"
)

// InvalidKeyError is ErrInvalidKey met de reden erbij. De tekst bevat bewust NIET de spec-tekst "invalid key",
// anders vervangt de gegenereerde writeErr hem door die korte tekst en verdwijnt de reden.
type InvalidKeyError struct{ Reason string }

func (e InvalidKeyError) Error() string { return "license key rejected: " + e.Reason }

func (e InvalidKeyError) Is(target error) bool { return target == ErrInvalidKey }

// EvaluateKey controleert key offline met license.Verify(key, pub, now). Status valid: return result.Payload, nil.
// Anders return license.Payload{}, InvalidKeyError{Reason: string(result.Status)} (dus "expired", "invalid_signature"
// of "malformed"). Een lege key of lege pub geeft dezelfde fout met reden "malformed". Alleen deze functie raakt
// het license-resultaat; geen tijd of opslag.
func EvaluateKey(key string, pub ed25519.PublicKey, now time.Time) (license.Payload, error) {
	if key == "" || len(pub) == 0 {
		return license.Payload{}, InvalidKeyError{Reason: "malformed"}
	}
	result := license.Verify(key, pub, now)
	if result.Status == license.StatusValid {
		return result.Payload, nil
	}
	return license.Payload{}, InvalidKeyError{Reason: string(result.Status)}
}

// ToEditionView zet st om naar de API-uitvoer. st.Payload nil: EditionView{Edition: "CE"} (ClusterMode false,
// rest leeg). Anders Edition "EE", Customer, MaxNodes, ClusterMode = st.ClusterMode en ExpiresAt = pointer naar een
// kopie van Payload.ExpiresAt.
func ToEditionView(st State) EditionView {
	if st.Payload == nil {
		return EditionView{Edition: EditionCE}
	}
	exp := st.Payload.ExpiresAt
	return EditionView{
		Edition:     EditionEE,
		Customer:    st.Payload.Customer,
		MaxNodes:    st.Payload.MaxNodes,
		ClusterMode: st.ClusterMode,
		ExpiresAt:   &exp,
	}
}

// AdmitNode bepaalt of nodeID aan het cluster mag meedoen. active zijn de nu actieve node-id's. True als nodeID
// al in active staat (hij is al lid) of als len(active) < maxNodes. maxNodes < 1 geeft altijd false.
func AdmitNode(active []string, nodeID string, maxNodes int) bool {
	if maxNodes < 1 {
		return false
	}
	for _, id := range active {
		if id == nodeID {
			return true
		}
	}
	return len(active) < maxNodes
}

// ActiveNodeIDs geeft de id's uit lastSeen waarvan now.Sub(lastSeen[id]) < ttl, oplopend gesorteerd, altijd
// niet-nil (lege lijst bij niets). Een lastSeen in de toekomst telt als actief.
func ActiveNodeIDs(lastSeen map[string]time.Time, now time.Time, ttl time.Duration) []string {
	ids := []string{}
	for id, t := range lastSeen {
		if now.Sub(t) < ttl {
			ids = append(ids, id)
		}
	}
	sort.Strings(ids)
	return ids
}
