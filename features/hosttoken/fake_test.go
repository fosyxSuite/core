package hosttoken

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
)

// fakePVE is een nep-Proxmox (TLS, zelfondertekend) met de aanroepen die de client gebruikt.
// Net als echte Proxmox geeft GET /access/users/{onbekend}/token HTTP 500.
type fakePVE struct {
	srv      *httptest.Server
	mu       sync.Mutex
	password string
	users    map[string]bool
	roles    map[string]string // roleid -> privs (kommalijst)
	acls     []url.Values
	tokens   map[string]string // "user!naam" -> geheim
	privsep  map[string]string
	calls    []string // "METHOD pad"
	raw      []string // alle ontvangen bodies en headers (voor geheimen-controle)
	seq      int
}

const adminPW = "B33heerder-W@cht!"

func newFakePVE() *fakePVE {
	f := &fakePVE{password: adminPW, users: map[string]bool{}, roles: map[string]string{}, tokens: map[string]string{}, privsep: map[string]string{}}
	f.srv = httptest.NewTLSServer(http.HandlerFunc(f.serve))
	return f
}

func (f *fakePVE) count(prefix string) int {
	f.mu.Lock()
	defer f.mu.Unlock()
	n := 0
	for _, c := range f.calls {
		if strings.HasPrefix(c, prefix) {
			n++
		}
	}
	return n
}

func reply(w http.ResponseWriter, code int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(map[string]any{"data": data})
}

func (f *fakePVE) authorized(r *http.Request) bool {
	if a := r.Header.Get("Authorization"); strings.HasPrefix(a, "PVEAPIToken=") {
		v := strings.TrimPrefix(a, "PVEAPIToken=")
		if strings.HasPrefix(v, "root@pam!adm=") {
			return true
		}
		i := strings.LastIndex(v, "=")
		return i > 0 && f.tokens[v[:i]] == v[i+1:] && v[i+1:] != ""
	}
	c, err := r.Cookie("PVEAuthCookie")
	return err == nil && c.Value == "TICKET" && r.Header.Get("CSRFPreventionToken") != "" || (err == nil && c.Value == "TICKET" && r.Method == "GET")
}

func (f *fakePVE) serve(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	_ = r.ParseForm()
	p := strings.TrimPrefix(r.URL.Path, "/api2/json")
	f.calls = append(f.calls, r.Method+" "+p)
	f.raw = append(f.raw, r.Form.Encode()+"|"+r.Header.Get("Authorization"))
	if p == "/access/ticket" {
		if r.Form.Get("password") != f.password {
			reply(w, 401, nil)
			return
		}
		reply(w, 200, map[string]string{"ticket": "TICKET", "CSRFPreventionToken": "CSRF"})
		return
	}
	if !f.authorized(r) {
		reply(w, 401, nil)
		return
	}
	f.route(w, r, p)
}

func (f *fakePVE) route(w http.ResponseWriter, r *http.Request, p string) {
	switch {
	case p == "/version":
		reply(w, 200, map[string]string{"version": "8.2"})
	case p == "/nodes" && r.Method == "GET":
		reply(w, 200, []map[string]string{{"node": "pve1"}})
	case strings.HasPrefix(p, "/nodes/") && strings.HasSuffix(p, "/status"):
		reply(w, 200, map[string]any{
			"cpu": 0.1, "cpuinfo": map[string]any{"cpus": 4},
			"memory": map[string]any{"used": 1024, "total": 4096},
		})
	case strings.HasPrefix(p, "/nodes/"):
		reply(w, 200, []any{})
	case p == "/access/users" && r.Method == "GET":
		var l []map[string]string
		for u := range f.users {
			l = append(l, map[string]string{"userid": u})
		}
		reply(w, 200, l)
	case p == "/access/users":
		f.users[r.Form.Get("userid")] = true
		reply(w, 200, nil)
	case p == "/access/roles" && r.Method == "GET":
		var l []map[string]string
		for id, pr := range f.roles {
			l = append(l, map[string]string{"roleid": id, "privs": pr})
		}
		reply(w, 200, l)
	case p == "/access/roles":
		f.roles[r.Form.Get("roleid")] = r.Form.Get("privs")
		reply(w, 200, nil)
	case strings.HasPrefix(p, "/access/roles/") && r.Method == "PUT":
		f.roles[strings.TrimPrefix(p, "/access/roles/")] = r.Form.Get("privs")
		reply(w, 200, nil)
	case p == "/access/acl":
		f.acls = append(f.acls, r.Form)
		reply(w, 200, nil)
	case strings.HasPrefix(p, "/access/users/") && strings.Contains(p, "/token"):
		f.token(w, r, p)
	default:
		reply(w, 404, nil)
	}
}

func (f *fakePVE) token(w http.ResponseWriter, r *http.Request, p string) {
	rest := strings.TrimPrefix(p, "/access/users/")
	user, tail, _ := strings.Cut(rest, "/token")
	name := strings.TrimPrefix(tail, "/")
	id := user + "!" + name
	switch {
	case name == "" && r.Method == "GET":
		if !f.users[user] {
			reply(w, 500, nil) // zoals Proxmox: "no such user"
			return
		}
		var l []map[string]string
		for k := range f.tokens {
			if u, n, _ := strings.Cut(k, "!"); u == user {
				l = append(l, map[string]string{"tokenid": n})
			}
		}
		reply(w, 200, l)
	case r.Method == "DELETE":
		delete(f.tokens, id)
		reply(w, 200, nil)
	case r.Method == "POST":
		if _, ok := f.tokens[id]; ok {
			reply(w, 500, nil)
			return
		}
		f.seq++
		secret := "00000000-0000-4000-8000-00000000000" + string(rune('0'+f.seq))
		f.tokens[id] = secret
		f.privsep[id] = r.Form.Get("privsep")
		reply(w, 200, map[string]any{"full-tokenid": id, "value": secret})
	default:
		reply(w, 404, nil)
	}
}
