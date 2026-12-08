// Code gegenereerd door DevTeam2 uit spec.yaml. NIET MET DE HAND WIJZIGEN: pas de spec aan.

package dbclusters

import (
	"time"

	"fosyx-platform/platform"
)

// Env is wat een actie nodig heeft: opslag, de klok, events en de rest van het platform.
type Env struct {
	Store  Store
	Now    func() time.Time
	Events *platform.Broker
	Deps   platform.Deps
}

// NewTestEnv maakt een Env met een lege MemStore en een vaste klok; voor tests.
func NewTestEnv(now time.Time) Env {
	return Env{Store: NewMemStore(), Now: func() time.Time { return now }, Events: platform.NewBroker(16)}
}
