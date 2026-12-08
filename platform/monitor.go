package platform

import (
	"context"
	"net/http"
	"strconv"
	"time"
)

// NewMonitor maakt een Monitor met een nieuwe registry en de beschrijving van alle metrics.
// redis mag nil zijn (dan is redis "down"); busUp meldt of de berichtenbus beschikbaar is; now is de klok.
func NewMonitor(redis Pinger, busUp func() bool, now func() time.Time) *Monitor {
	if now == nil {
		now = time.Now
	}
	reg := NewRegistry(DefaultBuckets)
	reg.Describe(MetricRequests, "HTTP-verzoeken per methode, route en status", "counter")
	reg.Describe(MetricDuration, "Duur van HTTP-verzoeken in seconden", "histogram")
	reg.Describe(MetricRateLimit, "Verzoeken geweigerd door de rate limiter", "counter")
	reg.Describe(MetricAuditWrite, "Succesvolle schrijfacties naar de audit-dienst", "counter")
	reg.Describe(MetricEdition, "Actieve editie (1 = actief)", "gauge")
	reg.Describe(MetricNodes, "Maximum aantal nodes van de editie", "gauge")
	reg.Describe(MetricOutbox, "Outbox-items per status", "gauge")
	return &Monitor{Reg: reg, Redis: redis, BusUp: busUp, Now: now, Version: Version, Timeout: 2 * time.Second}
}

// Register zet GET /healthz, /readyz, /metrics en /api/v1/status (alle publiek) in de mux.
func (m *Monitor) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		WriteJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("GET /readyz", func(w http.ResponseWriter, r *http.Request) {
		code, body := AggregateReady(m.checks(r.Context()))
		WriteJSON(w, code, body)
	})
	mux.HandleFunc("GET /api/v1/status", func(w http.ResponseWriter, r *http.Request) {
		WriteJSON(w, http.StatusOK, BuildStatus(m.checks(r.Context()), m.Version))
	})
	mux.HandleFunc("GET /metrics", func(w http.ResponseWriter, r *http.Request) {
		for _, c := range m.Collectors {
			c(r.Context(), m.Reg)
		}
		w.Header().Set("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(m.Reg.Render()))
	})
}

// checks voert de controles uit: redis (Ping) en bus (BusUp). Een fout geeft "down"; de foutmelding
// komt nooit in het antwoord.
func (m *Monitor) checks(ctx context.Context) map[string]string {
	ctx, cancel := context.WithTimeout(ctx, m.Timeout)
	defer cancel()
	out := map[string]string{"redis": "down", "bus": "down"}
	if m.Redis != nil && m.Redis.Ping(ctx) == nil {
		out["redis"] = "ok"
	}
	if m.BusUp != nil && m.BusUp() {
		out["bus"] = "ok"
	}
	return out
}

// statusWriter onthoudt de statuscode.
type statusWriter struct {
	http.ResponseWriter
	status int
}

func (s *statusWriter) WriteHeader(code int) {
	if s.status == 0 {
		s.status = code
	}
	s.ResponseWriter.WriteHeader(code)
}

func (s *statusWriter) Write(b []byte) (int, error) {
	if s.status == 0 {
		s.status = http.StatusOK
	}
	return s.ResponseWriter.Write(b)
}

// Unwrap laat http.ResponseController erdoorheen.
func (s *statusWriter) Unwrap() http.ResponseWriter { return s.ResponseWriter }

// Middleware meet elk verzoek: teller per methode/route/status, duur, rate-limit-weigeringen
// (status 429 met Retry-After) en audit-schrijfacties (POST /api/v1/audit/events met 201).
// Zet hem BUITEN de rate limiter.
func (m *Monitor) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := m.Now()
		sw := &statusWriter{ResponseWriter: w}
		next.ServeHTTP(sw, r)
		if sw.status == 0 {
			sw.status = http.StatusOK
		}
		m.record(r, sw, m.Now().Sub(start))
	})
}

// methodLabel houdt het aantal methodewaarden beperkt.
func methodLabel(method string) string {
	switch method {
	case "GET", "POST", "PUT", "PATCH", "DELETE", "HEAD", "OPTIONS":
		return method
	}
	return "OTHER"
}

// routeLabel: genormaliseerd pad; een 404 buiten /api/v1/ is "unmatched" (beperkt het aantal reeksen).
func routeLabel(path string, status int) string {
	if status == http.StatusNotFound && !hasPrefix(path, "/api/v1/") {
		return "unmatched"
	}
	return NormalizePath(path)
}

func hasPrefix(s, p string) bool { return len(s) >= len(p) && s[:len(p)] == p }

func (m *Monitor) record(r *http.Request, sw *statusWriter, d time.Duration) {
	method := methodLabel(r.Method)
	route := routeLabel(r.URL.Path, sw.status)
	m.Reg.CounterAdd(MetricRequests, Labels{"method": method, "route": route, "status": strconv.Itoa(sw.status)}, 1)
	m.Reg.HistogramObserve(MetricDuration, Labels{"method": method, "route": route}, d.Seconds())
	if sw.status == http.StatusTooManyRequests && sw.Header().Get("Retry-After") != "" {
		scope := "default"
		if r.Method == http.MethodPost && r.URL.Path == "/api/v1/auth/login" {
			scope = "login"
		}
		m.Reg.CounterAdd(MetricRateLimit, Labels{"scope": scope}, 1)
	}
	if r.Method == http.MethodPost && r.URL.Path == "/api/v1/audit/events" && sw.status == http.StatusCreated {
		m.Reg.CounterAdd(MetricAuditWrite, Labels{}, 1)
	}
}
