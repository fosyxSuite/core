package installs

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"

	"fosyx-platform/features/hosts"
)

const goodAuth = "PVEAPIToken=root@pam!core=GOED"

// nepPVE is een nep-Proxmox met de paden die de provisioner gebruikt.
type nepPVE struct {
	mu        sync.Mutex
	reqs      []string
	forms     map[string]url.Values
	taskPolls int    // zoveel taakpolls antwoorden "running"
	taskExit  string // exitstatus van de taak (standaard OK)
	polled    int
	noIP      bool
	missing   bool // de container bestaat niet
}

func (n *nepPVE) data(w http.ResponseWriter, d string) {
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write([]byte(`{"data":` + d + `}`))
}

func (n *nepPVE) serve(w http.ResponseWriter, r *http.Request) {
	if r.Header.Get("Authorization") != goodAuth {
		http.Error(w, "no", http.StatusUnauthorized)
		return
	}
	_ = r.ParseForm()
	key := r.Method + " " + r.URL.Path
	n.mu.Lock()
	n.reqs = append(n.reqs, key)
	n.forms[key] = r.Form
	n.mu.Unlock()
	p := strings.TrimPrefix(r.URL.Path, "/api2/json")
	switch {
	case p == "/nodes":
		n.data(w, `[{"node":"pve1"}]`)
	case p == "/cluster/nextid":
		n.data(w, `"105"`)
	case strings.HasPrefix(p, "/nodes/pve1/tasks/"):
		n.mu.Lock()
		n.polled++
		running := n.polled <= n.taskPolls
		exit := n.taskExit
		n.mu.Unlock()
		if exit == "" {
			exit = "OK"
		}
		if running {
			n.data(w, `{"status":"running"}`)
			return
		}
		n.data(w, `{"status":"stopped","exitstatus":"`+exit+`"}`)
	case strings.HasSuffix(p, "/status/current"):
		if n.missing {
			http.Error(w, "does not exist", http.StatusInternalServerError)
			return
		}
		n.data(w, `{"status":"stopped"}`)
	case strings.HasSuffix(p, "/interfaces"):
		if n.noIP {
			n.data(w, `[{"name":"lo","inet":"127.0.0.1/8"},{"name":"eth0"}]`)
			return
		}
		n.data(w, `[{"name":"lo","inet":"127.0.0.1/8"},{"name":"eth0","inet":"10.0.0.5/24"}]`)
	case strings.HasSuffix(p, "/config") && r.Method == http.MethodPut:
		n.data(w, `null`)
	case r.Method == http.MethodPost || r.Method == http.MethodDelete:
		n.data(w, `"UPID:pve1:1"`)
	default:
		http.NotFound(w, r)
	}
}

func newPVE(t *testing.T) (*nepPVE, *httptest.Server, *ProxmoxProvisioner, hosts.Conn, *int) {
	t.Helper()
	n := &nepPVE{forms: map[string]url.Values{}}
	srv := httptest.NewServer(http.HandlerFunc(n.serve))
	t.Cleanup(srv.Close)
	sleeps := 0
	p := NewProxmoxProvisioner(srv.Client())
	p.Sleep = func(context.Context, time.Duration) error { sleeps++; return nil }
	c := hosts.Conn{Address: srv.URL, TokenID: "root@pam!core", TokenSecret: "GOED"}
	return n, srv, p, c, &sleeps
}

func (n *nepPVE) saw(key string) bool {
	n.mu.Lock()
	defer n.mu.Unlock()
	for _, r := range n.reqs {
		if r == key {
			return true
		}
	}
	return false
}

func TestProxmoxCreateSendsContainerSettingsAndWaitsForTask(t *testing.T) {
	n, _, p, c, sleeps := newPVE(t)
	n.taskPolls = 2
	spec := BuildSpec("FosyxDBM", "1.2.0", SpecDefaults{})
	vmid, err := p.Create(context.Background(), c, spec)
	if err != nil || vmid != 105 {
		t.Fatalf("%d %v", vmid, err)
	}
	if *sleeps != 2 {
		t.Fatalf("hoort 2 keer te wachten op de taak: %d", *sleeps)
	}
	f := n.forms["POST /api2/json/nodes/pve1/lxc"]
	want := map[string]string{
		"vmid": "105", "ostemplate": "local:vztmpl/fosyx-fosyxdbm-1.2.0.tar.zst", "hostname": "fosyx-fosyxdbm",
		"rootfs": "local-lvm:8", "memory": "1024", "cores": "2", "unprivileged": "1", "start": "0", "onboot": "1", "tags": "fosyx",
	}
	for k, v := range want {
		if f.Get(k) != v {
			t.Errorf("%s = %q, wilde %q", k, f.Get(k), v)
		}
	}
	if !strings.Contains(f.Get("net0"), "bridge=vmbr0") || !strings.Contains(f.Get("net0"), "ip=dhcp") {
		t.Errorf("net0 = %q", f.Get("net0"))
	}
}

func TestProxmoxCreateTaskFailureStillReturnsVMID(t *testing.T) {
	n, _, p, c, _ := newPVE(t)
	n.taskExit = "TASK ERROR: storage does not exist"
	vmid, err := p.Create(context.Background(), c, BuildSpec("FosyxDBM", "1.2.0", SpecDefaults{}))
	if vmid != 105 || err == nil || !strings.Contains(err.Error(), "storage does not exist") {
		t.Fatalf("%d %v", vmid, err)
	}
}

func TestProxmoxTaskTimeout(t *testing.T) {
	n, _, p, c, _ := newPVE(t)
	n.taskPolls = 1000
	p.TaskTimeout, p.PollEvery = 3*time.Second, time.Second
	err := p.Start(context.Background(), c, 105)
	if err == nil || !strings.Contains(err.Error(), "time-out") {
		t.Fatalf("%v", err)
	}
	if n.polled != 3 {
		t.Fatalf("hoort 3 keer te pollen: %d", n.polled)
	}
}

func TestProxmoxInstallSetsConfig(t *testing.T) {
	n, _, p, c, _ := newPVE(t)
	spec := BuildSpec("FosyxDBM", "1.2.0", SpecDefaults{})
	if err := p.Install(context.Background(), c, 105, spec); err != nil {
		t.Fatal(err)
	}
	f := n.forms["PUT /api2/json/nodes/pve1/lxc/105/config"]
	if f.Get("onboot") != "1" || f.Get("tags") != "fosyx" || f.Get("description") != spec.Description {
		t.Fatalf("%v", f)
	}
}

func TestProxmoxStartPostsStartAndWaits(t *testing.T) {
	n, _, p, c, _ := newPVE(t)
	if err := p.Start(context.Background(), c, 105); err != nil {
		t.Fatal(err)
	}
	if !n.saw("POST /api2/json/nodes/pve1/lxc/105/status/start") || !n.saw("GET /api2/json/nodes/pve1/tasks/UPID:pve1:1/status") {
		t.Fatalf("%v", n.reqs)
	}
}

func TestProxmoxAddressSkipsLoopbackAndMask(t *testing.T) {
	n, _, p, c, _ := newPVE(t)
	got, err := p.Address(context.Background(), c, 105)
	if err != nil || got != "http://10.0.0.5:8080" {
		t.Fatalf("%q %v", got, err)
	}
	n.noIP = true
	if _, err := p.Address(context.Background(), c, 105); err == nil {
		t.Fatal("zonder IP-adres hoort een fout te komen")
	}
}

func TestProxmoxDeleteStopsThenDestroysWithPurge(t *testing.T) {
	n, _, p, c, _ := newPVE(t)
	if err := p.Delete(context.Background(), c, 105); err != nil {
		t.Fatal(err)
	}
	if !n.saw("POST /api2/json/nodes/pve1/lxc/105/status/stop") || !n.saw("DELETE /api2/json/nodes/pve1/lxc/105") {
		t.Fatalf("%v", n.reqs)
	}
	f := n.forms["DELETE /api2/json/nodes/pve1/lxc/105"]
	if f.Get("purge") != "1" || f.Get("destroy-unreferenced-disks") != "1" {
		t.Fatalf("%v", f)
	}
}

func TestProxmoxDeleteOfMissingContainerIsNoError(t *testing.T) {
	n, _, p, c, _ := newPVE(t)
	n.missing = true
	if err := p.Delete(context.Background(), c, 105); err != nil {
		t.Fatal(err)
	}
	if n.saw("DELETE /api2/json/nodes/pve1/lxc/105") || n.saw("POST /api2/json/nodes/pve1/lxc/105/status/stop") {
		t.Fatalf("niets te verwijderen: %v", n.reqs)
	}
}

func TestProxmoxWrongTokenIsErrTokenInvalidWithoutSecret(t *testing.T) {
	_, _, p, c, _ := newPVE(t)
	c.TokenSecret = "FOUT-GEHEIM"
	err := p.Start(context.Background(), c, 105)
	if !errors.Is(err, hosts.ErrTokenInvalid) || strings.Contains(err.Error(), "FOUT-GEHEIM") {
		t.Fatalf("%v", err)
	}
}

func TestProxmoxClosedServerIsHostUnreachable(t *testing.T) {
	_, srv, p, c, _ := newPVE(t)
	c.TokenSecret = "GEHEIM-X"
	srv.Close()
	_, err := p.Create(context.Background(), c, BuildSpec("FosyxDBM", "1.2.0", SpecDefaults{}))
	if !errors.Is(err, hosts.ErrHostUnreachable) || strings.Contains(err.Error(), "GEHEIM-X") {
		t.Fatalf("%v", err)
	}
}
