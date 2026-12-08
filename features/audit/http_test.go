package audit

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"fosyx-platform/platform"
)

func newAuditAPI(t *testing.T) (http.Handler, map[string]string) {
	t.Helper()
	now := func() time.Time { return t0 }
	kv := platform.NewMemoryKV(now)
	deps := platform.Deps{Now: now, KV: kv, Auth: &platform.Auth{Secret: []byte("geheim"), Now: now, KV: kv}}
	mux := http.NewServeMux()
	Register(mux, deps)
	toks := map[string]string{}
	for name, p := range map[string]platform.Principal{
		"admin1": admin(1), "admin2": admin(2),
		"user": {ID: 9, Username: "ann", Role: "user", TenantID: 1},
	} {
		tok, _ := platform.NewToken()
		if err := platform.SaveSession(context.Background(), kv, tok, p, time.Hour); err != nil {
			t.Fatal(err)
		}
		toks[name] = tok
	}
	return WithRequestMeta(mux), toks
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

func TestHTTPCreateListAndTenantIsolation(t *testing.T) {
	h, tok := newAuditAPI(t)
	rec := do(h, "POST", "/api/v1/audit/events", tok["admin1"], `{"action":"document.read","entity":"document","entity_id":"42"}`)
	var e AuditEvent
	if rec.Code != 201 || json.Unmarshal(rec.Body.Bytes(), &e) != nil || !IsUUID(e.ID) || e.Actor != "7" || e.OccurredAt.IsZero() {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	if rec := do(h, "POST", "/api/v1/audit/events", tok["admin1"], `{"entity":"document"}`); rec.Code != 400 || !strings.Contains(rec.Body.String(), "action") {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	rec = do(h, "GET", "/api/v1/audit/events?entity=document&limit=10", tok["admin1"], "")
	var p EventPage
	if rec.Code != 200 || json.Unmarshal(rec.Body.Bytes(), &p) != nil || len(p.Items) != 1 || strings.Contains(rec.Body.String(), "total") {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	rec = do(h, "GET", "/api/v1/audit/events", tok["admin2"], "")
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"items":[]`) {
		t.Fatalf("tenant B ziet data: %d %s", rec.Code, rec.Body)
	}
}

func TestHTTPCursorAndBadFrom(t *testing.T) {
	h, tok := newAuditAPI(t)
	for i := 0; i < 3; i++ {
		do(h, "POST", "/api/v1/audit/events", tok["admin1"], `{"action":"a"}`)
	}
	var p1, p2 EventPage
	_ = json.Unmarshal(do(h, "GET", "/api/v1/audit/events?limit=2", tok["admin1"], "").Body.Bytes(), &p1)
	if len(p1.Items) != 2 || p1.Next == "" {
		t.Fatalf("%+v", p1)
	}
	_ = json.Unmarshal(do(h, "GET", "/api/v1/audit/events?limit=2&after="+p1.Next, tok["admin1"], "").Body.Bytes(), &p2)
	if len(p2.Items) != 1 || p2.Items[0].ID >= p1.Next || p2.Next != "" {
		t.Fatalf("%+v", p2)
	}
	if rec := do(h, "GET", "/api/v1/audit/events?from=onzin", tok["admin1"], ""); rec.Code != 400 || !strings.Contains(rec.Body.String(), "from") {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
}

func TestHTTPChangeIs405UserIs403AnonymousIs401(t *testing.T) {
	h, tok := newAuditAPI(t)
	for _, m := range []string{"PUT", "PATCH", "DELETE"} {
		if rec := do(h, m, "/api/v1/audit/events/abc", tok["admin1"], `{}`); rec.Code != 405 {
			t.Errorf("%s: %d", m, rec.Code)
		}
	}
	if rec := do(h, "GET", "/api/v1/audit/events", tok["user"], ""); rec.Code != 403 {
		t.Errorf("user: %d", rec.Code)
	}
	if rec := do(h, "POST", "/api/v1/audit/events", tok["user"], `{"action":"a"}`); rec.Code != 403 {
		t.Errorf("user post: %d", rec.Code)
	}
	if rec := do(h, "GET", "/api/v1/audit/events", "", ""); rec.Code != 401 {
		t.Errorf("anoniem: %d", rec.Code)
	}
}
