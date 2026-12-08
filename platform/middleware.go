package platform

import (
	"crypto/rand"
	"encoding/hex"
	"log"
	"net/http"
	"strings"
	"time"
)

// RequestIDHeader is de header met het request-ID.
const RequestIDHeader = "X-Request-ID"

// recorder onthoudt de status en vervangt platte 404/405-antwoorden van de router door JSON.
type recorder struct {
	http.ResponseWriter
	status   int
	replaced bool
}

func (rc *recorder) WriteHeader(code int) {
	if rc.status != 0 {
		return
	}
	rc.status = code
	ct := rc.Header().Get("Content-Type")
	if (code == http.StatusNotFound || code == http.StatusMethodNotAllowed) && !strings.HasPrefix(ct, "application/json") {
		rc.replaced = true
		rc.Header().Del("Content-Length")
		rc.Header().Set("Content-Type", "application/json")
		rc.ResponseWriter.WriteHeader(code)
		msg := "Resource not found"
		if code == http.StatusMethodNotAllowed {
			msg = "Method not allowed"
		}
		_ = jsonEncode(rc.ResponseWriter, ErrorBody{Error: msg})
		return
	}
	rc.ResponseWriter.WriteHeader(code)
}

func (rc *recorder) Write(b []byte) (int, error) {
	if rc.status == 0 {
		rc.WriteHeader(http.StatusOK)
	}
	if rc.replaced {
		return len(b), nil
	}
	return rc.ResponseWriter.Write(b)
}

func newRequestID() string {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

// Wrap voegt request-ID, logging en JSON-fouten voor 404/405 toe aan h.
func Wrap(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.Header.Get(RequestIDHeader)
		if id == "" || len(id) > 100 {
			id = newRequestID()
		}
		w.Header().Set(RequestIDHeader, id)
		start := time.Now()
		rc := &recorder{ResponseWriter: w}
		h.ServeHTTP(rc, r)
		if rc.status == 0 {
			rc.status = http.StatusOK
		}
		log.Printf("req=%s %s %s %d %s", id, r.Method, r.URL.Path, rc.status, time.Since(start))
	})
}

// WriteValidationError geeft 400 met per veld een uitleg: {"error","code","fields"}.
func WriteValidationError(w http.ResponseWriter, r *http.Request, fields map[string]string) {
	WriteLocalizedError(w, r, http.StatusBadRequest, CodeValidationFailed, fields)
}
