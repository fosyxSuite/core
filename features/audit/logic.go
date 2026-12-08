package audit

import (
	"sort"
	"strings"
	"time"
)

var _ = time.Time{}

// ValidateEventInput controleert de body van POST. Geeft per veld een uitleg (veldnaam = JSON-naam), leeg als alles
// goed is. Na TrimSpace: action verplicht ("is required") en hoogstens 100 tekens ("must be at most 100 characters");
// entity hoogstens 100; entity_id hoogstens 200 (zelfde tekst). Entity en entity_id mogen leeg zijn.
func ValidateEventInput(in AuditEventInput) map[string]string {
	errs := make(map[string]string)

	action := strings.TrimSpace(in.Action)
	if action == "" {
		errs["action"] = "is required"
	} else if len(action) > 100 {
		errs["action"] = "must be at most 100 characters"
	}

	if in.Entity != "" {
		if len(in.Entity) > 100 {
			errs["entity"] = "must be at most 100 characters"
		}
	}

	if in.EntityID != "" {
		if len(in.EntityID) > 200 {
			errs["entity_id"] = "must be at most 200 characters"
		}
	}

	return errs
}

// ValidateEventQuery controleert en zet de queryparameters om naar EventQuery. Geeft (EventQuery, fields);
// bij een niet-lege fields is de EventQuery onbruikbaar. Regels: limit < 0 -> fields["limit"] = "must not be negative";
// anders Limit = NormalizeLimit(limit). after niet leeg en geen IsUUID -> fields["after"] = "must be a UUID".
// from en tot niet leeg: ParseTime; fout -> fields["from"] / fields["tot"] = "must be an RFC3339 time, e.g.
// 2026-12-07T10:00:00Z". Zijn beide gezet en tot < from -> fields["tot"] = "must not be before from".
// Actor, action, entity en entityID worden getrimd overgenomen (leeg = geen filter), elk hoogstens 200 tekens
// (anders fields[<naam>] = "must be at most 200 characters"; namen: actor, action, entity, entity_id).
func ValidateEventQuery(limit int, after, actor, action, entity, entityID, from, tot string) (EventQuery, map[string]string) {
	fields := map[string]string{}
	var q EventQuery
	if limit < 0 {
		fields["limit"] = "must not be negative"
	} else {
		q.Limit = NormalizeLimit(limit)
	}
	if after != "" {
		if !IsUUID(after) {
			fields["after"] = "must be a UUID"
		} else {
			q.After = after
		}
	}
	const timeMsg = "must be an RFC3339 time, e.g. 2026-12-07T10:00:00Z"
	fromSet, toSet := false, false
	if from != "" {
		t, err := ParseTime(from)
		if err != nil {
			fields["from"] = timeMsg
		} else {
			q.From = t
			fromSet = true
		}
	}
	if tot != "" {
		t, err := ParseTime(tot)
		if err != nil {
			fields["tot"] = timeMsg
		} else {
			q.To = t
			toSet = true
		}
	}
	if fromSet && toSet && q.To.Before(q.From) {
		fields["tot"] = "must not be before from"
	}
	trim := func(name, v string) string {
		v = strings.TrimSpace(v)
		if len([]rune(v)) > 200 {
			fields[name] = "must be at most 200 characters"
		}
		return v
	}
	q.Actor = trim("actor", actor)
	q.Action = trim("action", action)
	q.Entity = trim("entity", entity)
	q.EntityID = trim("entity_id", entityID)
	return q, fields
}

// FilterEvents (geheugenopslag): houdt de regels over die aan q voldoen (After: id < After; Actor, Action, Entity,
// EntityID gelijk als gevuld; From: OccurredAt >= From; To: OccurredAt <= To) en sorteert op ID aflopend.
// Geeft een nieuwe, niet-nil slice; de invoer blijft ongewijzigd. Limiet wordt hier NIET toegepast.
func FilterEvents(events []AuditEvent, q EventQuery) []AuditEvent {
	// Create a new slice to hold filtered events
	filtered := make([]AuditEvent, 0, len(events))
	for _, e := range events {
		// After filter: keep only events with ID < q.After
		if q.After != "" && e.ID >= q.After {
			continue
		}
		// Actor filter
		if q.Actor != "" && e.Actor != q.Actor {
			continue
		}
		// Action filter
		if q.Action != "" && e.Action != q.Action {
			continue
		}
		// Entity filter
		if q.Entity != "" && e.Entity != q.Entity {
			continue
		}
		// EntityID filter
		if q.EntityID != "" && e.EntityID != q.EntityID {
			continue
		}
		// From filter: OccurredAt >= q.From
		if !q.From.IsZero() && e.OccurredAt.Before(q.From) {
			continue
		}
		// To filter: OccurredAt <= q.To
		if !q.To.IsZero() && e.OccurredAt.After(q.To) {
			continue
		}
		filtered = append(filtered, e)
	}
	// Sort by ID descending
	sort.Slice(filtered, func(i, j int) bool {
		return filtered[i].ID > filtered[j].ID
	})
	return filtered
}

// PageEvents maakt de pagina uit regels die al nieuwste-eerst staan en hoogstens limit+1 lang zijn. Zijn het er meer
// dan limit: Items = de eerste limit, Next = ID van het laatste item in Items. Anders Items = alle regels en Next = "".
// Items is nooit nil.
func PageEvents(events []AuditEvent, limit int) EventPage {
	// Ensure Items is never nil
	items := []AuditEvent{}
	next := ""

	if limit <= 0 {
		// No items to return
		return EventPage{Items: items, Next: next}
	}

	if len(events) == 0 {
		return EventPage{Items: items, Next: next}
	}

	if len(events) > limit {
		items = events[:limit]
		next = events[limit-1].ID
	} else {
		items = events
	}

	return EventPage{Items: items, Next: next}
}
