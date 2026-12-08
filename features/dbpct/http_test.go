package dbpct

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"fosyx-platform/platform"
)

func newAPI(t *testing.T, s *scene) (http.Handler, map[string]string) {
	t.Helper()
	now := func() time.Time { return t0 }
	kv := platform.NewMemoryKV(now)
	deps := platform.Deps{Now: now, KV: kv, Auth: &platform.Auth{Secret: []byte("geheim"), Now: now, KV: kv}}
	mux := http.NewServeMux()
	MountWith(mux, deps, s.rt)
	toks := map[string]string{}
	for name, p := range map[string]platform.Principal{
		"admin": {ID: 1, Username: "root", Role: "admin"},
		"user":  {ID: 2, Username: "ann", Role: "user"},
	} {
		tok, _ := platform.NewToken()
		if err := platform.SaveSession(context.Background(), kv, tok, p, time.Hour); err != nil {
			t.Fatal(err)
		}
		toks[name] = tok
	}
	return mux, toks
}

func doExec(h http.Handler, hostID int64, vmid, token, body string) *httptest.ResponseRecorder {
	path := fmt.Sprintf("/api/v1/hosts/%d/containers/%s/exec", hostID, vmid)
	r := httptest.NewRequest("POST", path, strings.NewReader(body))
	if token != "" {
		r.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, r)
	return rec
}

const okBody = `{"program":"mkdir","args":["-p","/opt/yb"]}`

func TestHTTPExecAdminGets200WithExitCodeAndOutput(t *testing.T) {
	s := newScene(t)
	h, tok := newAPI(t, s)
	rec := doExec(h, s.hostID, "101", tok["admin"], okBody)
	var m map[string]any
	if rec.Code != 200 || json.Unmarshal(rec.Body.Bytes(), &m) != nil || m["exit_code"] != float64(0) || m["output"] != "ok\n" {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	if len(s.runner.Calls) != 1 {
		t.Fatalf("%+v", s.runner.Calls)
	}
}

func TestHTTPExecRefusedCommandsAre400AndRunNothing(t *testing.T) {
	bodies := []string{
		`{"program":"rm","args":["-rf","/"]}`,
		`{"program":"sh","args":["-c","id"]}`,
		`{"program":"tar","args":["--to-command=id"]}`,
		`{"program":"cat","args":["a;b"]}`,
		`{"program":"cat","args":["$(id)"]}`,
		`{"program":"cat","args":["a\nb"]}`,
		`{}`,
	}
	for _, b := range bodies {
		s := newScene(t)
		h, tok := newAPI(t, s)
		if rec := doExec(h, s.hostID, "101", tok["admin"], b); rec.Code != 400 {
			t.Errorf("%s: %d %s", b, rec.Code, rec.Body)
		}
		if len(s.runner.Calls) != 0 || s.pve.Calls != 0 {
			t.Errorf("%s: toch uitgevoerd", b)
		}
	}
}

func TestHTTPExecVMIDHostAndProxmoxErrors(t *testing.T) {
	s := newScene(t)
	h, tok := newAPI(t, s)
	for _, vmid := range []string{"abc", "0", "-5", "1.5"} {
		if rec := doExec(h, s.hostID, vmid, tok["admin"], okBody); rec.Code != 400 {
			t.Errorf("vmid %q: %d", vmid, rec.Code)
		}
	}
	if rec := doExec(h, 99, "101", tok["admin"], okBody); rec.Code != 404 {
		t.Errorf("onbekende host: %d", rec.Code)
	}
	s.pve.CheckE = context.DeadlineExceeded
	if rec := doExec(h, s.hostID, "101", tok["admin"], okBody); rec.Code != 502 {
		t.Errorf("onbereikbaar: %d", rec.Code)
	}
	if len(s.runner.Calls) != 0 {
		t.Errorf("toch uitgevoerd: %+v", s.runner.Calls)
	}
}

func TestHTTPExecUserIs403AndAnonymousIs401(t *testing.T) {
	s := newScene(t)
	h, tok := newAPI(t, s)
	if rec := doExec(h, s.hostID, "101", tok["user"], okBody); rec.Code != 403 {
		t.Errorf("user: %d", rec.Code)
	}
	for _, bad := range []string{"", "ongeldig"} {
		if rec := doExec(h, s.hostID, "101", bad, okBody); rec.Code != 401 {
			t.Errorf("token %q: %d", bad, rec.Code)
		}
	}
	if len(s.runner.Calls) != 0 {
		t.Error("uitgevoerd zonder rechten")
	}
}

func TestHTTPExecResponseNeverContainsTheToken(t *testing.T) {
	s := newScene(t)
	s.runner.Out = "x " + tokenSecret
	h, tok := newAPI(t, s)
	rec := doExec(h, s.hostID, "101", tok["admin"], okBody)
	if rec.Code != 200 || strings.Contains(rec.Body.String(), tokenSecret) {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
}
