package installs

import (
	"context"
	"log"
)

// Run is de werker: verwerkt de wachtrij één installatie tegelijk tot ctx klaar is. Bij een lege wachtrij of een fout wacht hij
// PollInterval (rt.Sleep). Fouten komen in de serverlog (nooit met geheimen: Process en de Provisioner nemen er geen op).
func Run(ctx context.Context, env Env, rt Runtime) {
	for ctx.Err() == nil {
		did, err := RunOnce(ctx, env, rt)
		if err != nil {
			log.Printf("installs: %v", err)
		}
		if did && err == nil {
			continue
		}
		if rt.Sleep(ctx, PollInterval) != nil {
			return
		}
	}
}
