package hosts

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync"
	"testing"
)

type tplCall struct{ Method, Path, Query, Form, Auth string }

// tplPVE is een nep-Proxmox voor de templatemethodes; ze neemt alle aanroepen op en kent alleen het token GOED.
type tplPVE struct {
	srv   *httptest.Server
	mu    sync.Mutex
	calls []tplCall
	fail  map[string]int // "METHOD /pad" -> HTTP-status
	nodes string
}

func newTplPVE(t *testing.T) *tplPVE {
	t.Helper()
	p := &tplPVE{fail: map[string]int{}, nodes: `{"data":[{"node":"pve"}]}`}
	p.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		path := strings.TrimPrefix(r.URL.Path, "/api2/json")
		p.mu.Lock()
		p.calls = append(p.calls, tplCall{r.Method, path, r.URL.RawQuery, string(body), r.Header.Get("Authorization")})
		code := p.fail[r.Method+" "+path]
		nodes := p.nodes
		p.mu.Unlock()
		if r.Header.Get("Authorization") != goodAuth {
			http.Error(w, "no", http.StatusUnauthorized)
			return
		}
		if code != 0 {
			http.Error(w, "nee", code)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		switch {
		case path == "/nodes":
			_, _ = w.Write([]byte(nodes))
		case r.Method == http.MethodPost && path == "/nodes/pve/aplinfo":
			_, _ = w.Write([]byte(`{"data":"UPID:pve:0002:download"}`))
		case path == "/nodes/pve/aplinfo":
			_, _ = w.Write([]byte(tplAplJSON))
		case path == "/nodes/pve/storage":
			_, _ = w.Write([]byte(tplStorageJSON))
		case path == "/nodes/pve/storage/local/content":
			_, _ = w.Write([]byte(tplContentJSON))
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(p.srv.Close)
	return p
}

func (p *tplPVE) Calls() []tplCall {
	p.mu.Lock()
	defer p.mu.Unlock()
	return append([]tplCall(nil), p.calls...)
}

func (p *tplPVE) failWith(method, path string, status int) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.fail[method+" "+path] = status
}

func (p *tplPVE) setNodes(js string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.nodes = js
}

func (p *tplPVE) last(t *testing.T) tplCall {
	t.Helper()
	cl := p.Calls()
	if len(cl) == 0 {
		t.Fatal("geen aanroepen")
	}
	return cl[len(cl)-1]
}

func TestProxmoxAppliancesReadsAplinfoOfFirstNode(t *testing.T) {
	p := newTplPVE(t)
	got, err := NewProxmoxAPI(false).Appliances(context.Background(), conn(p.srv, "GOED"))
	if err != nil || len(got) != 2 || got[0].Template != "debian-12-standard_12.7-1_amd64.tar.zst" || got[0].Size != 123456 {
		t.Fatalf("%+v %v", got, err)
	}
	if l := p.last(t); l.Method != "GET" || l.Path != "/nodes/pve/aplinfo" || l.Auth != goodAuth {
		t.Fatalf("%+v", l)
	}
}

func TestProxmoxTemplateStoragesAskForVztmpl(t *testing.T) {
	p := newTplPVE(t)
	got, err := NewProxmoxAPI(false).TemplateStorages(context.Background(), conn(p.srv, "GOED"))
	if err != nil || !reflect.DeepEqual(got, []string{"local"}) {
		t.Fatalf("%v %v", got, err)
	}
	if l := p.last(t); l.Method != "GET" || l.Path != "/nodes/pve/storage" || l.Query != "content=vztmpl" {
		t.Fatalf("%+v", l)
	}
}

func TestProxmoxStorageTemplatesUsesContentQueryAndFullVolIDs(t *testing.T) {
	p := newTplPVE(t)
	got, err := NewProxmoxAPI(false).StorageTemplates(context.Background(), conn(p.srv, "GOED"), "local")
	if err != nil || len(got) != 1 || !strings.HasPrefix(got[0], "local:vztmpl/") {
		t.Fatalf("%v %v", got, err)
	}
	if l := p.last(t); l.Method != "GET" || l.Path != "/nodes/pve/storage/local/content" || l.Query != "content=vztmpl" {
		t.Fatalf("%+v", l)
	}
}

func TestProxmoxDownloadTemplateSendsStorageAndTemplateAndReturnsUPID(t *testing.T) {
	p := newTplPVE(t)
	upid, err := NewProxmoxAPI(false).DownloadTemplate(context.Background(), conn(p.srv, "GOED"), "local", "debian-12-standard_12.7-1_amd64.tar.zst")
	if err != nil || upid != "UPID:pve:0002:download" {
		t.Fatalf("%q %v", upid, err)
	}
	l := p.last(t)
	if l.Method != "POST" || l.Path != "/nodes/pve/aplinfo" || l.Auth != goodAuth {
		t.Fatalf("%+v", l)
	}
	if !strings.Contains(l.Form, "storage=local") || !strings.Contains(l.Form, "template=debian-12-standard_12.7-1_amd64.tar.zst") {
		t.Fatalf("form %q", l.Form)
	}
}

// Overgenomen uit FosyxDBM ("no rights"): een 403 op de download is een tokenfout, zonder het geheim in de tekst.
func TestProxmoxDownloadWithoutRightsIsErrTokenInvalidWithoutSecret(t *testing.T) {
	p := newTplPVE(t)
	p.failWith("POST", "/nodes/pve/aplinfo", http.StatusForbidden)
	_, err := NewProxmoxAPI(false).DownloadTemplate(context.Background(), conn(p.srv, "GOED"), "local", "x.tar.zst")
	if !errors.Is(err, ErrTokenInvalid) || strings.Contains(err.Error(), "GOED") {
		t.Fatalf("%v", err)
	}
	if got := TemplateProxmoxError(err); !errors.Is(got, ErrTemplateRights) || !strings.Contains(got.Error(), TemplatePrivilege) {
		t.Fatalf("%v", got)
	}
}

func TestProxmoxTemplateCallsWithWrongTokenAreErrTokenInvalid(t *testing.T) {
	p := newTplPVE(t)
	_, err := NewProxmoxAPI(false).Appliances(context.Background(), conn(p.srv, "FOUT-GEHEIM"))
	if !errors.Is(err, ErrTokenInvalid) || strings.Contains(err.Error(), "FOUT-GEHEIM") {
		t.Fatalf("%v", err)
	}
}

func TestProxmoxTemplateCallsOtherStatusIsPlainErrorNotTokenError(t *testing.T) {
	p := newTplPVE(t)
	p.failWith("GET", "/nodes/pve/aplinfo", http.StatusInternalServerError)
	_, err := NewProxmoxAPI(false).Appliances(context.Background(), conn(p.srv, "GOED"))
	if err == nil || errors.Is(err, ErrTokenInvalid) || errors.Is(err, ErrHostUnreachable) || !strings.Contains(err.Error(), "500") {
		t.Fatalf("%v", err)
	}
	if got := TemplateProxmoxError(err); !errors.Is(got, ErrProxmoxFailed) {
		t.Fatalf("%v", got)
	}
}

func TestProxmoxTemplateCallsUnreachableAndNoNode(t *testing.T) {
	p := newTplPVE(t)
	p.setNodes(`{"data":[]}`)
	if _, err := NewProxmoxAPI(false).Appliances(context.Background(), conn(p.srv, "GOED")); !errors.Is(err, ErrHostUnreachable) {
		t.Fatalf("zonder node: %v", err)
	}
	c := conn(p.srv, "GEHEIM-X")
	p.srv.Close()
	_, err := NewProxmoxAPI(false).DownloadTemplate(context.Background(), c, "local", "x.tar.zst")
	// Herstel: een gesloten server is geen_verbinding (ErrNoConnection), niet meer de algemene host_onbereikbaar.
	if !errors.Is(err, ErrNoConnection) || strings.Contains(err.Error(), "GEHEIM-X") {
		t.Fatalf("gesloten server: %v", err)
	}
}
