package outbox

import (
	"context"
	"fmt"

	"fosyx-platform/platform"
)

// TenantKey geeft de tenant als tekst: de tenantcontext van het request, anders de tenant van de Principal.
// fmt.Sprint zodat het werkt met int64- én string-tenant-id's.
func TenantKey(ctx context.Context, who platform.Principal) string {
	if tc, ok := platform.TenantFrom(ctx); ok && tc.ID > 0 {
		return fmt.Sprint(tc.ID)
	}
	return fmt.Sprint(who.TenantID)
}
