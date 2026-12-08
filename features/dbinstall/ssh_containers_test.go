package dbinstall

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"fosyx-platform/features/hosts"
)

const testPubKey = "ssh-ed25519 AAAATESTKEY fosyx-core"

type fakePVE struct {
	mu       sync.Mutex
	lxcForm  map[string]string
	ifaceHit int
	ifaceIP  int // vanaf welk verzoek er een IP is (0 = nooit)
}

func (f *fakePVE) handler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		defer f.mu.Unlock()
		p := strings.TrimPrefix(r.URL.Path, "/api2/json")
		switch {
		case p == "/nodes":
			_, _ = w.Write([]byte(`{"data":[{"node":"pve"}]}`))
		case p == "/nodes/pve/lxc" && r.Method == http.MethodPost:
			_ = r.ParseForm()
			f.lxcForm = map[string]string{}
			for k := range r.PostForm {
				f.lxcForm[k] = r.PostForm.Get(k)
			}
			_, _ = w.Write([]byte(`{"data":"UPID:pve:1"}`))
		case strings.HasPrefix(p, "/nodes/pve/tasks/"):
			_, _ = w.Write([]byte(`{"data":{"status":"stopped","exitstatus":"OK"}}`))
		case strings.HasSuffix(p, "/interfaces"):
			f.ifaceHit++
			if f.ifaceIP > 0 && f.ifaceHit >= f.ifaceIP {
				_, _ = w.Write([]byte(`{"data":[{"name":"lo","inet":"127.0.0.1/8"},{"name":"eth0","inet":"10.1.2.3/24"}]}`))
			} else {
				_, _ = w.Write([]byte(`{"data":[{"name":"lo","inet":"127.0.0.1/8"}]}`))
			}
		default:
			http.NotFound(w, r)
		}
	})
}

func startPVE(t *testing.T, f *fakePVE) hosts.Conn {
	t.Helper()
	srv := httptest.NewServer(f.handler())
	t.Cleanup(srv.Close)
	return hosts.Conn{Address: srv.URL, TokenID: "root@pam!core", TokenSecret: "GEHEIM-TOKEN"}
}

func TestCreateSendsPublicSSHKey(t *testing.T) {
	f := &fakePVE{}
	conn := startPVE(t, f)
	c := SSHContainers{ProxmoxContainers: &ProxmoxContainers{}, PublicKey: testPubKey}
	spec := ContainerSpec{VMID: 9001, Hostname: "db-1", Template: "local:vztmpl/x.tar.zst", Storage: "local-lvm", Bridge: "vmbr0", IP: "dhcp", VCPU: 2, MemoryMB: 2048, DiskGB: 10}
	vmid, err := c.Create(context.Background(), conn, spec)
	if err != nil || vmid != 9001 {
		t.Fatalf("vmid=%d err=%v", vmid, err)
	}
	if f.lxcForm["ssh-public-keys"] != testPubKey || f.lxcForm["vmid"] != "9001" || f.lxcForm["net0"] != "name=eth0,bridge=vmbr0,ip=dhcp" {
		t.Fatalf("form=%v", f.lxcForm)
	}
}

func TestIPResolverPollsUntilIPKnown(t *testing.T) {
	f := &fakePVE{ifaceIP: 3}
	conn := startPVE(t, f)
	var slept time.Duration
	r := IPResolver{PC: &ProxmoxContainers{}, Sleep: func(d time.Duration) { slept += d }}
	ip, err := r.IP(context.Background(), conn, 9001)
	if err != nil || ip != "10.1.2.3" || slept != 4*time.Second {
		t.Fatalf("ip=%q err=%v slept=%v", ip, err, slept)
	}
}

func TestIPResolverTimesOutAfter120s(t *testing.T) {
	f := &fakePVE{}
	conn := startPVE(t, f)
	var slept time.Duration
	r := IPResolver{PC: &ProxmoxContainers{}, Sleep: func(d time.Duration) { slept += d }}
	_, err := r.IP(context.Background(), conn, 9001)
	if err == nil || err.Error() != "geen IP-adres na 120 s" || slept != 120*time.Second {
		t.Fatalf("err=%v slept=%v", err, slept)
	}
	if strings.Contains(err.Error(), conn.TokenSecret) {
		t.Fatal("token in fout")
	}
}
