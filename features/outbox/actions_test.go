package outbox

import (
	"context"
	"os"
	"strings"
	"testing"

	"fosyx-platform/platform"
)

func TestGetStatsShowsOwnTenantOnly(t *testing.T) {
	ctx := context.Background()
	q := NewMemQueue()
	old := CurrentQueue()
	SetQueue(q)
	t.Cleanup(func() { SetQueue(old) })

	_ = q.Enqueue(ctx, mkItem("7", "a", t0))
	_ = q.Enqueue(ctx, mkItem("7", "b", t0))
	sent := mkItem("7", "b", t0)
	sent.Status = StatusSent
	_ = q.Update(ctx, sent)
	_ = q.Enqueue(ctx, mkItem("8", "c", t0))

	who := platform.Principal{ID: 1, Role: "admin", TenantID: 7}
	got, err := GetStats(ctx, NewTestEnv(t0), who, GetStatsRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if got != (StatsView{TenantID: "7", Pending: 1, Sent: 1, Dead: 0}) {
		t.Fatalf("stats: %+v", got)
	}
}

func TestGetStatsTenantWithoutItemsIsZero(t *testing.T) {
	old := CurrentQueue()
	SetQueue(NewMemQueue())
	t.Cleanup(func() { SetQueue(old) })
	who := platform.Principal{Role: "admin", TenantID: 9}
	got, err := GetStats(context.Background(), NewTestEnv(t0), who, GetStatsRequest{})
	if err != nil || got != (StatsView{TenantID: "9"}) {
		t.Fatalf("stats: %+v %v", got, err)
	}
}

func TestStatsEndpointIsAdminOnly(t *testing.T) {
	b, err := os.ReadFile("spec.yaml")
	if err != nil {
		t.Fatal(err)
	}
	s := string(b)
	i := strings.Index(s, "path: /api/v1/outbox/stats")
	if i < 0 || !strings.Contains(s[i:i+120], "auth: [admin]") {
		t.Fatal("stats moet auth: [admin] hebben (403 voor user)")
	}
}
