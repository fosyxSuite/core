package hosts

import (
	"context"
	"testing"
)

func TestProxmoxContainersIncludeDiskUsage(t *testing.T) {
	srv := nepProxmox(t, `{"data":[{"vmid":101,"name":"crm","status":"running","cpu":0.1,"mem":100,"maxmem":512,"disk":2048,"maxdisk":8192}]}`)
	defer srv.Close()
	cs, err := NewProxmoxAPI(false).Containers(context.Background(), conn(srv, "GOED"))
	if err != nil || len(cs) != 1 || cs[0].DiskUsed != 2048 || cs[0].DiskTotal != 8192 {
		t.Fatalf("%+v %v", cs, err)
	}
}
