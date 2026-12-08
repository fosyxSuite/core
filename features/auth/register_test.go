package auth

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"fosyx-platform/platform"
)

func storeMux(t *testing.T) *http.ServeMux {
	t.Helper()
	now := func() time.Time { return testNow }
	kv := platform.NewMemoryKV(now)
	deps := platform.Deps{Now: now, KV: kv, Auth: &platform.Auth{Secret: []byte("geheim"), Now: now, KV: kv}}
	mux := http.NewServeMux()
	RegisterWithStore(mux, deps, NewStore(deps))
	return mux
}

func TestRegisterWithStoreCoversEveryGeneratedRoute(t *testing.T) {
	mux := storeMux(t)
	for _, p := range Routes {
		parts := strings.SplitN(p, " ", 2)
		path := strings.ReplaceAll(parts[1], "{id}", "1")
		req := httptest.NewRequest(parts[0], path, nil)
		if _, got := mux.Handler(req); got != p {
			t.Errorf("route %q niet gekoppeld (kreeg %q)", p, got)
		}
	}
}

func TestUserRoutesWithoutTokenAre401Not405(t *testing.T) {
	mux := storeMux(t)
	for _, c := range [][2]string{{"POST", "/api/v1/users"}, {"GET", "/api/v1/users/1"}, {"GET", "/api/v1/users"}} {
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest(c[0], c[1], strings.NewReader("{}")))
		if rec.Code != 401 {
			t.Errorf("%s %s: %d", c[0], c[1], rec.Code)
		}
	}
}
