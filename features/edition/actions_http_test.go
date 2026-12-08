package edition

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"fosyx-platform/features/license"
	"fosyx-platform/platform"
)

func editionHTTP(t *testing.T, mode string) *http.ServeMux {
	t.Helper()
	t.Setenv("TEST_MODE", mode)
	t.Setenv("APP_ENV", "")
	t.Setenv("LICENSE_KEY", "")
	t.Setenv("LICENSE_PRIVATE_KEY", "")
	t.Setenv("NODE_ID", "edition-http-test")
	pub, _ := testKeys(t)
	pem, err := license.MarshalPublicKeyPEM(pub)
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("LICENSE_PUBLIC_KEY", string(pem))

	env := NewTestEnv(t0)
	kv := platform.NewMemoryKV(env.Now)
	deps := platform.Deps{
		Now: env.Now, Events: env.Events, KV: kv,
		Auth: &platform.Auth{Now: env.Now, KV: kv},
	}
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(func() {
		cancel()
		SetRuntime(nil)
	})
	Start(ctx, deps)
	for _, role := range []string{"admin", "user"} {
		who := platform.Principal{ID: 1, Username: "edition-http-" + role, Role: role}
		if err := platform.SaveSession(ctx, kv, "edition-token-"+role, who, time.Hour); err != nil {
			t.Fatal(err)
		}
	}
	mux := http.NewServeMux()
	Register(mux, deps)
	return mux
}

func editionRequest(mux http.Handler, method, path, role, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Authorization", "Bearer edition-token-"+role)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	return rec
}

func readEditionHTTP(t *testing.T, rec *httptest.ResponseRecorder) EditionView {
	t.Helper()
	if rec.Code != http.StatusOK {
		t.Fatalf("HTTP %d: %s", rec.Code, rec.Body.String())
	}
	var view EditionView
	if err := json.Unmarshal(rec.Body.Bytes(), &view); err != nil {
		t.Fatal(err)
	}
	return view
}

func requireEditionCE(t *testing.T, mux http.Handler) {
	t.Helper()
	rec := editionRequest(mux, http.MethodGet, "/api/v1/edition", "admin", "")
	if rec.Code != http.StatusOK || strings.TrimSpace(rec.Body.String()) != `{"edition":"CE","cluster_mode":false}` {
		t.Fatalf("GET edition: HTTP %d: %s", rec.Code, rec.Body.String())
	}
}

func TestEditionHTTPActivatesClusterWithFixedTestKey(t *testing.T) {
	mux := editionHTTP(t, "1")
	requireEditionCE(t, mux)

	rec := editionRequest(mux, http.MethodPost, "/api/v1/edition/activate", "admin", `{"key":"TEST-VALID-KEY"}`)
	view := readEditionHTTP(t, rec)
	if view.Edition != "EE" || !view.ClusterMode || view.Customer != "Acme" || view.MaxNodes != 3 ||
		view.ExpiresAt == nil || !view.ExpiresAt.Equal(t0.AddDate(1, 0, 0)) {
		t.Fatalf("POST edition/activate: %+v, expires_at=%v", view, view.ExpiresAt)
	}
	rec = editionRequest(mux, http.MethodGet, "/api/v1/edition", "admin", "")
	if got := readEditionHTTP(t, rec); got.Edition != "EE" || !got.ClusterMode {
		t.Fatalf("GET edition na activatie: %+v", got)
	}
}

func TestEditionHTTPRejectedActivationKeepsCE(t *testing.T) {
	cases := []struct {
		name, mode, role, body, message string
		status                          int
	}{
		{"ongeldig", "1", "admin", `{"key":"invalid"}`, "license key rejected: malformed", http.StatusBadRequest},
		{"leeg", "1", "admin", `{"key":""}`, "license key rejected: malformed", http.StatusBadRequest},
		{"verlopen", "1", "admin", `{"key":"TEST-EXPIRED-KEY"}`, "license key rejected: expired", http.StatusBadRequest},
		{"user", "1", "user", `{"key":"TEST-VALID-KEY"}`, "", http.StatusForbidden},
		{"testmodus uit", "0", "admin", `{"key":"TEST-VALID-KEY"}`, "license key rejected: malformed", http.StatusBadRequest},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			mux := editionHTTP(t, tc.mode)
			requireEditionCE(t, mux)
			rec := editionRequest(mux, http.MethodPost, "/api/v1/edition/activate", tc.role, tc.body)
			if rec.Code != tc.status {
				t.Fatalf("HTTP %d, verwacht %d: %s", rec.Code, tc.status, rec.Body.String())
			}
			if tc.message != "" {
				var response struct {
					Error string `json:"error"`
				}
				if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil || response.Error != tc.message {
					t.Fatalf("foutantwoord = %s; verwacht %q", rec.Body.String(), tc.message)
				}
			}
			requireEditionCE(t, mux)
		})
	}
}
