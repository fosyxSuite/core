package license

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

// newLicenseAPI koppelt de echte routes met sessietokens "tok-admin" en "tok-user" in een Redis-nep.
func newLicenseAPI(t *testing.T) http.Handler {
	t.Helper()
	now := func() time.Time { return issueNow }
	kv := platform.NewMemoryKV(now)
	deps := platform.Deps{Now: now, KV: kv, Auth: &platform.Auth{Secret: []byte("geheim"), Now: now, KV: kv}}
	ctx := context.Background()
	for tok, role := range map[string]string{"tok-admin": "admin", "tok-user": "user"} {
		if err := platform.SaveSession(ctx, kv, tok, platform.Principal{Username: role, Role: role}, time.Hour); err != nil {
			t.Fatal(err)
		}
	}
	mux := http.NewServeMux()
	Register(mux, deps)
	return mux
}

func callLicense(h http.Handler, method, path, token, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

const goodBody = `{"customer":"Acme","expires_at":"2027-12-31","max_nodes":3}`

func TestHTTPAdminIssuesVerifiableKey(t *testing.T) {
	_, pub := newLicEnv(t)
	h := newLicenseAPI(t)
	rec := callLicense(h, "POST", "/api/v1/licenses", "tok-admin", goodBody)
	if rec.Code != 201 {
		t.Fatalf("code = %d %s", rec.Code, rec.Body.String())
	}
	var v LicenseView
	if err := json.Unmarshal(rec.Body.Bytes(), &v); err != nil {
		t.Fatal(err)
	}
	if v.ID == 0 || v.Key == "" || Verify(v.Key, pub, issueNow).Status != StatusValid {
		t.Errorf("view = %+v", v)
	}
	get := callLicense(h, "GET", "/api/v1/licenses/1", "tok-admin", "")
	if get.Code != 200 {
		t.Errorf("GET /1 = %d", get.Code)
	}
	rev := callLicense(h, "POST", "/api/v1/licenses/1/revoke", "tok-admin", "")
	if rev.Code != 200 || !strings.Contains(rev.Body.String(), `"revoked"`) {
		t.Errorf("revoke = %d %s", rev.Code, rev.Body.String())
	}
	if c := callLicense(h, "GET", "/api/v1/licenses/9", "tok-admin", "").Code; c != 404 {
		t.Errorf("onbekend id = %d", c)
	}
}

func TestHTTPInvalidBodyIs400WithFieldExplanation(t *testing.T) {
	newLicEnv(t)
	h := newLicenseAPI(t)
	rec := callLicense(h, "POST", "/api/v1/licenses", "tok-admin", `{"customer":"Acme","expires_at":"2020-01-01","max_nodes":0}`)
	if rec.Code != 400 {
		t.Fatalf("code = %d", rec.Code)
	}
	body := rec.Body.String()
	if !strings.Contains(body, "max_nodes") || !strings.Contains(body, "expires_at") {
		t.Errorf("uitleg per veld ontbreekt: %s", body)
	}
}

func TestHTTPListHasItemsWithoutPrivateKey(t *testing.T) {
	newLicEnv(t)
	h := newLicenseAPI(t)
	callLicense(h, "POST", "/api/v1/licenses", "tok-admin", goodBody)
	rec := callLicense(h, "GET", "/api/v1/licenses?limit=10", "tok-admin", "")
	if rec.Code != 200 {
		t.Fatalf("code = %d %s", rec.Code, rec.Body.String())
	}
	var page LicensePage
	if err := json.Unmarshal(rec.Body.Bytes(), &page); err != nil || len(page.Items) != 1 || page.Total != 1 || page.Limit != 10 {
		t.Errorf("page = %+v err = %v", page, err)
	}
	if strings.Contains(strings.ToLower(rec.Body.String()), "private") {
		t.Error("privésleutel in antwoord")
	}
}

func TestHTTPUserIs403AndAnonymousIs401(t *testing.T) {
	newLicEnv(t)
	h := newLicenseAPI(t)
	for _, c := range [][2]string{{"POST", "/api/v1/licenses"}, {"GET", "/api/v1/licenses"}, {"GET", "/api/v1/licenses/1"}, {"POST", "/api/v1/licenses/1/revoke"}} {
		if got := callLicense(h, c[0], c[1], "tok-user", goodBody).Code; got != 403 {
			t.Errorf("%s %s als user = %d", c[0], c[1], got)
		}
		if got := callLicense(h, c[0], c[1], "", goodBody).Code; got != 401 {
			t.Errorf("%s %s zonder token = %d", c[0], c[1], got)
		}
	}
}

func TestHTTPWithoutPrivateKeyIs503WithErrorJSON(t *testing.T) {
	newLicEnv(t)
	setLicenseSources(t, "")
	h := newLicenseAPI(t)
	rec := callLicense(h, "POST", "/api/v1/licenses", "tok-admin", goodBody)
	if rec.Code != 503 {
		t.Fatalf("code = %d %s", rec.Code, rec.Body.String())
	}
	var out map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil || !strings.Contains(out["error"], "LICENSE_PRIVATE_KEY") {
		t.Errorf("body = %s", rec.Body.String())
	}
}
