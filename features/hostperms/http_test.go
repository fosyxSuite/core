package hostperms

import (
	"context"
	"errors"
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

func do(h http.Handler, method, path, token, body string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	if token != "" {
		r.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, r)
	return rec
}

func TestHTTPRolesAndNothingExecutedForUserOrAnonymous(t *testing.T) {
	s := newScene(t, missingTemplate(), completeInfo())
	h, toks := newAPI(t, s)
	fix := fmt.Sprintf("/api/v1/hosts/%d/permissions/fix", s.hostID)
	get := fmt.Sprintf("/api/v1/hosts/%d/permissions", s.hostID)
	body := `{"wachtwoord":"` + sshPassword + `"}`
	for _, c := range []struct{ method, path, b string }{{"GET", get, ""}, {"POST", fix, body}} {
		if rec := do(h, c.method, c.path, "", c.b); rec.Code != 401 {
			t.Errorf("%s zonder token: %d", c.path, rec.Code)
		}
		if rec := do(h, c.method, c.path, toks["user"], c.b); rec.Code != 403 {
			t.Errorf("%s als user: %d", c.path, rec.Code)
		}
	}
	if len(s.ssh.Cmds) != 0 || s.perms.Calls != 0 {
		t.Errorf("er is toch iets uitgevoerd: ssh %d perms %d", len(s.ssh.Cmds), s.perms.Calls)
	}
}

func TestHTTPGetPermissionsAndUnknownHost(t *testing.T) {
	s := newScene(t, missingTemplate())
	h, toks := newAPI(t, s)
	rec := do(h, "GET", fmt.Sprintf("/api/v1/hosts/%d/permissions", s.hostID), toks["admin"], "")
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"ontbrekend":["Datastore.AllocateTemplate"]`) {
		t.Errorf("%d %s", rec.Code, rec.Body)
	}
	if rec := do(h, "GET", "/api/v1/hosts/77/permissions", toks["admin"], ""); rec.Code != 404 {
		t.Errorf("onbekende host: %d", rec.Code)
	}
}

func TestHTTPFixStatusCodesAndNoSecretInResponse(t *testing.T) {
	s := newScene(t, missingTemplate(), completeInfo())
	h, toks := newAPI(t, s)
	fix := fmt.Sprintf("/api/v1/hosts/%d/permissions/fix", s.hostID)
	for _, b := range []string{`{}`, `{"sleutel":"` + "-----BEGIN PRIVATE KEY-----" + `","wachtwoord":"x"}`} {
		if rec := do(h, "POST", fix, toks["admin"], b); rec.Code != 400 {
			t.Errorf("body %s: %d", b, rec.Code)
		}
	}
	if len(s.ssh.Cmds) != 0 {
		t.Fatal("SSH bij ongeldige invoer")
	}
	rec := do(h, "POST", fix, toks["admin"], `{"wachtwoord":"`+sshPassword+`"}`)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"compleet":true`) || strings.Contains(rec.Body.String(), sshPassword) {
		t.Errorf("succes: %d %s", rec.Code, rec.Body)
	}
}

func TestHTTPFixSSHFailureIs502WithCodeAndNoSecret(t *testing.T) {
	s := newScene(t, missingTemplate())
	s.ssh.Err = errors.New("auth failed " + sshPassword)
	h, toks := newAPI(t, s)
	rec := do(h, "POST", fmt.Sprintf("/api/v1/hosts/%d/permissions/fix", s.hostID), toks["admin"], `{"wachtwoord":"`+sshPassword+`"}`)
	if rec.Code != 502 || !strings.Contains(rec.Body.String(), "ssh_mislukt") || strings.Contains(rec.Body.String(), sshPassword) {
		t.Errorf("%d %s", rec.Code, rec.Body)
	}
	if s.leaks(sshPassword) {
		t.Error("wachtwoord in log")
	}
}
