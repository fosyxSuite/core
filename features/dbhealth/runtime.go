package dbhealth

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"time"

	"fosyx-platform/features/dbclusters"
	"fosyx-platform/features/events"
	"fosyx-platform/features/hosts"
	"fosyx-platform/platform"
)

// HostGateway geeft de containers van de Core-host (Proxmox): status, CPU, geheugen en schijf. Fout = Proxmox geen antwoord.
type HostGateway interface {
	Containers(ctx context.Context) ([]hosts.Container, error)
}

// Getter doet een HTTP GET en geeft de body (alleen bij status 200).
type Getter interface {
	Get(ctx context.Context, url string) ([]byte, error)
}

// Emitter publiceert een bericht (CloudEvent-JSON) via de outbox.
type Emitter interface {
	Emit(ctx context.Context, tenant, topic string, payload []byte) error
}

// Runtime is wat de acties en de collector naast Env nodig hebben. MountWith zet hem per verzoek in de context.
// De endpoints gebruiken alleen Clusters; de collector gebruikt alles. Timeout 0 betekent ClusterTimeout.
type Runtime struct {
	Clusters dbclusters.Store
	Hosts    HostGateway
	HTTP     Getter
	Emit     Emitter
	Timeout  time.Duration
}

type runtimeKey struct{}

// WithRuntime geeft een context met rt (ook voor tests).
func WithRuntime(ctx context.Context, rt Runtime) context.Context {
	return context.WithValue(ctx, runtimeKey{}, rt)
}

// needRuntime haalt de Runtime uit ctx; ontbreekt de clusteropslag, dan volgt een interne fout (500).
func needRuntime(ctx context.Context) (Runtime, error) {
	rt, ok := ctx.Value(runtimeKey{}).(Runtime)
	if !ok || rt.Clusters == nil {
		return Runtime{}, errors.New("dbhealth: runtime ontbreekt")
	}
	return rt, nil
}

// timeout geeft de time-out per cluster.
func (rt Runtime) timeout() time.Duration {
	if rt.Timeout > 0 {
		return rt.Timeout
	}
	return ClusterTimeout
}

// ownCluster haalt cluster id op; een cluster van een andere tenant of een onbekend cluster is ErrNotFound.
func ownCluster(ctx context.Context, rt Runtime, who platform.Principal, id int64) (dbclusters.Cluster, error) {
	c, err := rt.Clusters.GetCluster(ctx, id)
	if err != nil {
		if errors.Is(err, dbclusters.ErrNotFound) {
			return dbclusters.Cluster{}, fmt.Errorf("%w: cluster %d", ErrNotFound, id)
		}
		return dbclusters.Cluster{}, err
	}
	if c.TenantID != who.TenantID {
		return dbclusters.Cluster{}, fmt.Errorf("%w: cluster %d", ErrNotFound, id)
	}
	return c, nil
}

// newEventID geeft een nieuw event-id (32 hex-tekens).
func newEventID() (string, error) {
	return events.NewEventID(rand.Reader)
}
