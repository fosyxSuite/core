package dbclusters

import (
	"strconv"
	"strings"
	"time"
)

// transitions: toegestane statusovergangen (van -> naar).
var transitions = map[string][]string{
	StatusProvisioning: {StatusRunning, StatusFailed, StatusDeleting},
	StatusRunning:      {StatusDegraded, StatusStopped, StatusFailed, StatusDeleting},
	StatusDegraded:     {StatusRunning, StatusStopped, StatusFailed, StatusDeleting},
	StatusStopped:      {StatusRunning, StatusDegraded, StatusFailed, StatusDeleting},
	StatusFailed:       {StatusProvisioning, StatusDeleting},
	StatusDeleting:     {StatusFailed},
}

// CanTransition zegt of van -> naar is toegestaan (zelfde status of onbekende status: nee).
func CanTransition(from, to string) bool {
	for _, t := range transitions[from] {
		if t == to {
			return true
		}
	}
	return false
}

// CheckTransition geeft nil of ErrInvalidTransition.
func CheckTransition(from, to string) error {
	if CanTransition(from, to) {
		return nil
	}
	return ErrInvalidTransition
}

// NameKey is de vergelijkingssleutel van een naam (kleine letters); dit is ook de waarde van Cluster.NameLower.
func NameKey(name string) string { return strings.ToLower(name) }

// ClampLimit: <= 0 geeft DefaultLimit, boven MaxLimit geeft MaxLimit, anders n.
func ClampLimit(n int) int {
	if n <= 0 {
		return DefaultLimit
	}
	if n > MaxLimit {
		return MaxLimit
	}
	return n
}

// ToNodeViews zet nodes om naar NodeView, volgorde behouden; het resultaat is nooit nil.
func ToNodeViews(nodes []Node) []NodeView {
	out := make([]NodeView, 0, len(nodes))
	for _, n := range nodes {
		out = append(out, NodeView{ID: n.ID, Seq: n.Seq, ProxmoxNode: n.ProxmoxNode, ContainerID: n.ContainerID,
			IP: n.IP, VCPU: n.VCPU, MemoryMB: n.MemoryMB, DiskGB: n.DiskGB, Status: n.Status})
	}
	return out
}

// ValidateName: 1 tot 63 tekens, alleen ASCII-letters, cijfers en koppeltekens, niet beginnend of eindigend op '-'.
// Geldig: nil. Ongeldig (ook leeg of met spatie, punt, underscore of niet-ASCII): ErrInvalidClusterName.
func ValidateName(name string) error {
	if len(name) < 1 || len(name) > 63 {
		return ErrInvalidClusterName
	}
	if name[0] == '-' || name[len(name)-1] == '-' {
		return ErrInvalidClusterName
	}
	for i := 0; i < len(name); i++ {
		c := name[i]
		switch {
		case c >= 'a' && c <= 'z', c >= 'A' && c <= 'Z', c >= '0' && c <= '9', c == '-':
		default:
			return ErrInvalidClusterName
		}
	}
	return nil
}

// NameTaken zegt of name (hoofdletterongevoelig, via NameKey) al voorkomt als Cluster.NameLower in existing.
func NameTaken(existing []Cluster, name string) bool {
	key := NameKey(name)
	for _, c := range existing {
		if c.NameLower == key {
			return true
		}
	}
	return false
}

// ToClusterView zet een Cluster om naar ClusterView: Owner = OwnerToken, User = DBUser, Database = Database,
// CreatedAt = c.CreatedAt.UTC() als RFC3339. Nooit PasswordCipher of enig wachtwoord.
func ToClusterView(c Cluster) ClusterView {
	return ClusterView{
		ID:                c.ID,
		Name:              c.Name,
		Version:           c.Version,
		NodeCount:         c.NodeCount,
		ReplicationFactor: c.ReplicationFactor,
		Status:            c.Status,
		Owner:             c.OwnerToken,
		Database:          c.Database,
		User:              c.DBUser,
		CreatedAt:         c.CreatedAt.UTC().Format(time.RFC3339),
	}
}

// PageOf maakt een pagina uit list (staat op ID oplopend). Sla alle clusters met ID <= after over (after 0 = vanaf het begin),
// neem er hoogstens limit (limit < 0 telt als 0) als ClusterView (via ToClusterView). Next = het ID van het laatste item
// als tekst (strconv.FormatInt) wanneer er daarna nog minstens één cluster volgt, anders "". Items is nooit nil.
func PageOf(list []Cluster, after int64, limit int) ClusterPage {
	if limit < 0 {
		limit = 0
	}
	items := make([]ClusterView, 0)
	more := false
	for _, c := range list {
		if c.ID <= after {
			continue
		}
		if len(items) == limit {
			more = true
			break
		}
		items = append(items, ToClusterView(c))
	}
	next := ""
	if more && len(items) > 0 {
		next = strconv.FormatInt(items[len(items)-1].ID, 10)
	}
	return ClusterPage{Items: items, Next: next}
}
