package audit

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"strings"

	"fosyx-platform/platform"
)

type metaKey struct{}

type meta struct{ requestID, ip string }

// WithMeta zet request_id en ip in de context.
func WithMeta(ctx context.Context, requestID, ip string) context.Context {
	return context.WithValue(ctx, metaKey{}, meta{requestID, ip})
}

// MetaFrom geeft request_id en ip uit de context (leeg als ze er niet zijn).
func MetaFrom(ctx context.Context) (requestID, ip string) {
	m, _ := ctx.Value(metaKey{}).(meta)
	return m.requestID, m.ip
}

// ClientIP: eerste adres uit X-Forwarded-For (gateway), anders het adres van de verbinding.
func ClientIP(r *http.Request) string {
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		return strings.TrimSpace(strings.Split(xff, ",")[0])
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

// WithRequestMeta is middleware: bewaart request-ID (van platform.Wrap) en IP in de context.
func WithRequestMeta(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := w.Header().Get(platform.RequestIDHeader)
		if id == "" {
			id = r.Header.Get(platform.RequestIDHeader)
		}
		next.ServeHTTP(w, r.WithContext(WithMeta(r.Context(), id, ClientIP(r))))
	})
}

// TenantOf geeft de tenant als tekst: de tenantcontext van het request, anders de tenant van de Principal.
func TenantOf(ctx context.Context, who platform.Principal) string {
	if tc, ok := platform.TenantFrom(ctx); ok && tc.ID > 0 {
		return fmt.Sprint(tc.ID)
	}
	return fmt.Sprint(who.TenantID)
}

// ActorOf: gebruiker-id als tekst, anders de gebruikersnaam, zonder gebruiker "system".
func ActorOf(who platform.Principal) string {
	switch {
	case who.ID != 0:
		return fmt.Sprint(who.ID)
	case who.Username != "":
		return who.Username
	}
	return "system"
}
