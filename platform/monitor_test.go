package platform

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

type fakePinger struct{ err error }

func (f fakePinger) Ping(context.Context) error { return f.err }

// stepClock geeft elke aanroep 50 ms later dan de vorige (vaste duur per verzoek).
func stepClock() func() time.Time {
	t := time.Unix(0, 0)
	return func() time.Time {
		r := t
		t = t.Add(50 * time.Millisecond)
		return r
	}
}

func testMonitor(p Pinger) http.Handler {
	m := NewMonitor(p, func() bool { return true }, stepClock())
	mux := http.NewServeMux()
	m.Register(mux)
	mux.HandleFunc("GET /api/v1/users", func(w http.ResponseWriter, r *http.Request) { WriteJSON(w, 200, []int{}) })
	mux.HandleFunc("POST /api/v1/audit/events", func(w http.ResponseWriter, r *http.Request) { WriteJSON(w, 201, map[string]string{}) })
	mux.HandleFunc("POST /api/v1/auth/login", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Retry-After", "30")
		WriteError(w, 429, "too many requests")
	})
	return m.Middleware(mux)
}

func get(h http.Handler, method, path string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(method, path, nil))
	return rec
}

func TestHealthzIsOK(t *testing.T) {
	rec := get(testMonitor(fakePinger{}), "GET", "/healthz")
	if rec.Code != 200 || strings.TrimSpace(rec.Body.String()) != `{"status":"ok"}` {
		t.Fatalf("healthz: %d %q", rec.Code, rec.Body.String())
	}
}

func TestReadyzOKWithReachableRedis(t *testing.T) {
	m := decode(t, get(testMonitor(fakePinger{}), "GET", "/readyz"))
	if m["status"] != "ok" || m["redis"] != "ok" || m["bus"] != "ok" {
		t.Fatalf("readyz: %v", m)
	}
}

func TestReadyzIs503WhenRedisFails(t *testing.T) {
	rec := get(testMonitor(fakePinger{err: errors.New("boom")}), "GET", "/readyz")
	m := decode(t, rec)
	if rec.Code != 503 || m["redis"] != "down" || m["status"] != "down" {
		t.Fatalf("readyz: %d %v", rec.Code, m)
	}
}

func TestReadyzWithoutRedisIs503(t *testing.T) {
	if rec := get(testMonitor(nil), "GET", "/readyz"); rec.Code != 503 {
		t.Fatalf("zonder redis: %d", rec.Code)
	}
}

func TestStatusHasComponentsVersionAndNoSecrets(t *testing.T) {
	h := testMonitor(fakePinger{err: errors.New("dial redis://secret@10.0.0.1:6379")})
	rec := get(h, "GET", "/api/v1/status")
	body := rec.Body.String()
	m := decode(t, rec)
	comps, _ := m["components"].(map[string]any)
	if rec.Code != 200 || m["version"] != Version || comps["api"] != "ok" || comps["redis"] != "down" || comps["bus"] != "ok" {
		t.Fatalf("status: %d %s", rec.Code, body)
	}
	for _, bad := range []string{"secret", "10.0.0.1", "redis://", "dial"} {
		if strings.Contains(body, bad) {
			t.Errorf("status lekt %q: %s", bad, body)
		}
	}
	if m["status"] != "degraded" {
		t.Errorf("status = %v, wil degraded", m["status"])
	}
}

func TestMetricsCountsThreeRequestsOfARoute(t *testing.T) {
	h := testMonitor(fakePinger{})
	for i := 0; i < 3; i++ {
		req := httptest.NewRequest("GET", "/api/v1/users", nil)
		req.Header.Set("Authorization", "Bearer abc")
		h.ServeHTTP(httptest.NewRecorder(), req)
	}
	rec := get(h, "GET", "/metrics")
	body := rec.Body.String()
	if rec.Code != 200 || !strings.HasPrefix(rec.Header().Get("Content-Type"), "text/plain") {
		t.Fatalf("metrics: %d %q", rec.Code, rec.Header().Get("Content-Type"))
	}
	for _, want := range []string{
		`http_requests_total{method="GET",route="/api/v1/users",status="200"} 3`,
		`http_request_duration_seconds_count{method="GET",route="/api/v1/users"} 3`,
		`http_request_duration_seconds_sum{method="GET",route="/api/v1/users"} 0.15`,
		"# TYPE http_requests_total counter",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("mist %q in:\n%s", want, body)
		}
	}
}

func TestMetricsCountsRateLimitRejectionsAndAuditWrites(t *testing.T) {
	h := testMonitor(fakePinger{})
	get(h, "POST", "/api/v1/auth/login")
	get(h, "POST", "/api/v1/audit/events")
	body := get(h, "GET", "/metrics").Body.String()
	for _, want := range []string{
		`fosyx_ratelimit_rejections_total{scope="login"} 1`,
		"fosyx_audit_writes_total 1",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("mist %q in:\n%s", want, body)
		}
	}
}

func TestMetricsUnknownPathsShareOneRoute(t *testing.T) {
	h := testMonitor(fakePinger{})
	get(h, "GET", "/zomaar1")
	get(h, "GET", "/zomaar2")
	body := get(h, "GET", "/metrics").Body.String()
	if !strings.Contains(body, `http_requests_total{method="GET",route="unmatched",status="404"} 2`) {
		t.Fatalf("unmatched:\n%s", body)
	}
}

func TestMetricsRunsCollectorsBeforeRender(t *testing.T) {
	m := NewMonitor(fakePinger{}, func() bool { return true }, nil)
	m.Collectors = append(m.Collectors, func(_ context.Context, r *Registry) {
		r.SetGauge(MetricEdition, Labels{"edition": "CE"}, 1)
	})
	mux := http.NewServeMux()
	m.Register(mux)
	if body := get(mux, "GET", "/metrics").Body.String(); !strings.Contains(body, `fosyx_edition_info{edition="CE"} 1`) {
		t.Fatalf("collector niet gedraaid:\n%s", body)
	}
}

func TestOpenAPIListsMonitoringPaths(t *testing.T) {
	m := decode(t, do(t, "GET", "/openapi.json"))
	paths, _ := m["paths"].(map[string]any)
	for _, p := range []string{"/healthz", "/readyz", "/metrics", "/api/v1/status", "/health"} {
		if paths[p] == nil {
			t.Errorf("%s ontbreekt in OpenAPI", p)
		}
	}
}
