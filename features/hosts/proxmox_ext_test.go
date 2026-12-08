package hosts

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func nepMeerdereNodes(t *testing.T) *httptest.Server {
	t.Helper()
	routes := map[string]string{
		"/api2/json/nodes":              `{"data":[{"node":"pve1"},{"node":"pve2"}]}`,
		"/api2/json/nodes/pve2/rrddata": `{"data":[{"time":120,"cpu":0.25,"memused":1,"memtotal":2,"rootused":1,"roottotal":4},{"time":60,"cpu":null}]}`,
		"/api2/json/nodes/pve1/rrddata": `{"data":[{"time":60,"cpu":0.5}]}`,
	}
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, ok := routes[r.URL.Path]
		if !ok || r.URL.Query().Get("timeframe") == "" && r.URL.Path != "/api2/json/nodes" {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write([]byte(body))
	}))
}

func TestProxmoxNodesAndHistoryUseChosenNode(t *testing.T) {
	srv := nepMeerdereNodes(t)
	defer srv.Close()
	p := NewProxmoxAPI(false)
	c := Conn{Address: srv.URL, TokenID: "root@pam!core", TokenSecret: "x"}
	nodes, err := p.Nodes(context.Background(), c)
	if err != nil || len(nodes) != 2 || nodes[1] != "pve2" {
		t.Fatalf("%v %v", nodes, err)
	}
	c.Node = "pve2"
	pts, err := p.History(context.Background(), c)
	if err != nil || len(pts) != 2 || pts[0].Tijd != 60 || pts[1].CPU != 25 || pts[1].Geheugen != 50 || pts[1].Schijf != 25 {
		t.Fatalf("%+v %v", pts, err)
	}
	c.Node = ""
	if pts, err = p.History(context.Background(), c); err != nil || len(pts) != 1 || pts[0].CPU != 50 {
		t.Fatalf("eerste node: %+v %v", pts, err)
	}
}
