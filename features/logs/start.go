package logs

import (
	"context"
	"log"
	"os"
	"time"

	"fosyx-platform/platform"
)

// Start zet de CE-logdienst op schijf op (ConfigFromEnv), maakt hem de backend en start de opruimlus
// (direct en daarna elke SweepInterval) tot ctx eindigt. Mislukt een ronde, dan volgt een waarschuwing.
func Start(ctx context.Context, deps platform.Deps) {
	now := deps.Now
	if now == nil {
		now = time.Now
	}
	d := NewDiskLog(ConfigFromEnv(os.Getenv))
	SetBackend(d)
	go sweepLoop(ctx, d, now)
}

func sweepLoop(ctx context.Context, b FosyxLog, now func() time.Time) {
	run := func() {
		if n, err := b.Sweep(ctx, now()); err != nil {
			log.Printf("waarschuwing: logopruiming mislukt: %v", err)
		} else if n > 0 {
			log.Printf("logopruiming: %d regels verwijderd", n)
		}
	}
	run()
	t := time.NewTicker(SweepInterval)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			run()
		}
	}
}
