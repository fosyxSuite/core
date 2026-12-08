package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"fosyx-platform/platform"
)

func monitoringDeps() platform.Deps {
	now := time.Now
	return platform.Deps{Now: now, Events: platform.NewBroker(4), KV: platform.NewMemoryKV(now)}
}

func monGet(h http.Handler, path string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", path, nil))
	return rec
}

func TestMonitoringRoutesArePublicAndOutsideTheApp(t *testing.T) {
	t.Setenv("FOSYXID_ISSUER", "")
	h := buildHandler(monitoringDeps(), http.NewServeMux())
	if rec := monGet(h, "/healthz"); rec.Code != 200 {
		t.Fatalf("healthz: %d", rec.Code)
	}
	if rec := monGet(h, "/readyz"); rec.Code != 200 || !strings.Contains(rec.Body.String(), `"redis":"ok"`) {
		t.Fatalf("readyz: %d %s", rec.Code, rec.Body.String())
	}
	if rec := monGet(h, "/api/v1/status"); rec.Code != 200 || !strings.Contains(rec.Body.String(), `"components"`) {
		t.Fatalf("status: %d %s", rec.Code, rec.Body.String())
	}
}

func TestMetricsHasRequestsEditionNodesAndOutbox(t *testing.T) {
	t.Setenv("FOSYXID_ISSUER", "")
	h := buildHandler(monitoringDeps(), http.NewServeMux())
	monGet(h, "/healthz")
	body := monGet(h, "/metrics").Body.String()
	for _, want := range []string{
		"http_requests_total",
		`fosyx_edition_info{edition="CE"} 1`,
		`fosyx_edition_info{edition="EE"} 0`,
		"fosyx_nodes_max 1",
		`fosyx_outbox_items{state="pending"} 0`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("mist %q in:\n%s", want, body)
		}
	}
}

func TestMonitoringIsNotRateLimited(t *testing.T) {
	t.Setenv("FOSYXID_ISSUER", "")
	t.Setenv("RATE_LIMIT_PER_MINUTE", "1")
	h := buildHandler(monitoringDeps(), http.NewServeMux())
	for i := 0; i < 5; i++ {
		if rec := monGet(h, "/healthz"); rec.Code != 200 {
			t.Fatalf("verzoek %d: %d", i, rec.Code)
		}
	}
}

func TestRateLimitRejectionsAreCounted(t *testing.T) {
	t.Setenv("FOSYXID_ISSUER", "")
	t.Setenv("RATE_LIMIT_PER_MINUTE", "1")
	h := buildHandler(monitoringDeps(), http.NewServeMux())
	monGet(h, "/api/v1/zomaar")
	if rec := monGet(h, "/api/v1/zomaar"); rec.Code != 429 {
		t.Fatalf("tweede verzoek: %d", rec.Code)
	}
	if body := monGet(h, "/metrics").Body.String(); !strings.Contains(body, `fosyx_ratelimit_rejections_total{scope="default"} 1`) {
		t.Fatalf("weigering niet geteld:\n%s", body)
	}
}
