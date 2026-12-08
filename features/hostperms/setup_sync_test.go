package hostperms

import (
	"os"
	"strings"
	"testing"
)

const setupLogicTS = "../../web/src/features/hosts/setup_logic.ts"

func TestRequiredPrivilegesContainStoryRights(t *testing.T) {
	have := map[string]bool{}
	for _, p := range RequiredPrivileges() {
		have[p] = true
	}
	for _, p := range []string{
		"VM.Allocate", "VM.Audit", "VM.Console", "VM.PowerMgmt", "VM.Config.CPU", "VM.Config.Memory",
		"VM.Config.Disk", "VM.Config.Network", "VM.Config.Options", "Datastore.Allocate",
		"Datastore.AllocateSpace", "Datastore.AllocateTemplate", "Datastore.Audit", "Sys.Audit", "SDN.Use",
	} {
		if !have[p] {
			t.Errorf("recht %s ontbreekt in RequiredPrivileges", p)
		}
	}
}

func TestSetupInstructionUsesSamePrivilegesAsPermissionCheck(t *testing.T) {
	raw, err := os.ReadFile(setupLogicTS)
	if err != nil {
		t.Fatalf("setup_logic.ts niet leesbaar: %v", err)
	}
	src := string(raw)
	for _, p := range RequiredPrivileges() {
		if !strings.Contains(src, `"`+p+`"`) {
			t.Errorf("recht %s staat niet in PRIVILEGES van setup_logic.ts", p)
		}
	}
}
