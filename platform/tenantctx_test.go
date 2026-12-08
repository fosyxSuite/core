package platform

import (
	"context"
	"testing"
)

func TestTenantContextRoundTrip(t *testing.T) {
	if _, ok := TenantFrom(context.Background()); ok {
		t.Fatal("lege context mag geen tenant hebben")
	}
	ctx := WithTenant(context.Background(), TenantContext{ID: 7, Slug: "acme", Source: SourceHost})
	tc, ok := TenantFrom(ctx)
	if !ok || tc.ID != 7 || tc.Slug != "acme" || tc.Source != SourceHost {
		t.Errorf("tenant: %+v %v", tc, ok)
	}
}
