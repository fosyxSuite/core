package tenants

import (
	"errors"
	"fosyx-platform/features/auth"
	"net"
	"strings"
)

// Pure hulpfuncties voor de tenant-middleware (context.go).

// HostName maakt van een Host-header een domeinnaam: kleine letters, zonder poort, zonder punt aan het eind,
// zonder spaties. "ACME.example.com:8080" -> "acme.example.com"; "[::1]:80" -> "::1"; "" -> "".
func HostName(host string) string {
	host = strings.TrimSpace(host)
	if host == "" {
		return ""
	}
	// If the host contains a port, split it off.
	// net.SplitHostPort expects a host:port pair, but it also accepts IPv6 literals in brackets.
	// To avoid errors when the port is missing, we prepend a dummy scheme.
	if !strings.Contains(host, ":") {
		// No port, just normalize case and trim trailing dot.
		host = strings.ToLower(host)
		return strings.TrimSuffix(host, ".")
	}
	// Try to split host and port.
	h, _, err := net.SplitHostPort(host)
	if err != nil {
		// If SplitHostPort fails, it might be because the host had no port.
		// In that case, just normalize case and trim trailing dot.
		h = host
	}
	h = strings.ToLower(h)
	return strings.TrimSuffix(h, ".")
}

// CheckUsable geeft ErrForbidden als t.Status == StatusBlocked, anders nil.
func CheckUsable(t Tenant) error {
	if t.Status == StatusBlocked {
		return ErrForbidden
	}
	return nil
}

// MayUseTenantHeader is true als de aanvrager X-Tenant mag gebruiken: role == auth.RoleAdmin én
// CanManageTenants(tokenTenantID, defaultID) (tenant 0 of de tenant 'default'). Een lege rol (geen token) is false.
func MayUseTenantHeader(role string, tokenTenantID, defaultID int64) bool {
	// Alleen admins mogen een tenant header gebruiken
	if role != auth.RoleAdmin {
		return false
	}
	// Een tenant ID van 0 betekent de default tenant (platform admin)
	// of expliciet de default tenant ID. In beide gevallen mag het
	// worden gebruikt. Anders niet.
	return tokenTenantID == 0 || tokenTenantID == defaultID
}

// BearerToken haalt het token uit een Authorization-header: "Bearer abc" -> "abc" (TrimSpace). Zonder
// prefix "Bearer " (hoofdletterongevoelig) of bij een leeg token: "".
func BearerToken(header string) string {
	// Trim outer spaces
	h := strings.TrimSpace(header)
	if len(h) == 0 {
		return ""
	}
	// Check prefix case-insensitively
	const prefix = "Bearer "
	if len(h) < len(prefix) {
		return ""
	}
	if strings.EqualFold(h[:len(prefix)], prefix) {
		token := strings.TrimSpace(h[len(prefix):])
		return token
	}
	return ""
}

// StatusForError vertaalt een fout van ResolveTenant naar een HTTP-status: errors.Is ErrNotFound -> 404,
// ErrForbidden -> 403, nil -> 200, al het andere -> 500.
func StatusForError(err error) int {
	if err == nil {
		return 200
	}
	if errors.Is(err, ErrNotFound) {
		return 404
	}
	if errors.Is(err, ErrForbidden) {
		return 403
	}
	return 500
}
