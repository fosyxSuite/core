package platform

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func testHandler() http.Handler {
	mux := http.NewServeMux()
	RegisterRoot(mux)
	return Wrap(mux)
}

func do(t *testing.T, method, path string) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	testHandler().ServeHTTP(rec, httptest.NewRequest(method, path, nil))
	return rec
}

func decode(t *testing.T, rec *httptest.ResponseRecorder) map[string]any {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &m); err != nil {
		t.Fatalf("geen JSON: %q (%v)", rec.Body.String(), err)
	}
	return m
}

func TestRoot(t *testing.T) {
	rec := do(t, "GET", "/")
	m := decode(t, rec)
	if rec.Code != 200 || m["name"] != "Fosyx Platform" || m["openapi"] != "/openapi.json" || m["version"] == "" {
		t.Fatalf("root: %d %v", rec.Code, m)
	}
}

func TestHealth(t *testing.T) {
	rec := do(t, "GET", "/health")
	m := decode(t, rec)
	if rec.Code != 200 || m["status"] != "ok" || len(m) != 1 {
		t.Fatalf("health: %d %v", rec.Code, m)
	}
}

func TestOpenAPIValidAndHasHealth(t *testing.T) {
	rec := do(t, "GET", "/openapi.json")
	m := decode(t, rec)
	if rec.Code != 200 || !strings.HasPrefix(m["openapi"].(string), "3.1") || m["info"] == nil {
		t.Fatalf("openapi: %d", rec.Code)
	}
	paths, ok := m["paths"].(map[string]any)
	if !ok || paths["/health"] == nil {
		t.Fatal("/health ontbreekt in paths")
	}
}

func TestUnknownPathIsJSON404(t *testing.T) {
	rec := do(t, "GET", "/bestaat-niet")
	m := decode(t, rec)
	if rec.Code != 404 || m["error"] == "" {
		t.Fatalf("404: %d %v", rec.Code, m)
	}
}

func TestWrongMethodIsJSON405(t *testing.T) {
	rec := do(t, "POST", "/")
	m := decode(t, rec)
	if rec.Code != 405 || m["error"] == "" || rec.Header().Get("Allow") == "" {
		t.Fatalf("405: %d %v allow=%q", rec.Code, m, rec.Header().Get("Allow"))
	}
	if !strings.HasPrefix(rec.Header().Get("Content-Type"), "application/json") {
		t.Fatal("geen JSON content-type")
	}
}

func TestRequestID(t *testing.T) {
	if do(t, "GET", "/health").Header().Get(RequestIDHeader) == "" {
		t.Fatal("request-ID ontbreekt")
	}
	req := httptest.NewRequest("GET", "/health", nil)
	req.Header.Set(RequestIDHeader, "abc")
	rec := httptest.NewRecorder()
	testHandler().ServeHTTP(rec, req)
	if rec.Header().Get(RequestIDHeader) != "abc" {
		t.Fatal("meegegeven request-ID niet behouden")
	}
}

func TestValidationErrorPerField(t *testing.T) {
	rec := httptest.NewRecorder()
	WriteValidationError(rec, httptest.NewRequest("POST", "/x", nil), map[string]string{"email": "required"})
	var b ErrorBody
	_ = json.Unmarshal(rec.Body.Bytes(), &b)
	if rec.Code != 400 || b.Fields["email"] != "required" || b.Error == "" {
		t.Fatalf("validatie: %d %+v", rec.Code, b)
	}
}

func TestConfigRedisURL(t *testing.T) {
	t.Setenv("REDIS_URL", "redis://127.0.0.1:6379")
	t.Setenv("PORT", "")
	c := LoadConfig()
	if c.RedisURL != "redis://127.0.0.1:6379" || c.Port != "8080" {
		t.Fatalf("config: %+v", c)
	}
}
