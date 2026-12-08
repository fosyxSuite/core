package platform

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestRateLimitConfigFromEnv(t *testing.T) {
	cases := []struct {
		name string
		env  map[string]string
		want RateLimitConfig
	}{
		{"standaard", nil, RateLimitConfig{60, 10, time.Minute}},
		{"ingesteld", map[string]string{"RATE_LIMIT_PER_MINUTE": "5", "RATE_LIMIT_LOGIN_PER_MINUTE": "2", "RATE_LIMIT_WINDOW_SECONDS": "30"}, RateLimitConfig{5, 2, 30 * time.Second}},
		{"ongeldig geeft standaard", map[string]string{"RATE_LIMIT_PER_MINUTE": "abc", "RATE_LIMIT_LOGIN_PER_MINUTE": "-3", "RATE_LIMIT_WINDOW_SECONDS": "0"}, RateLimitConfig{60, 10, time.Minute}},
		{"nul schakelt uit", map[string]string{"RATE_LIMIT_PER_MINUTE": "0"}, RateLimitConfig{0, 10, time.Minute}},
	}
	for _, c := range cases {
		got := RateLimitConfigFromEnv(func(k string) string { return c.env[k] })
		if got != c.want {
			t.Errorf("%s: got %+v want %+v", c.name, got, c.want)
		}
	}
}

func TestRuleFor(t *testing.T) {
	cfg := RateLimitConfig{Limit: 100, LoginLimit: 10, Window: time.Minute}
	cases := []struct {
		method, path, scope string
		limit               int
		byIP                bool
	}{
		{"POST", "/api/v1/auth/login", "login", 10, true},
		{"GET", "/api/v1/auth/login", "default", 100, false},
		{"GET", "/api/v1/auth/me", "default", 100, false},
	}
	for _, c := range cases {
		s, l, ip := RuleFor(cfg, httptest.NewRequest(c.method, c.path, nil))
		if s != c.scope || l != c.limit || ip != c.byIP {
			t.Errorf("%s %s: got %s %d %v", c.method, c.path, s, l, ip)
		}
	}
}

func TestClientID(t *testing.T) {
	r := httptest.NewRequest("GET", "/x", nil)
	r.RemoteAddr = "10.1.2.3:5555"
	if got := ClientID(r, false); got != "ip:10.1.2.3" {
		t.Errorf("zonder token: %s", got)
	}
	r.Header.Set("Authorization", "Bearer geheim")
	a := ClientID(r, false)
	if !strings.HasPrefix(a, "tok:") || len(a) != 4+16 || strings.Contains(a, "geheim") {
		t.Errorf("token-id: %s", a)
	}
	if got := ClientID(r, true); got != "ip:10.1.2.3" {
		t.Errorf("byIP negeert token: %s", got)
	}
	r.Header.Set("Authorization", "Bearer other")
	if ClientID(r, false) == a {
		t.Error("andere tokens moeten andere id's geven")
	}
	r.RemoteAddr = "zonderpoort"
	r.Header.Del("Authorization")
	if got := ClientID(r, false); got != "ip:zonderpoort" {
		t.Errorf("zonder poort: %s", got)
	}
}

func TestWindowStatus(t *testing.T) {
	base := time.Unix(600, 0) // begin van een venster van 60 s
	cases := []struct {
		name  string
		now   time.Time
		count int64
		want  RateStatus
	}{
		{"eerste", base, 1, RateStatus{true, 9, 60}},
		{"op de limiet", base.Add(10 * time.Second), 10, RateStatus{true, 0, 50}},
		{"erover", base.Add(10500 * time.Millisecond), 11, RateStatus{false, 0, 50}},
		{"bijna einde", base.Add(59900 * time.Millisecond), 20, RateStatus{false, 0, 1}},
	}
	for _, c := range cases {
		if got := WindowStatus(c.now, time.Minute, c.count, 10); got != c.want {
			t.Errorf("%s: got %+v want %+v", c.name, got, c.want)
		}
	}
}

type testClock struct {
	mu sync.Mutex
	t  time.Time
}

func (c *testClock) Now() time.Time { c.mu.Lock(); defer c.mu.Unlock(); return c.t }
func (c *testClock) Add(d time.Duration) {
	c.mu.Lock()
	c.t = c.t.Add(d)
	c.mu.Unlock()
}

func limiterHandler(clk *testClock, cfg RateLimitConfig) http.Handler {
	kv := NewMemoryKV(clk.Now)
	ok := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusOK) })
	return RateLimit(kv, cfg, clk.Now)(ok)
}

func hit(h http.Handler, method, path, token, ip string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, path, nil)
	r.RemoteAddr = ip + ":4000"
	if token != "" {
		r.Header.Set("Authorization", "Bearer "+token)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

func TestLoginEleventhAttemptIs429WithRetryAfter(t *testing.T) {
	clk := &testClock{t: time.Unix(600, 0).Add(5 * time.Second)}
	h := limiterHandler(clk, RateLimitConfig{Limit: 100, LoginLimit: 10, Window: time.Minute})
	for i := 1; i <= 10; i++ {
		if w := hit(h, "POST", "/api/v1/auth/login", "", "1.1.1.1"); w.Code != 200 {
			t.Fatalf("poging %d: %d", i, w.Code)
		}
	}
	clk.Add(5 * time.Second)
	w := hit(h, "POST", "/api/v1/auth/login", "", "1.1.1.1")
	if w.Code != http.StatusTooManyRequests {
		t.Fatalf("11e: %d", w.Code)
	}
	if w.Header().Get("Retry-After") != "55" || w.Header().Get("X-RateLimit-Limit") != "10" || w.Header().Get("X-RateLimit-Remaining") != "0" {
		t.Errorf("headers: %v", w.Header())
	}
	if !strings.Contains(w.Body.String(), `"error"`) {
		t.Errorf("body: %s", w.Body.String())
	}
	if w2 := hit(h, "POST", "/api/v1/auth/login", "", "2.2.2.2"); w2.Code != 200 {
		t.Errorf("ander IP moet door: %d", w2.Code)
	}
}

func TestWindowStartsAtFirstRequestNotAtClockMinute(t *testing.T) {
	// Eerste verzoek op :50 van een klokminuut: 10 verzoeken over de minuutgrens heen
	// moeten toch samen geteld worden, zodat het 11e 429 geeft.
	clk := &testClock{t: time.Unix(600, 0).Add(50 * time.Second)}
	h := limiterHandler(clk, RateLimitConfig{Limit: 100, LoginLimit: 10, Window: time.Minute})
	for i := 1; i <= 5; i++ {
		hit(h, "POST", "/api/v1/auth/login", "", "1.1.1.1")
	}
	clk.Add(15 * time.Second) // nu voorbij de vaste minuutgrens
	for i := 6; i <= 10; i++ {
		if w := hit(h, "POST", "/api/v1/auth/login", "", "1.1.1.1"); w.Code != 200 {
			t.Fatalf("poging %d: %d", i, w.Code)
		}
	}
	if w := hit(h, "POST", "/api/v1/auth/login", "", "1.1.1.1"); w.Code != 429 {
		t.Fatalf("11e over de minuutgrens: %d", w.Code)
	}
}

func TestMeShowsRateLimitHeaders(t *testing.T) {
	clk := &testClock{t: time.Unix(600, 0)}
	h := limiterHandler(clk, RateLimitConfig{Limit: 100, LoginLimit: 10, Window: time.Minute})
	w := hit(h, "GET", "/api/v1/auth/me", "tokenA", "1.1.1.1")
	if w.Header().Get("X-RateLimit-Limit") != "100" || w.Header().Get("X-RateLimit-Remaining") != "99" {
		t.Errorf("headers: %v", w.Header())
	}
	w = hit(h, "GET", "/api/v1/auth/me", "tokenA", "9.9.9.9")
	if w.Header().Get("X-RateLimit-Remaining") != "98" {
		t.Errorf("per token, niet per IP: %v", w.Header())
	}
	w = hit(h, "GET", "/api/v1/auth/me", "tokenB", "1.1.1.1")
	if w.Header().Get("X-RateLimit-Remaining") != "99" {
		t.Errorf("ander token heeft eigen teller: %v", w.Header())
	}
}

func TestWindowIsReleasedAfterItEnds(t *testing.T) {
	clk := &testClock{t: time.Unix(600, 0)}
	h := limiterHandler(clk, RateLimitConfig{Limit: 2, LoginLimit: 10, Window: time.Minute})
	hit(h, "GET", "/x", "t", "1.1.1.1")
	hit(h, "GET", "/x", "t", "1.1.1.1")
	if w := hit(h, "GET", "/x", "t", "1.1.1.1"); w.Code != 429 {
		t.Fatalf("verwacht 429, kreeg %d", w.Code)
	}
	clk.Add(59 * time.Second)
	if w := hit(h, "GET", "/x", "t", "1.1.1.1"); w.Code != 429 {
		t.Fatalf("binnen venster nog 429, kreeg %d", w.Code)
	}
	clk.Add(2 * time.Second)
	w := hit(h, "GET", "/x", "t", "1.1.1.1")
	if w.Code != 200 || w.Header().Get("X-RateLimit-Remaining") != "1" {
		t.Fatalf("na afloop vrij: %d %v", w.Code, w.Header())
	}
}

func TestRateLimitDisabledOrWithoutKV(t *testing.T) {
	clk := &testClock{t: time.Unix(600, 0)}
	h := limiterHandler(clk, RateLimitConfig{Limit: 0, LoginLimit: 0, Window: time.Minute})
	for i := 0; i < 5; i++ {
		w := hit(h, "GET", "/x", "t", "1.1.1.1")
		if w.Code != 200 || w.Header().Get("X-RateLimit-Limit") != "" {
			t.Fatalf("uitgeschakeld: %d", w.Code)
		}
	}
	ok := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {})
	nokv := RateLimit(nil, RateLimitConfig{Limit: 1, Window: time.Minute}, clk.Now)(ok)
	if w := hit(nokv, "GET", "/x", "", "1.1.1.1"); w.Code != 200 {
		t.Errorf("zonder kv: %d", w.Code)
	}
}
