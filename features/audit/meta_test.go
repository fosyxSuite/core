package audit

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"fosyx-platform/platform"
)

func TestActorOfAndTenantOf(t *testing.T) {
	if ActorOf(platform.Principal{ID: 7, Username: "boss"}) != "7" ||
		ActorOf(platform.Principal{Username: "boss"}) != "boss" || ActorOf(platform.Principal{}) != "system" {
		t.Fatal("actor")
	}
	who := platform.Principal{TenantID: 3}
	if TenantOf(context.Background(), who) != "3" {
		t.Fatal("tenant uit principal")
	}
	ctx := platform.WithTenant(context.Background(), platform.TenantContext{ID: 9})
	if TenantOf(ctx, who) != "9" {
		t.Fatal("tenant uit context")
	}
}

func TestWithRequestMetaStoresRequestIDAndIP(t *testing.T) {
	var id, ip string
	h := WithRequestMeta(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { id, ip = MetaFrom(r.Context()) }))
	r := httptest.NewRequest("GET", "/", nil)
	r.RemoteAddr = "10.1.2.3:5555"
	rec := httptest.NewRecorder()
	rec.Header().Set(platform.RequestIDHeader, "req-1")
	h.ServeHTTP(rec, r)
	if id != "req-1" || ip != "10.1.2.3" {
		t.Fatalf("%q %q", id, ip)
	}
	r.Header.Set("X-Forwarded-For", "203.0.113.5, 10.0.0.1")
	h.ServeHTTP(rec, r)
	if ip != "203.0.113.5" {
		t.Fatalf("xff: %q", ip)
	}
}
