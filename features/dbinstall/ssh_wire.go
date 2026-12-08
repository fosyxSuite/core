package dbinstall

import (
	"log"
	"os/exec"

	"fosyx-platform/features/dbpct"
	"fosyx-platform/features/hosts"
)

// wireContainers kiest de uitvoerder: staat `pct` in PATH, dan SystemRunner (Core draait op de node); anders SSHRunner met
// SSHContainers (publieke sleutel in elke nieuwe container). Lukt de sleutel niet, dan een waarschuwing en SystemRunner.
func wireContainers(hostsRT hosts.Runtime, dataDir string) (Containers, dbpct.Runner) {
	pc := &ProxmoxContainers{}
	if dbpct.UsePct(exec.LookPath) {
		return pc, dbpct.SystemRunner{}
	}
	id, err := dbpct.LoadOrCreateSSHKey(dataDir, hostsRT.Key)
	if err != nil {
		log.Printf("waarschuwing: dbinstall: SSH-sleutel niet beschikbaar: %v", err)
		return pc, dbpct.SystemRunner{}
	}
	runner := &dbpct.SSHRunner{Signer: id.Signer, Resolve: IPResolver{PC: pc}.IP}
	return SSHContainers{ProxmoxContainers: pc, PublicKey: id.PublicLine}, runner
}
