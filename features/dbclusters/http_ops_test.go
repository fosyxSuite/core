package dbclusters

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func send(h http.Handler, method, path, token, body string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	if token != "" {
		r.Header.Set("Authorization", "Bearer "+token)
	}
	if body != "" {
		r.Header.Set("Content-Type", "application/json")
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, r)
	return rec
}

func TestLifecycleAndProvisionRoutesAreAdminOnly(t *testing.T) {
	h, tok := newAPI(t)
	routes := []struct{ method, path, body string }{
		{"POST", "/api/v1/databases/clusters/1/start", ""},
		{"POST", "/api/v1/databases/clusters/1/stop", ""},
		{"DELETE", "/api/v1/databases/clusters/1", ""},
		{"POST", "/api/v1/databases/clusters/1/nodes/1/start", ""},
		{"POST", "/api/v1/databases/clusters/1/nodes/1/stop", ""},
		{"POST", "/api/v1/databases/clusters/1/databases", `{"database":"crm","user":"crm_app"}`},
	}
	for _, r := range routes {
		if rec := send(h, r.method, r.path, "", r.body); rec.Code != 401 {
			t.Errorf("%s %s anoniem: %d", r.method, r.path, rec.Code)
		}
		if rec := send(h, r.method, r.path, tok["user"], r.body); rec.Code != 403 {
			t.Errorf("%s %s user: %d", r.method, r.path, rec.Code)
		}
		if rec := send(h, r.method, r.path, tok["admin"], r.body); rec.Code != 404 {
			t.Errorf("%s %s admin onbekend cluster: %d %s", r.method, r.path, rec.Code, rec.Body)
		}
	}
}
