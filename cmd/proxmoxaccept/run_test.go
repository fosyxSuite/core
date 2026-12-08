package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

const secretPw = "a!b$c&d;e f=g"
const adminPw = "adminpw-geheim"
const tokenSecret = "geheim-xyz"

// fakePVE is een nep-Proxmox: elke aanraking van een vreemde container of van 'core' wordt gelogd en geweigerd.
type fakePVE struct {
	mu        sync.Mutex
	cts       []PVECT
	token     bool
	paths     []string
	forbidden []string // aanrakingen die niet mochten
}

func (p *fakePVE) hasCT(vmid int) (PVECT, bool) {
	for _, c := range p.cts {
		if c.VMID == vmid {
			return c, true
		}
	}
	return PVECT{}, false
}

func (p *fakePVE) handler() http.Handler {
	mux := http.NewServeMux()
	out := func(w http.ResponseWriter, v any) { _ = json.NewEncoder(w).Encode(map[string]any{"data": v}) }
	guard := func(w http.ResponseWriter, r *http.Request) bool {
		p.mu.Lock()
		defer p.mu.Unlock()
		p.paths = append(p.paths, r.Method+" "+r.URL.Path)
		if strings.Contains(r.URL.Path, "core") {
			p.forbidden = append(p.forbidden, r.URL.Path)
			http.Error(w, "core is verboden", 500)
			return false
		}
		if v := r.PathValue("vmid"); v != "" {
			n, _ := strconv.Atoi(v)
			if c, ok := p.hasCT(n); ok && !IsAcceptName(c.Name) {
				p.forbidden = append(p.forbidden, r.URL.Path)
				http.Error(w, "vreemde container", 500)
				return false
			}
		}
		return true
	}
	mux.HandleFunc("POST /api2/json/access/ticket", func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		if r.PostForm.Get("password") != secretPw {
			http.Error(w, "wachtwoord "+r.PostForm.Get("password")+" fout", 401)
			return
		}
		out(w, map[string]string{"ticket": "tk", "CSRFPreventionToken": "cs"})
	})
	mux.HandleFunc("GET /api2/json/nodes", func(w http.ResponseWriter, r *http.Request) {
		if guard(w, r) {
			out(w, []map[string]string{{"node": "pve"}})
		}
	})
	mux.HandleFunc("GET /api2/json/nodes/{n}/lxc", func(w http.ResponseWriter, r *http.Request) {
		if guard(w, r) {
			p.mu.Lock()
			defer p.mu.Unlock()
			out(w, p.cts)
		}
	})
	mux.HandleFunc("POST /api2/json/nodes/{n}/lxc/{vmid}/status/stop", func(w http.ResponseWriter, r *http.Request) {
		if guard(w, r) {
			p.mu.Lock()
			defer p.mu.Unlock()
			n, _ := strconv.Atoi(r.PathValue("vmid"))
			for i := range p.cts {
				if p.cts[i].VMID == n {
					p.cts[i].Status = "stopped"
				}
			}
			out(w, "UPID:stop")
		}
	})
	mux.HandleFunc("DELETE /api2/json/nodes/{n}/lxc/{vmid}", func(w http.ResponseWriter, r *http.Request) {
		if guard(w, r) {
			p.mu.Lock()
			defer p.mu.Unlock()
			n, _ := strconv.Atoi(r.PathValue("vmid"))
			if c, ok := p.hasCT(n); ok && c.Status == "running" {
				http.Error(w, "nog actief", 500)
				return
			}
			p.removeCT(n)
			out(w, "UPID:del")
		}
	})
	mux.HandleFunc("GET /api2/json/nodes/{n}/tasks/{upid}/status", func(w http.ResponseWriter, r *http.Request) {
		if guard(w, r) {
			out(w, map[string]string{"status": "stopped", "exitstatus": "OK"})
		}
	})
	mux.HandleFunc("GET /api2/json/access/users/{u}/token", func(w http.ResponseWriter, r *http.Request) {
		if guard(w, r) {
			p.mu.Lock()
			defer p.mu.Unlock()
			list := []map[string]string{{"tokenid": "core"}}
			if p.token {
				list = append(list, map[string]string{"tokenid": "acceptatie"})
			}
			out(w, list)
		}
	})
	mux.HandleFunc("DELETE /api2/json/access/users/{u}/token/{name}", func(w http.ResponseWriter, r *http.Request) {
		if guard(w, r) {
			p.mu.Lock()
			defer p.mu.Unlock()
			p.token = false
			out(w, nil)
		}
	})
	return mux
}

func (p *fakePVE) removeCT(vmid int) {
	var keep []PVECT
	for _, c := range p.cts {
		if c.VMID != vmid {
			keep = append(keep, c)
		}
	}
	p.cts = keep
}

type cluster struct {
	ID   int64
	Name string
}

// fakeCore is een nep-Core met dezelfde API-vormen als de echte.
type fakeCore struct {
	mu          sync.Mutex
	pve         *fakePVE
	hosts       []hostRow
	clusters    []cluster
	nextID      int64
	hostStatus  string
	permsCode   int
	ops         []string // opeenvolgende operatiestatussen; de laatste blijft gelden
	opIdx       int
	opReason    string
	setupBodies []map[string]any
	reqs        []string
	deletedHost []int64
	onInstall   func()
	selfSigned  bool
}

func newCore(p *fakePVE) *fakeCore {
	return &fakeCore{pve: p, nextID: 100, hostStatus: "online", permsCode: 200, ops: []string{"RUNNING", "DONE"}}
}

func (f *fakeCore) handler() http.Handler {
	mux := http.NewServeMux()
	js := func(w http.ResponseWriter, code int, v any) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(code)
		_ = json.NewEncoder(w).Encode(v)
	}
	h := func(pattern string, fn func(w http.ResponseWriter, r *http.Request)) {
		mux.HandleFunc(pattern, func(w http.ResponseWriter, r *http.Request) {
			f.mu.Lock()
			f.reqs = append(f.reqs, r.Method+" "+r.URL.Path)
			f.mu.Unlock()
			fn(w, r)
		})
	}
	h("POST /api/v1/auth/login", func(w http.ResponseWriter, r *http.Request) { js(w, 200, map[string]any{"token": "tok"}) })
	h("POST /api/v1/hosts/token-setup", func(w http.ResponseWriter, r *http.Request) {
		var in map[string]any
		_ = json.NewDecoder(r.Body).Decode(&in)
		f.mu.Lock()
		defer f.mu.Unlock()
		f.setupBodies = append(f.setupBodies, in)
		if in["admin_password"] != secretPw {
			js(w, 502, map[string]any{"error": "aanmelding_mislukt: wachtwoord " + fmt.Sprint(in["admin_password"]) + " en " + adminPw})
			return
		}
		if f.selfSigned && in["trust_fingerprint"] != testFP {
			js(w, 502, map[string]any{"error": "certificaat_onbekend: " + testFP, "code": "certificaat_onbekend"})
			return
		}
		f.pve.mu.Lock()
		f.pve.token = true
		f.pve.mu.Unlock()
		js(w, 200, map[string]any{"token_id": AcceptTokenID, "token_secret": tokenSecret, "connection_ok": true})
	})
	h("POST /api/v1/hosts/check", func(w http.ResponseWriter, r *http.Request) {
		js(w, 200, map[string]any{"status": "ok", "node": "pve", "nodes": []string{"pve"}})
	})
	h("POST /api/v1/hosts", func(w http.ResponseWriter, r *http.Request) {
		var in map[string]any
		_ = json.NewDecoder(r.Body).Decode(&in)
		f.mu.Lock()
		defer f.mu.Unlock()
		f.nextID++
		row := hostRow{ID: f.nextID, Naam: fmt.Sprint(in["naam"])}
		f.hosts = append(f.hosts, row)
		js(w, 201, row)
	})
	h("GET /api/v1/hosts", func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		defer f.mu.Unlock()
		js(w, 200, append([]hostRow{}, f.hosts...))
	})
	h("GET /api/v1/hosts/{id}", func(w http.ResponseWriter, r *http.Request) {
		js(w, 200, map[string]any{"id": r.PathValue("id"), "naam": HostName, "status": f.hostStatus})
	})
	h("GET /api/v1/hosts/{id}/permissions", func(w http.ResponseWriter, r *http.Request) {
		js(w, f.permsCode, map[string]any{"ok": f.permsCode == 200})
	})
	h("DELETE /api/v1/hosts/{id}", func(w http.ResponseWriter, r *http.Request) {
		id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
		f.mu.Lock()
		defer f.mu.Unlock()
		f.deletedHost = append(f.deletedHost, id)
		var keep []hostRow
		for _, x := range f.hosts {
			if x.ID != id {
				keep = append(keep, x)
			}
		}
		f.hosts = keep
		w.WriteHeader(204)
	})
	h("POST /api/v1/databases/clusters", func(w http.ResponseWriter, r *http.Request) {
		var in map[string]any
		_ = json.NewDecoder(r.Body).Decode(&in)
		f.mu.Lock()
		f.nextID++
		c := cluster{ID: f.nextID, Name: fmt.Sprint(in["naam"])}
		f.clusters = append(f.clusters, c)
		f.mu.Unlock()
		f.pve.mu.Lock()
		f.pve.cts = append(f.pve.cts, PVECT{VMID: int(c.ID), Name: c.Name + "-1", Status: "running"})
		f.pve.mu.Unlock()
		if f.onInstall != nil {
			f.onInstall()
		}
		js(w, 202, map[string]any{"id": "op1", "cluster_id": c.ID, "status": "RUNNING", "bestaand": false})
	})
	h("GET /api/v1/databases/clusters", func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		defer f.mu.Unlock()
		items := []map[string]any{}
		for _, c := range f.clusters {
			items = append(items, map[string]any{"id": c.ID, "name": c.Name})
		}
		js(w, 200, map[string]any{"items": items, "next": ""})
	})
	h("DELETE /api/v1/databases/clusters/{id}", func(w http.ResponseWriter, r *http.Request) {
		id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
		f.mu.Lock()
		var keep []cluster
		for _, c := range f.clusters {
			if c.ID != id {
				keep = append(keep, c)
			}
		}
		f.clusters = keep
		f.mu.Unlock()
		f.pve.mu.Lock()
		f.pve.removeCT(int(id))
		f.pve.mu.Unlock()
		w.WriteHeader(204)
	})
	h("GET /api/v1/operations/{id}", func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		defer f.mu.Unlock()
		st := f.ops[min(f.opIdx, len(f.ops)-1)]
		f.opIdx++
		op := map[string]any{"id": "op1", "status": st, "reason": "", "steps": []map[string]any{}}
		if st == "FAILED" {
			op["reason"] = f.opReason
			op["steps"] = []map[string]any{{"name": "Containers aanmaken", "status": "FAILED", "lastLog": "x"}}
		}
		js(w, 200, op)
	})
	return mux
}

type env struct {
	core *fakeCore
	pve  *fakePVE
	d    Deps
}

func setup(t *testing.T) *env {
	t.Helper()
	p := &fakePVE{}
	ps := httptest.NewServer(p.handler())
	t.Cleanup(ps.Close)
	c := newCore(p)
	cs := httptest.NewServer(c.handler())
	t.Cleanup(cs.Close)
	vars := map[string]string{
		"TEST_PROXMOX_URL": ps.URL, "TEST_PROXMOX_ADMIN": "root@pam", "TEST_PROXMOX_PASSWORD": secretPw,
		"TEST_ACCOUNTS": "test-admin:" + adminPw + ":admin,test-user:userpw:user",
	}
	return &env{core: c, pve: p, d: Deps{
		Getenv:   func(k string) string { return vars[k] },
		ReadFile: func(string) ([]byte, error) { return nil, errors.New("geen bestand") },
		Client:   http.DefaultClient, PVE: http.DefaultClient, BaseURL: cs.URL,
		RunID: "t", Poll: time.Millisecond, MaxWait: 2 * time.Second,
	}}
}

// leftovers zet restanten én vreemde containers/hosts klaar.
func (e *env) leftovers() {
	e.pve.cts = []PVECT{
		{VMID: 301, Name: "dt-accept-oud", Status: "running"},
		{VMID: 302, Name: "dt-acceptx", Status: "running"},
		{VMID: 303, Name: "prod-dt-accept-1", Status: "running"},
		{VMID: 304, Name: "web", Status: "stopped"},
	}
	e.pve.token = true
	e.core.hosts = []hostRow{{ID: 50, Naam: "mijn-host"}, {ID: 51, Naam: HostName}}
}

func (e *env) run(t *testing.T, ctx context.Context) (int, string) {
	t.Helper()
	var out bytes.Buffer
	code := Run(ctx, e.d, &out)
	return code, out.String()
}

func (e *env) assertClean(t *testing.T) {
	t.Helper()
	for _, c := range e.pve.cts {
		if IsAcceptName(c.Name) {
			t.Errorf("container %s niet opgeruimd", c.Name)
		}
	}
	if e.pve.token {
		t.Error("token acceptatie niet verwijderd")
	}
	if len(e.core.clusters) != 0 {
		t.Errorf("clusters over: %v", e.core.clusters)
	}
	for _, h := range e.core.hosts {
		if h.Naam == HostName {
			t.Error("host acceptatie-proxmox niet verwijderd")
		}
	}
}

func (e *env) assertSafe(t *testing.T) {
	t.Helper()
	if len(e.pve.forbidden) > 0 {
		t.Errorf("verboden aanraking: %v", e.pve.forbidden)
	}
	for _, b := range e.core.setupBodies {
		if _, has := b["replace"]; has || b["token_name"] != "acceptatie" || b["user"] != "fosyx@pve" {
			t.Errorf("token-setup niet veilig: %v", b)
		}
	}
	for _, id := range e.core.deletedHost {
		if id == 50 {
			t.Error("vreemde host verwijderd")
		}
	}
}

func TestHappyFlowTwiceCleansRestantsAndTouchesNothingElse(t *testing.T) {
	e := setup(t)
	e.core.selfSigned = true
	e.leftovers()
	for i := 0; i < 2; i++ {
		e.core.opIdx = 0
		code, out := e.run(t, context.Background())
		if code != 0 {
			t.Fatalf("run %d: code %d: %s", i, code, out)
		}
		for _, want := range []string{"OK  Inloggen", "OK  Token automatisch aanmaken", "OK  Certificaat vertrouwen", "OK  Verbinding testen",
			"OK  Opslaan", "OK  Host online", "OK  Rechten", "OK  Database installeren", "OK  Containers opruimen", "OK  Token verwijderen"} {
			if !strings.Contains(out, want) {
				t.Fatalf("run %d mist %q in:\n%s", i, want, out)
			}
		}
		for _, bad := range []string{secretPw, adminPw, tokenSecret, "FOUT"} {
			if strings.Contains(out, bad) {
				t.Fatalf("run %d uitvoer bevat %q:\n%s", i, bad, out)
			}
		}
		e.assertClean(t)
		e.assertSafe(t)
	}
	if len(e.pve.cts) != 3 || len(e.core.hosts) != 1 || e.core.hosts[0].Naam != "mijn-host" {
		t.Fatalf("vreemde zaken veranderd: cts=%v hosts=%v", e.pve.cts, e.core.hosts)
	}
}

func TestOfflineHostFailsWithStepAndCleansUp(t *testing.T) {
	e := setup(t)
	e.core.hostStatus = "offline"
	code, out := e.run(t, context.Background())
	if code != 1 || !strings.Contains(out, "FOUT Host online") || !strings.Contains(out, "offline") {
		t.Fatalf("code %d: %s", code, out)
	}
	if strings.Contains(out, "Database installeren") {
		t.Fatalf("installatie mocht niet starten: %s", out)
	}
	e.assertClean(t)
	e.assertSafe(t)
}

func TestPermissionsErrorShowsStatusCode(t *testing.T) {
	e := setup(t)
	e.core.permsCode = 403
	code, out := e.run(t, context.Background())
	if code != 1 || !strings.Contains(out, "FOUT Rechten") || !strings.Contains(out, "403") {
		t.Fatalf("code %d: %s", code, out)
	}
	e.assertClean(t)
}

func TestFailedOperationReportsStepAndReasonThenCleansUp(t *testing.T) {
	e := setup(t)
	e.core.ops = []string{"RUNNING", "FAILED"}
	e.core.opReason = "template ontbreekt"
	code, out := e.run(t, context.Background())
	if code != 1 || !strings.Contains(out, "FOUT Database installeren") || !strings.Contains(out, "Containers aanmaken") || !strings.Contains(out, "template ontbreekt") {
		t.Fatalf("code %d: %s", code, out)
	}
	e.assertClean(t)
	e.assertSafe(t)
}

func TestOperationTimeoutIsReported(t *testing.T) {
	e := setup(t)
	e.core.ops = []string{"RUNNING"}
	e.d.MaxWait = 40 * time.Millisecond
	code, out := e.run(t, context.Background())
	if code != 1 || !strings.Contains(out, "FOUT Database installeren: time-out") {
		t.Fatalf("code %d: %s", code, out)
	}
	e.assertClean(t)
}

func TestInterruptionStillCleansUp(t *testing.T) {
	e := setup(t)
	e.core.ops = []string{"RUNNING"}
	ctx, cancel := context.WithCancel(context.Background())
	e.core.onInstall = cancel
	code, out := e.run(t, ctx)
	if code != 1 {
		t.Fatalf("code %d: %s", code, out)
	}
	e.assertClean(t)
	e.assertSafe(t)
}

func TestNoAdminAccountTouchesNothing(t *testing.T) {
	e := setup(t)
	e.leftovers()
	old := e.d.Getenv
	e.d.Getenv = func(k string) string {
		if k == "TEST_ACCOUNTS" {
			return "test-user:pw:user"
		}
		return old(k)
	}
	code, out := e.run(t, context.Background())
	if code != 1 || !strings.Contains(out, "FOUT") {
		t.Fatalf("code %d: %s", code, out)
	}
	if len(e.core.reqs) != 0 || len(e.pve.paths) != 0 {
		t.Fatalf("er mocht niets worden aangeraakt: %v %v", e.core.reqs, e.pve.paths)
	}
}

func TestMissingVariablesAreSkippedWithExitZero(t *testing.T) {
	e := setup(t)
	e.d.Getenv = func(k string) string {
		if k == "TEST_ACCOUNTS" {
			return "a:b:admin"
		}
		return ""
	}
	e.d.ReadFile = func(string) ([]byte, error) { return []byte("OTHER=1\n"), nil }
	code, out := e.run(t, context.Background())
	if code != 0 || !strings.Contains(out, "overgeslagen") || len(e.core.reqs) != 0 {
		t.Fatalf("code %d: %s", code, out)
	}
}

func TestWrongProxmoxPasswordFailsWithoutLeakingSecrets(t *testing.T) {
	e := setup(t)
	old := e.d.Getenv
	e.d.Getenv = func(k string) string {
		if k == "TEST_PROXMOX_PASSWORD" {
			return "fout!pw"
		}
		return old(k)
	}
	code, out := e.run(t, context.Background())
	if code != 1 || !strings.Contains(out, "FOUT") {
		t.Fatalf("code %d: %s", code, out)
	}
	for _, bad := range []string{"fout!pw", adminPw, secretPw} {
		if strings.Contains(out, bad) {
			t.Fatalf("uitvoer lekt %q: %s", bad, out)
		}
	}
}
