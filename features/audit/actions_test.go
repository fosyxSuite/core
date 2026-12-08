package audit

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"fosyx-platform/platform"
)

func admin(tenant int64) platform.Principal {
	return platform.Principal{ID: 7, Username: "boss", Role: "admin", TenantID: tenant}
}

func post(t *testing.T, env Env, who platform.Principal, action, entity, id string) AuditEvent {
	t.Helper()
	ctx := WithMeta(context.Background(), "req-1", "10.0.0.9")
	e, err := CreateEvent(ctx, env, who, CreateEventRequest{Body: AuditEventInput{Action: action, Entity: entity, EntityID: id}})
	if err != nil {
		t.Fatal(err)
	}
	return e
}

func list(t *testing.T, env Env, who platform.Principal, req ListEventsRequest) EventPage {
	t.Helper()
	p, err := ListEvents(context.Background(), env, who, req)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func TestCreateEventFillsIdActorTimeAndContext(t *testing.T) {
	env := NewTestEnv(t0)
	e := post(t, env, admin(1), "document.read", "document", "42")
	if !IsUUID(e.ID) || e.ID[14] != '7' || e.Actor != "7" || e.TenantID != "1" || !e.OccurredAt.Equal(t0) ||
		e.Action != "document.read" || e.Entity != "document" || e.EntityID != "42" ||
		e.RequestID != "req-1" || e.IP != "10.0.0.9" {
		t.Fatalf("%+v", e)
	}
	if got := list(t, env, admin(1), ListEventsRequest{}); len(got.Items) != 1 || got.Items[0].ID != e.ID {
		t.Fatalf("niet opgeslagen: %+v", got)
	}
}

func TestCreateEventWithoutActionExplainsAction(t *testing.T) {
	_, err := CreateEvent(context.Background(), NewTestEnv(t0), admin(1), CreateEventRequest{Body: AuditEventInput{Entity: "x"}})
	var fe FieldError
	if !errors.Is(err, ErrValidation) || !errors.As(err, &fe) || fe.Fields["action"] == "" || !strings.Contains(err.Error(), "action") {
		t.Fatalf("%v", err)
	}
}

func TestListFiltersByEntityNewestFirstWithoutTotal(t *testing.T) {
	env := NewTestEnv(t0)
	post(t, env, admin(1), "a", "document", "1")
	post(t, env, admin(1), "a", "user", "2")
	last := post(t, env, admin(1), "b", "document", "3")
	p := list(t, env, admin(1), ListEventsRequest{Entity: "document", Limit: 10})
	if len(p.Items) != 2 || p.Items[0].ID != last.ID || p.Items[0].ID <= p.Items[1].ID || p.Next != "" {
		t.Fatalf("%+v", p)
	}
	raw, _ := json.Marshal(p)
	var m map[string]any
	_ = json.Unmarshal(raw, &m)
	if _, has := m["total"]; has || m["next"] != "" || m["items"] == nil {
		t.Fatalf("json %s", raw)
	}
}

func TestListCursorGivesOlderEventsWithoutDuplicates(t *testing.T) {
	env := NewTestEnv(t0)
	for i := 0; i < 5; i++ {
		post(t, env, admin(1), "a", "document", "x")
	}
	seen := map[string]bool{}
	after, pages := "", 0
	for {
		p := list(t, env, admin(1), ListEventsRequest{Limit: 2, After: after})
		pages++
		for _, e := range p.Items {
			if seen[e.ID] {
				t.Fatalf("dubbel: %s", e.ID)
			}
			seen[e.ID] = true
		}
		if p.Next == "" {
			break
		}
		if len(p.Items) != 2 {
			t.Fatalf("volle pagina verwacht: %+v", p)
		}
		after = p.Next
	}
	if len(seen) != 5 || pages != 3 {
		t.Fatalf("%d regels in %d pagina's", len(seen), pages)
	}
}

func TestListInvalidFromExplainsFrom(t *testing.T) {
	_, err := ListEvents(context.Background(), NewTestEnv(t0), admin(1), ListEventsRequest{From: "onzin"})
	var fe FieldError
	if !errors.Is(err, ErrValidation) || !errors.As(err, &fe) || fe.Fields["from"] == "" {
		t.Fatalf("%v", err)
	}
}

func TestListOtherTenantSeesNothing(t *testing.T) {
	env := NewTestEnv(t0)
	post(t, env, admin(1), "a", "document", "1")
	b := post(t, env, admin(2), "a", "document", "2")
	pa := list(t, env, admin(1), ListEventsRequest{})
	pb := list(t, env, admin(2), ListEventsRequest{})
	if len(pa.Items) != 1 || pa.Items[0].TenantID != "1" || len(pb.Items) != 1 || pb.Items[0].ID != b.ID {
		t.Fatalf("a=%+v b=%+v", pa, pb)
	}
}

func TestListFiltersFromAndTot(t *testing.T) {
	env := NewTestEnv(t0)
	post(t, env, admin(1), "a", "document", "1")
	if p := list(t, env, admin(1), ListEventsRequest{From: "2026-12-07T10:00:00Z", Tot: "2026-12-07T10:00:00Z"}); len(p.Items) != 1 {
		t.Fatalf("%+v", p)
	}
	if p := list(t, env, admin(1), ListEventsRequest{From: "2026-12-07T10:00:01Z"}); len(p.Items) != 0 {
		t.Fatalf("%+v", p)
	}
}

func TestChangeMethodsAreNotAllowed(t *testing.T) {
	env, ctx := NewTestEnv(t0), context.Background()
	_, e1 := struct{}{}, ReplaceEvent(ctx, env, admin(1), ReplaceEventRequest{ID: "x"})
	e2 := PatchEvent(ctx, env, admin(1), PatchEventRequest{ID: "x"})
	e3 := DeleteEvent(ctx, env, admin(1), DeleteEventRequest{ID: "x"})
	for _, err := range []error{e1, e2, e3} {
		if !errors.Is(err, ErrMethodNotAllowed) {
			t.Fatalf("%v", err)
		}
	}
}

func TestLoggerUsesSystemActorWithoutUser(t *testing.T) {
	env := NewTestEnv(t0)
	log := NewLogger(env)
	ctx := platform.WithTenant(WithMeta(context.Background(), "r9", "1.2.3.4"), platform.TenantContext{ID: 4})
	if err := log.Log(ctx, "tenant.block", "tenant", "4"); err != nil {
		t.Fatal(err)
	}
	if err := log.Log(platform.WithPrincipal(ctx, admin(4)), "user.create", "user", "5"); err != nil {
		t.Fatal(err)
	}
	p := list(t, env, admin(4), ListEventsRequest{})
	if len(p.Items) != 2 || p.Items[1].Actor != "system" || p.Items[1].RequestID != "r9" || p.Items[0].Actor != "7" {
		t.Fatalf("%+v", p.Items)
	}
}
