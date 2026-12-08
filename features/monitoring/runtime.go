package monitoring

import (
	"context"
	"crypto/rand"
	"errors"

	"fosyx-platform/features/events"
)

// Runtime is wat de acties naast Env nodig hebben; Mount zet hem per verzoek in de context.
// DB is optioneel: zonder DB blijft Databases leeg.
type Runtime struct {
	Source Source
	Prober Prober
	Emit   Emitter
	DB     DBSource
}

type runtimeKey struct{}

// WithRuntime geeft een context met rt (ook voor tests).
func WithRuntime(ctx context.Context, rt Runtime) context.Context {
	return context.WithValue(ctx, runtimeKey{}, rt)
}

// needRuntime haalt de Runtime uit ctx; ontbreekt iets, dan volgt een interne fout (500).
func needRuntime(ctx context.Context) (Runtime, error) {
	rt, ok := ctx.Value(runtimeKey{}).(Runtime)
	if !ok || rt.Source == nil || rt.Prober == nil || rt.Emit == nil {
		return Runtime{}, errors.New("monitoring: runtime ontbreekt")
	}
	return rt, nil
}

// newEventID geeft een nieuw event-id (32 hex-tekens).
func newEventID() (string, error) {
	return events.NewEventID(rand.Reader)
}
