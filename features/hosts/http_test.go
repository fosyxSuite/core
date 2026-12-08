package hosts

import (
	"bytes"
	"context"
	"encoding/json"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"fosyx-platform/platform"
)

func newHostsAPI(t *testing.T, fake *FakeAdapter) (http.Handler, map[string]string) {
	t.Helper()
	return newHostsAPIWith(t, Runtime{Adapter: fake, Key: testKey})
}

func newHostsAPIWith(t *testing.T, rt Runtime) (http.Handler, map[string]string) {
	t.Helper()
	now := func() time.Time { return t0 }
	kv := platform.NewMemoryKV(now)
	deps := platform.Deps{Now: now, KV: kv, Auth: &platform.Auth{Secret: []byte("geheim"), Now: now, KV: kv}}
	mux := http.NewServeMux()
	MountWith(mux, deps, rt)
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

func call(h http.Handler, method, path, token, body string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	if token != "" {
		r.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, r)
	return rec
}

const goodBody = `{"naam":"pve1","adres":"pve.local","token_id":"root@pam!core","token_secret":"S3CR3T-TOKEN-WAARDE"}`

func decode(t *testing.T, rec *httptest.ResponseRecorder) map[string]any {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &m); err != nil {
		t.Fatalf("%v: %s", err, rec.Body)
	}
	return m
}

func TestHTTPCreateGivesCreatedWithoutSecretAndNoSecretInLogs(t *testing.T) {
	var logs bytes.Buffer
	// Herstel: zet de oorspronkelijke logger terug na deze test.
	previousOutput := log.Writer()
	log.SetOutput(&logs)
	t.Cleanup(func() { log.SetOutput(previousOutput) })
	h, tok := newHostsAPI(t, &FakeAdapter{Snap: SampleSnapshot()})
	rec := call(h, "POST", "/api/v1/hosts", tok["admin"], goodBody)
	if rec.Code != 201 {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	m := decode(t, rec)
	if m["status"] != "online" || m["naam"] != "pve1" || m["id"] == nil || m["adres"] == nil || m["capaciteit"] == nil {
		t.Fatalf("%v", m)
	}
	for _, p := range []string{"/api/v1/hosts", "/api/v1/hosts/1", "/api/v1/hosts/1/containers", "/api/v1/hosts/overview", "/api/v1/hosts/1/history"} {
		r := call(h, "GET", p, tok["admin"], "")
		if r.Code != 200 || strings.Contains(r.Body.String(), "S3CR3T") || strings.Contains(r.Body.String(), "token_secret") {
			t.Fatalf("%s: %d %s", p, r.Code, r.Body)
		}
	}
	if strings.Contains(rec.Body.String(), "S3CR3T") || strings.Contains(logs.String(), "S3CR3T") {
		t.Fatal("token zichtbaar")
	}
}

func TestHTTPInvalidTokenIs422WithCode(t *testing.T) {
	h, tok := newHostsAPI(t, &FakeAdapter{CheckE: ErrTokenInvalid})
	rec := call(h, "POST", "/api/v1/hosts", tok["admin"], goodBody)
	m := decode(t, rec)
	if rec.Code != 422 || m["code"] != "token_ongeldig" || !strings.Contains(m["error"].(string), "token") || strings.Contains(rec.Body.String(), "S3CR3T") {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	if l := call(h, "GET", "/api/v1/hosts", tok["admin"], ""); strings.TrimSpace(l.Body.String()) != "[]" {
		t.Fatalf("niet opgeslagen verwacht: %s", l.Body)
	}
}

func TestHTTPUnreachableIs502WithCode(t *testing.T) {
	h, tok := newHostsAPI(t, &FakeAdapter{CheckE: ErrHostUnreachable})
	rec := call(h, "POST", "/api/v1/hosts", tok["admin"], goodBody)
	if rec.Code != 502 || decode(t, rec)["code"] != "host_onbereikbaar" {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
}

func TestHTTPEmptyFieldsIs400WithFieldMap(t *testing.T) {
	h, tok := newHostsAPI(t, &FakeAdapter{})
	rec := call(h, "POST", "/api/v1/hosts", tok["admin"], `{"naam":"","adres":"x y","token_id":"","token_secret":""}`)
	m := decode(t, rec)
	f, _ := m["fields"].(map[string]any)
	if rec.Code != 400 || len(f) != 4 || f["adres"] == nil || f["naam"] == nil {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
}

func TestHTTPSecondHostIsCreatedAndDuplicateNameIs400(t *testing.T) {
	h, tok := newHostsAPI(t, &FakeAdapter{Snap: SampleSnapshot()})
	call(h, "POST", "/api/v1/hosts", tok["admin"], goodBody)
	second := strings.Replace(goodBody, `"pve1"`, `"pve2"`, 1)
	if rec := call(h, "POST", "/api/v1/hosts", tok["admin"], second); rec.Code != 201 {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	rec := call(h, "POST", "/api/v1/hosts", tok["admin"], strings.Replace(goodBody, `"pve1"`, `"PVE2"`, 1))
	f, _ := decode(t, rec)["fields"].(map[string]any)
	if rec.Code != 400 || f["naam"] == nil {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	if strings.Contains(rec.Body.String(), "max_een_host") {
		t.Fatal("max_een_host bestaat niet meer")
	}
}

func TestHTTPUnknownNodeIs400WithNodeField(t *testing.T) {
	h, tok := newHostsAPI(t, &FakeAdapter{Snap: SampleSnapshot()})
	body := strings.Replace(goodBody, `"naam"`, `"node":"nergens","naam"`, 1)
	rec := call(h, "POST", "/api/v1/hosts", tok["admin"], body)
	f, _ := decode(t, rec)["fields"].(map[string]any)
	if rec.Code != 400 || f["node"] == nil {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
}

func TestHTTPDeleteInUseIs409WithCodeAndApps(t *testing.T) {
	fake := &FakeAdapter{Snap: SampleSnapshot()}
	h, tok := newHostsAPIWith(t, Runtime{Adapter: fake, Key: testKey, InUse: func(context.Context, int64) ([]string, error) {
		return []string{"module fosyx-log"}, nil
	}})
	call(h, "POST", "/api/v1/hosts", tok["admin"], goodBody)
	rec := call(h, "DELETE", "/api/v1/hosts/1", tok["admin"], "")
	m := decode(t, rec)
	if rec.Code != 409 || m["code"] != "host_in_gebruik" || !strings.Contains(m["error"].(string), "module fosyx-log") {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	if r := call(h, "GET", "/api/v1/hosts/1", tok["admin"], ""); r.Code != 200 {
		t.Fatalf("host moet blijven: %d", r.Code)
	}
}

func TestHTTPDetailOfflineAndDeleteAndEmptyContainers(t *testing.T) {
	fake := &FakeAdapter{Snap: SampleSnapshot()}
	h, tok := newHostsAPI(t, fake)
	call(h, "POST", "/api/v1/hosts", tok["admin"], goodBody)
	fake.CapE = ErrHostUnreachable
	m := decode(t, call(h, "GET", "/api/v1/hosts/1", tok["admin"], ""))
	if m["status"] != "offline" || m["laatst_gezien"] == nil || m["cpu"] == nil {
		t.Fatalf("%v", m)
	}
	// Herstel: simuleer een fout van Containers voor het verwacht 502-antwoord.
	fake.ContE = ErrHostUnreachable
	rec := call(h, "GET", "/api/v1/hosts/1/containers", tok["admin"], "")
	if rec.Code != 502 {
		t.Fatalf("%d", rec.Code)
	}
	fake.ContE = nil
	fake.CapE = nil
	if rec = call(h, "GET", "/api/v1/hosts/1/containers", tok["admin"], ""); rec.Code != 200 || strings.TrimSpace(rec.Body.String()) != "[]" {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	if rec = call(h, "DELETE", "/api/v1/hosts/1", tok["admin"], ""); rec.Code != 204 {
		t.Fatalf("%d", rec.Code)
	}
	if rec = call(h, "GET", "/api/v1/hosts/1", tok["admin"], ""); rec.Code != 404 {
		t.Fatalf("%d", rec.Code)
	}
	if rec = call(h, "DELETE", "/api/v1/hosts/1", tok["admin"], ""); rec.Code != 404 {
		t.Fatalf("onbekend id: %d", rec.Code)
	}
}

func TestHTTPOfflineHostInOverviewIsNot5xx(t *testing.T) {
	fake := &FakeAdapter{Snap: SampleSnapshot()}
	h, tok := newHostsAPI(t, fake)
	call(h, "POST", "/api/v1/hosts", tok["admin"], goodBody)
	fake.CapE = ErrHostUnreachable
	for _, p := range []string{"/api/v1/hosts/overview", "/api/v1/hosts/1/history"} {
		if rec := call(h, "GET", p, tok["admin"], ""); rec.Code != 200 || !strings.Contains(rec.Body.String(), `"offline"`) {
			t.Fatalf("%s: %d %s", p, rec.Code, rec.Body)
		}
	}
}

func TestHTTPUserIs403AndAnonymousIs401(t *testing.T) {
	h, tok := newHostsAPI(t, &FakeAdapter{Snap: SampleSnapshot()})
	for _, c := range [][2]string{{"POST", "/api/v1/hosts"}, {"POST", "/api/v1/hosts/check"}, {"GET", "/api/v1/hosts"}, {"GET", "/api/v1/hosts/overview"},
		{"GET", "/api/v1/hosts/1"}, {"GET", "/api/v1/hosts/1/history"}, {"DELETE", "/api/v1/hosts/1"}, {"GET", "/api/v1/hosts/1/containers"}} {
		if rec := call(h, c[0], c[1], tok["user"], goodBody); rec.Code != 403 {
			t.Errorf("user %v: %d", c, rec.Code)
		}
		if rec := call(h, c[0], c[1], "", goodBody); rec.Code != 401 {
			t.Errorf("anoniem %v: %d", c, rec.Code)
		}
	}
}
