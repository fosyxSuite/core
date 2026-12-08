package hosts

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

const goodAuth = "PVEAPIToken=root@pam!core=GOED"

// nepProxmox bouwt een nepserver met de Proxmox-paden; containers is de JSON van /lxc.
func nepProxmox(t *testing.T, lxc string) *httptest.Server {
	t.Helper()
	routes := map[string]string{
		"/api2/json/nodes":              `{"data":[{"node":"pve1"}]}`,
		"/api2/json/nodes/pve1/status":  `{"data":{"cpu":0.125,"cpuinfo":{"cpus":8},"memory":{"used":4294967296,"total":17179869184}}}`,
		"/api2/json/nodes/pve1/storage": `{"data":[{"storage":"local","used":100,"total":1000},{"storage":"leeg"}]}`,
		"/api2/json/nodes/pve1/network": `{"data":[{"iface":"eno1","type":"eth","active":0},{"iface":"vmbr0","type":"bridge","active":1}]}`,
		"/api2/json/nodes/pve1/rrddata": `{"data":[{"netin":10,"netout":20},{"netin":null},{"netin":5,"netout":1}]}`,
		"/api2/json/nodes/pve1/lxc":     lxc,
	}
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != goodAuth {
			http.Error(w, "no", http.StatusUnauthorized)
			return
		}
		body, ok := routes[r.URL.Path]
		if !ok {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(body))
	}))
}

func conn(srv *httptest.Server, secret string) Conn {
	return Conn{Address: srv.URL, TokenID: "root@pam!core", TokenSecret: secret}
}

func TestProxmoxCheckValidToken(t *testing.T) {
	srv := nepProxmox(t, `{"data":[]}`)
	defer srv.Close()
	if err := NewProxmoxAPI(false).Check(context.Background(), conn(srv, "GOED")); err != nil {
		t.Fatal(err)
	}
}

func TestProxmoxInvalidTokenIsErrTokenInvalid(t *testing.T) {
	srv := nepProxmox(t, `{"data":[]}`)
	defer srv.Close()
	err := NewProxmoxAPI(false).Check(context.Background(), conn(srv, "FOUT-GEHEIM"))
	if !errors.Is(err, ErrTokenInvalid) || strings.Contains(err.Error(), "FOUT-GEHEIM") {
		t.Fatalf("%v", err)
	}
}

// Herstel: een geweigerde verbinding is geen_verbinding (ErrNoConnection), niet meer de algemene host_onbereikbaar.
func TestProxmoxRefusedConnectionIsUnreachable(t *testing.T) {
	srv := nepProxmox(t, `{"data":[]}`)
	c := conn(srv, "GEHEIM-X")
	srv.Close()
	err := NewProxmoxAPI(false).Check(context.Background(), c)
	if !errors.Is(err, ErrNoConnection) || strings.Contains(err.Error(), "GEHEIM-X") {
		t.Fatalf("%v", err)
	}
}

func TestProxmoxCapacityCombinesNodeEndpoints(t *testing.T) {
	srv := nepProxmox(t, `{"data":[]}`)
	defer srv.Close()
	s, err := NewProxmoxAPI(false).Capacity(context.Background(), conn(srv, "GOED"))
	if err != nil {
		t.Fatal(err)
	}
	if s.CPU.Cores != 8 || s.CPU.UsagePct != 12.5 || s.Memory.Used != 4<<30 || s.Memory.Total != 16<<30 {
		t.Fatalf("%+v", s)
	}
	if len(s.Storage) != 2 || s.Storage[0].Name != "local" || s.Storage[0].Total != 1000 {
		t.Fatalf("%+v", s.Storage)
	}
	if len(s.Network) != 2 || s.Network[0].Status != "down" || s.Network[1].Status != "up" {
		t.Fatalf("%+v", s.Network)
	}
	if s.Network[1].RxBytes != 15*60 || s.Network[1].TxBytes != 21*60 || s.Network[0].RxBytes != 0 {
		t.Fatalf("netwerk %+v", s.Network)
	}
}

func TestProxmoxContainersEmptyAndFilled(t *testing.T) {
	srv := nepProxmox(t, `{"data":[]}`)
	cs, err := NewProxmoxAPI(false).Containers(context.Background(), conn(srv, "GOED"))
	srv.Close()
	if err != nil || cs == nil || len(cs) != 0 {
		t.Fatalf("%v %v", cs, err)
	}
	srv = nepProxmox(t, `{"data":[{"vmid":101,"name":"db","status":"running","cpu":0.035,"mem":100,"maxmem":512}]}`)
	defer srv.Close()
	cs, err = NewProxmoxAPI(false).Containers(context.Background(), conn(srv, "GOED"))
	if err != nil || len(cs) != 1 || cs[0] != (Container{ID: 101, Name: "db", Status: "running", CPUPct: 3.5, MemUsed: 100, MemTotal: 512}) {
		t.Fatalf("%+v %v", cs, err)
	}
}

func TestConnNeverPrintsSecret(t *testing.T) {
	c := Conn{Address: "https://x", TokenID: "a@b!c", TokenSecret: "TOPGEHEIM"}
	for _, s := range []string{c.String(), c.GoString()} {
		if strings.Contains(s, "TOPGEHEIM") {
			t.Fatal(s)
		}
	}
}
