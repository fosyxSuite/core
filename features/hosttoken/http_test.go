package hosttoken

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"fosyx-platform/platform"
)

// De feature publiceert precies het token-setup-endpoint (POST, alleen admin via spec.yaml).
func TestRoutesBevatTokenSetup(t *testing.T) {
	found := false
	for _, p := range Routes {
		if p == "POST /api/v1/hosts/token-setup" {
			found = true
		}
	}
	if !found {
		t.Fatalf("route token-setup ontbreekt in Routes: %v", Routes)
	}
}

func TestTokenSetupUserIs403AndAnonymousIs401(t *testing.T) {
	now := func() time.Time { return t0 }
	kv := platform.NewMemoryKV(now)
	deps := platform.Deps{Now: now, KV: kv, Auth: &platform.Auth{Secret: []byte("geheim"), Now: now, KV: kv}}
	mux := http.NewServeMux()
	MountWith(mux, deps, Runtime{NewClient: func(ClientSpec) AdminClient { return nil }})
	userTok, err := platform.NewToken()
	if err != nil {
		t.Fatal(err)
	}
	if err := platform.SaveSession(context.Background(), kv, userTok, platform.Principal{ID: 2, Username: "ann", Role: "user"}, time.Hour); err != nil {
		t.Fatal(err)
	}
	body := `{"host_url":"https://pve.example:8006","admin_password":"x"}`
	for _, tok := range []string{"", userTok} {
		req := httptest.NewRequest(http.MethodPost, "/api/v1/hosts/token-setup", strings.NewReader(body))
		if tok != "" {
			req.Header.Set("Authorization", "Bearer "+tok)
		}
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		want := 401
		if tok != "" {
			want = 403
		}
		if rec.Code != want {
			t.Fatalf("token leeg=%v: %d %s", tok == "", rec.Code, rec.Body.String())
		}
	}
}
