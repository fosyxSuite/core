package outbox

import (
	"context"
	"time"
)

// DefaultConfig: 5 pogingen, 1 s basiswachttijd, maximaal 5 minuten, batch van 50.
func DefaultConfig() Config {
	return Config{MaxAttempts: 5, BaseDelay: time.Second, MaxDelay: 5 * time.Minute, BatchSize: 50}
}

// Dispatcher publiceert verschuldigde items van alle tenants via Bus.
type Dispatcher struct {
	Queue Outbox
	Bus   Bus
	Cfg   Config
	Now   func() time.Time
}

// NewDispatcher maakt een Dispatcher.
func NewDispatcher(q Outbox, b Bus, cfg Config, now func() time.Time) *Dispatcher {
	return &Dispatcher{Queue: q, Bus: b, Cfg: cfg, Now: now}
}

// RunOnce verwerkt één ronde en geeft het aantal succesvol gepubliceerde items.
// Een fout bij Update stopt de ronde meteen (item blijft pending, at-least-once);
// een publicatiefout stopt de ronde niet.
func (d *Dispatcher) RunOnce(ctx context.Context) (int, error) {
	now := d.Now()
	tenants, err := d.Queue.Tenants(ctx)
	if err != nil {
		return 0, err
	}
	count := 0
	for _, tenant := range tenants {
		items, err := d.Queue.Due(ctx, tenant, now, d.Cfg.BatchSize)
		if err != nil {
			return count, err
		}
		for _, it := range items {
			if err := ctx.Err(); err != nil {
				return count, err
			}
			perr := d.Bus.Publish(ctx, it.Topic, it.ID, it.Payload)
			next := NextState(it, perr != nil, now, d.Cfg)
			if err := d.Queue.Update(ctx, next); err != nil {
				return count, err
			}
			if perr == nil {
				count++
			}
		}
	}
	return count, nil
}
