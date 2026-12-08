package sqlconsole

import (
	"context"
	"errors"
	"log"
	"time"

	"fosyx-platform/features/audit"
	"fosyx-platform/features/dbclusters"
	"fosyx-platform/platform"
)

// ClusterSource is wat de console van dbclusters nodig heeft (dbclusters.Store voldoet hieraan).
type ClusterSource interface {
	GetCluster(ctx context.Context, id int64) (dbclusters.Cluster, error)
	ListNodesByCluster(ctx context.Context, clusterID int64) ([]dbclusters.Node, error)
}

// Runtime is wat de acties naast Env nodig hebben. MountWith zet hem per verzoek in de context.
type Runtime struct {
	Clusters   ClusterSource
	OpenSecret func(token string) (string, error) // ontsleutelt password_cipher
	Connector  Opener
	Sessions   *Registry
	Audit      func(ctx context.Context, who platform.Principal, in audit.AuditEventInput) error
	NewID      func() string
	Idle       time.Duration
}

type runtimeKey struct{}

// WithRuntime geeft een context met rt (ook voor tests).
func WithRuntime(ctx context.Context, rt Runtime) context.Context {
	return context.WithValue(ctx, runtimeKey{}, rt)
}

// needRuntime haalt de Runtime uit ctx; ontbreekt er iets, dan volgt een interne fout (500).
func needRuntime(ctx context.Context) (Runtime, error) {
	rt, ok := ctx.Value(runtimeKey{}).(Runtime)
	if !ok || rt.Clusters == nil || rt.OpenSecret == nil || rt.Connector == nil || rt.Sessions == nil || rt.NewID == nil {
		return Runtime{}, errors.New("sqlconsole: runtime ontbreekt")
	}
	return rt, nil
}

// asNotFound zet een "niet gevonden"-fout van een andere feature om in ErrNotFound.
func asNotFound(err error) error {
	var nf interface{ IsNotFound() bool }
	if errors.As(err, &nf) && nf.IsNotFound() {
		return ErrNotFound
	}
	return err
}

// writeAudit legt een auditregel vast; mislukt dat, dan volgt alleen een logregel (zonder SQL of geheimen).
func writeAudit(ctx context.Context, rt Runtime, who platform.Principal, in audit.AuditEventInput) {
	if rt.Audit == nil {
		return
	}
	if err := rt.Audit(ctx, who, in); err != nil {
		log.Printf("waarschuwing: audit van %s mislukt: %v", in.Action, err)
	}
}
