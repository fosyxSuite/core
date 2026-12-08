package platform

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"log"
	"math"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// RateLimitConfig bepaalt de limieten per venster. Een limiet <= 0 schakelt die regel uit.
type RateLimitConfig struct {
	Limit      int           // verzoeken per venster per token (of IP zonder token)
	LoginLimit int           // POST /api/v1/auth/login per venster per IP
	Window     time.Duration // vensterlengte
}

// RateStatus is de uitkomst van een teller binnen een venster.
type RateStatus struct {
	Allowed    bool
	Remaining  int
	RetryAfter int // hele seconden tot het venster eindigt (minimaal 1)
}

// RateLimitConfigFromEnv leest RATE_LIMIT_PER_MINUTE (standaard 60), RATE_LIMIT_LOGIN_PER_MINUTE
// (standaard 10) en RATE_LIMIT_WINDOW_SECONDS (standaard 60) via get (bv. os.Getenv).
// Een lege of ongeldige (geen geheel getal, negatief) waarde geeft de standaard; "0" voor een
// limiet is geldig en schakelt die regel uit. Een venster <= 0 geeft de standaard 60 s.
func RateLimitConfigFromEnv(get func(string) string) RateLimitConfig {
	const (
		defaultPerMinute      = 60
		defaultLoginPerMinute = 10
		defaultWindowSeconds  = 60
	)

	parseInt := func(key string, def int) int {
		s := get(key)
		if s == "" {
			return def
		}
		v, err := strconv.Atoi(s)
		if err != nil || v < 0 {
			return def
		}
		return v
	}

	perMinute := parseInt("RATE_LIMIT_PER_MINUTE", defaultPerMinute)
	loginPerMinute := parseInt("RATE_LIMIT_LOGIN_PER_MINUTE", defaultLoginPerMinute)

	windowSec := defaultWindowSeconds
	if s := get("RATE_LIMIT_WINDOW_SECONDS"); s != "" {
		if v, err := strconv.Atoi(s); err == nil && v > 0 {
			windowSec = v
		}
	}

	return RateLimitConfig{
		Limit:      perMinute,
		LoginLimit: loginPerMinute,
		Window:     time.Duration(windowSec) * time.Second,
	}
}

// RuleFor kiest de regel voor het verzoek: POST op /api/v1/auth/login geeft ("login", cfg.LoginLimit, true)
// (per IP); al het andere ("default", cfg.Limit, false) (per token als aanwezig, anders IP).
func RuleFor(cfg RateLimitConfig, r *http.Request) (scope string, limit int, byIP bool) {
	if r.Method == http.MethodPost && r.URL.Path == "/api/v1/auth/login" {
		return "login", cfg.LoginLimit, true
	}
	return "default", cfg.Limit, false
}

// ipID geeft "ip:" + host uit r.RemoteAddr (zonder poort; is er geen poort, de hele waarde).
func ipID(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return "ip:" + r.RemoteAddr
	}
	return "ip:" + host
}

// ClientID geeft de identiteit van de client. byIP of geen Bearer-token (header Authorization
// "Bearer <token>" met niet-lege token): "ip:" + host uit r.RemoteAddr (zonder poort; is er geen
// poort, gebruik de hele waarde). Anders "tok:" + eerste 16 hex-tekens van sha256(token),
// zodat het token zelf nooit in de opslag komt.
func ClientID(r *http.Request, byIP bool) string {
	if byIP {
		return ipID(r)
	}
	const bearerPrefix = "Bearer "
	auth := r.Header.Get("Authorization")
	if !strings.HasPrefix(auth, bearerPrefix) {
		return ipID(r)
	}
	token := strings.TrimSpace(auth[len(bearerPrefix):])
	if token == "" {
		return ipID(r)
	}
	sum := sha256.Sum256([]byte(token))
	return "tok:" + hex.EncodeToString(sum[:])[:16]
}

// WindowStatus beoordeelt teller count (inclusief dit verzoek) voor limit.
// Allowed = count <= limit; Remaining = max(0, limit-count); het venster is
// [idx*window, (idx+1)*window) met idx = now.UnixNano()/window.Nanoseconds();
// RetryAfter = de resterende tijd tot (idx+1)*window, naar boven afgerond in hele seconden, minimaal 1.
// (De limiter zelf overschrijft RetryAfter met de tijd tot het einde van het venster van de client.)
func WindowStatus(now time.Time, window time.Duration, count int64, limit int) RateStatus {
	idx := now.UnixNano() / window.Nanoseconds()
	end := time.Unix(0, idx*window.Nanoseconds()).Add(window)

	remaining := int64(limit) - count
	if remaining < 0 {
		remaining = 0
	}

	retryAfter := int(math.Ceil(end.Sub(now).Seconds()))
	if retryAfter < 1 {
		retryAfter = 1
	}

	return RateStatus{
		Allowed:    count <= int64(limit),
		Remaining:  int(remaining),
		RetryAfter: retryAfter,
	}
}

// setRateHeaders zet de limiet-headers en maakt ze leesbaar voor browserclients.
func setRateHeaders(w http.ResponseWriter, limit int, st RateStatus) {
	h := w.Header()
	h.Set("X-RateLimit-Limit", strconv.Itoa(limit))
	h.Set("X-RateLimit-Remaining", strconv.Itoa(st.Remaining))
	h.Set("Access-Control-Expose-Headers", "Retry-After, X-RateLimit-Limit, X-RateLimit-Remaining")
}

// RateLimit geeft middleware die verzoeken telt in kv. Zonder kv of bij een kv-fout
// wordt het verzoek doorgelaten (fail-open, fout gelogd, geen X-RateLimit-headers). Elk antwoord
// van een begrensde route krijgt X-RateLimit-Limit en X-RateLimit-Remaining; bij overschrijding
// volgt 429 {"error": ...} met Retry-After. Het venster van een client begint bij zijn eerste verzoek.
func RateLimit(kv KeyValueStore, cfg RateLimitConfig, now func() time.Time) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			scope, limit, byIP := RuleFor(cfg, r)
			if kv == nil || limit <= 0 || cfg.Window <= 0 {
				next.ServeHTTP(w, r)
				return
			}
			t := now()
			key := fmt.Sprintf("rl:%s:%s", scope, ClientID(r, byIP))
			count, err := incrWindow(r.Context(), kv, key, cfg.Window, t)
			if err != nil {
				log.Printf("waarschuwing: rate limiter kv-fout, verzoek toegelaten: %v", err)
				next.ServeHTTP(w, r)
				return
			}
			st := WindowStatus(t, cfg.Window, count, limit)
			setRateHeaders(w, limit, st)
			if !st.Allowed {
				ra := retryAfterFrom(r.Context(), kv, key, cfg.Window, t)
				w.Header().Set("Retry-After", strconv.Itoa(ra))
				WriteError(w, http.StatusTooManyRequests, "too many requests, try again later")
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// incrWindow verhoogt de teller. Bij de eerste telling begint het venster: de teller vervalt na
// precies één venster (Expire) en het starttijdstip wordt bewaard in key+":t". Lukt Expire niet,
// dan wordt de teller verwijderd (anders blijft de client geblokkeerd) en volgt de fout.
func incrWindow(ctx context.Context, kv KeyValueStore, key string, window time.Duration, now time.Time) (int64, error) {
	n, err := kv.Incr(ctx, key)
	if err != nil {
		return 0, err
	}
	if n == 1 {
		if _, err := kv.Expire(ctx, key, window); err != nil {
			_, _ = kv.Delete(ctx, key)
			return 0, err
		}
		_ = kv.Set(ctx, key+":t", strconv.FormatInt(now.UnixNano(), 10), window)
	}
	return n, nil
}

// retryAfterFrom geeft de resterende hele seconden (1..venster) tot het venster van key eindigt.
// Is het starttijdstip onbekend, dan de hele vensterlengte.
func retryAfterFrom(ctx context.Context, kv KeyValueStore, key string, window time.Duration, now time.Time) int {
	full := int(math.Ceil(window.Seconds()))
	s, err := kv.Get(ctx, key+":t")
	if err != nil {
		return full
	}
	start, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return full
	}
	secs := int(math.Ceil((window - now.Sub(time.Unix(0, start))).Seconds()))
	if secs < 1 {
		return 1
	}
	if secs > full {
		return full
	}
	return secs
}
