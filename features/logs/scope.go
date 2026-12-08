package logs

import (
	"context"
	"fmt"
	"strings"
	"time"

	"fosyx-platform/platform"
)

// TenantKey geeft de tenant van het request als tekst: de tenantcontext (platform.TenantFrom, ID > 0), anders
// de tenant van de Principal (TenantID > 0). Is geen van beide bekend: ErrForbidden.
func TenantKey(ctx context.Context, who platform.Principal) (string, error) {
	if tc, ok := platform.TenantFrom(ctx); ok && tc.ID > 0 {
		return fmt.Sprint(tc.ID), nil
	}
	if who.TenantID > 0 {
		return fmt.Sprint(who.TenantID), nil
	}
	return "", ErrForbidden
}

// CheckTenant: een lege requested (geen tenant opgegeven) is goed; anders moet die (na trim) gelijk zijn aan tenant, zo niet ErrForbidden.
func CheckTenant(requested, tenant string) error {
	r := strings.TrimSpace(requested)
	if r != "" && r != tenant {
		return ErrForbidden
	}
	return nil
}

// DayFileName is de bestandsnaam van de UTC-dag van t, bv. "2026-12-07.jsonl".
func DayFileName(t time.Time) string {
	return t.UTC().Format("2006-01-02") + dayFileExt
}
