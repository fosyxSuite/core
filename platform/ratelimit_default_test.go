package platform

import (
	"bytes"
	"log"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"
)

// defaultStack bouwt Wrap + RateLimit met de standaardconfig (geen env) achter een nep-API.
func defaultStack(kv KeyValueStore, now func() time.Time) *httptest.Server {
	cfg := RateLimitConfigFromEnv(func(string) string { return "" })
	inner := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Header.Get("Authorization") {
		case "Bearer admin", "Bearer user":
			WriteJSON(w, 200, map[string]string{"username": "x"})
		default:
			WriteError(w, http.StatusUnauthorized, "unauthorized")
		}
	})
	return httptest.NewServer(Wrap(RateLimit(kv, cfg, now)(inner)))
}

func rawDo(t *testing.T, method, url, token string) (*http.Response, string) {
	t.Helper()
	req, _ := http.NewRequest(method, url, nil)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	var b bytes.Buffer
	_, _ = b.ReadFrom(resp.Body)
	resp.Body.Close()
	return resp, strings.TrimSpace(b.String())
}

func TestLoginLimitOverRealHTTPWithDefaults(t *testing.T) {
	clk := &testClock{t: time.Unix(600, 0).Add(5 * time.Second)}
	srv := defaultStack(NewMemoryKV(clk.Now), clk.Now)
	defer srv.Close()
	url := srv.URL + "/api/v1/auth/login"
	for i := 1; i <= 10; i++ {
		if resp, _ := rawDo(t, "POST", url, "bad"); resp.StatusCode != 401 {
			t.Fatalf("poging %d: %d", i, resp.StatusCode)
		}
	}
	resp, body := rawDo(t, "POST", url, "bad")
	ra, err := strconv.Atoi(resp.Header.Get("Retry-After"))
	if resp.StatusCode != 429 || err != nil || ra < 1 || ra > 60 {
		t.Fatalf("11e: %d %v", resp.StatusCode, resp.Header)
	}
	if resp.Header.Get("X-RateLimit-Limit") != "10" || resp.Header.Get("X-RateLimit-Remaining") != "0" {
		t.Errorf("headers: %v", resp.Header)
	}
	if body != `{"error":"too many requests, try again later"}` {
		t.Errorf("body: %s", body)
	}
	clk.Add(time.Duration(ra) * time.Second)
	if resp, _ := rawDo(t, "POST", url, "bad"); resp.StatusCode != 401 {
		t.Errorf("na Retry-After weer normaal: %d", resp.StatusCode)
	}
}

func TestMeDefaultLimitIs60AndCountersAreSeparate(t *testing.T) {
	clk := &testClock{t: time.Unix(600, 0)}
	srv := defaultStack(NewMemoryKV(clk.Now), clk.Now)
	defer srv.Close()
	url := srv.URL + "/api/v1/auth/me"
	for i, want := range []string{"59", "58", "57"} {
		resp, _ := rawDo(t, "GET", url, "admin")
		if resp.StatusCode != 200 || resp.Header.Get("X-RateLimit-Limit") != "60" || resp.Header.Get("X-RateLimit-Remaining") != want {
			t.Fatalf("admin %d: %d %v", i, resp.StatusCode, resp.Header)
		}
	}
	resp, _ := rawDo(t, "GET", url, "user")
	if resp.Header.Get("X-RateLimit-Limit") != "60" || resp.Header.Get("X-RateLimit-Remaining") != "59" {
		t.Errorf("user eigen teller: %v", resp.Header)
	}
	for _, tok := range []string{"", "ongeldig"} {
		resp, body := rawDo(t, "GET", url, tok)
		if resp.StatusCode != 401 || strings.Contains(body, "username") {
			t.Errorf("token %q: %d %s", tok, resp.StatusCode, body)
		}
	}
}

func TestRedisDownKeepsAPIUsableAndLogsError(t *testing.T) {
	var buf bytes.Buffer
	log.SetOutput(&buf)
	defer log.SetOutput(log.Writer())
	now := time.Now
	srv := defaultStack(failingKV{NewMemoryKV(now)}, now)
	defer srv.Close()
	resp, _ := rawDo(t, "GET", srv.URL+"/api/v1/auth/me", "admin")
	if resp.StatusCode != 200 {
		t.Fatalf("API moet bruikbaar blijven: %d", resp.StatusCode)
	}
	if !strings.Contains(buf.String(), "rate limiter kv-fout") {
		t.Errorf("fout niet gelogd: %q", buf.String())
	}
}
