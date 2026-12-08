package audit

import (
	"strings"
	"time"
)

// NormalizeLimit: n <= 0 geeft DefaultLimit (50), boven MaxLimit (200) wordt 200.
func NormalizeLimit(n int) int {
	if n <= 0 {
		return DefaultLimit
	}
	if n > MaxLimit {
		return MaxLimit
	}
	return n
}

// IsUUID is true voor de tekstvorm 8-4-4-4-12 met hexcijfers.
func IsUUID(s string) bool {
	if len(s) != 36 {
		return false
	}
	for i, c := range s {
		switch {
		case i == 8 || i == 13 || i == 18 || i == 23:
			if c != '-' {
				return false
			}
		case !(c >= '0' && c <= '9' || c >= 'a' && c <= 'f' || c >= 'A' && c <= 'F'):
			return false
		}
	}
	return true
}

// ParseTime leest een RFC3339-tijd en geeft hem in UTC.
func ParseTime(s string) (time.Time, error) {
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		return time.Time{}, err
	}
	return t.UTC(), nil
}

// BuildEventQuery bouwt de SELECT met ?-placeholders. tenant_id staat eerst, daarna (alleen gevuld, in vaste
// volgorde) id < ?, actor, action, entity, entity_id, occurred_at >= ?, occurred_at <= ?, op het eind
// ORDER BY id DESC LIMIT ? met NormalizeLimit(q.Limit) als laatste arg. Aantal ? == len(args).
func BuildEventQuery(tenantID string, q EventQuery) (string, []any) {
	where := []string{"tenant_id = ?"}
	args := []any{tenantID}
	add := func(cond string, v any) {
		where = append(where, cond)
		args = append(args, v)
	}
	for _, f := range []struct{ cond, val string }{
		{"id < ?", q.After}, {"actor = ?", q.Actor}, {"action = ?", q.Action},
		{"entity = ?", q.Entity}, {"entity_id = ?", q.EntityID},
	} {
		if f.val != "" {
			add(f.cond, f.val)
		}
	}
	if !q.From.IsZero() {
		add("occurred_at >= ?", q.From.UTC())
	}
	if !q.To.IsZero() {
		add("occurred_at <= ?", q.To.UTC())
	}
	sql := "SELECT id, tenant_id, actor, action, entity, entity_id, occurred_at, request_id, ip FROM audit_events WHERE " +
		strings.Join(where, " AND ") + " ORDER BY id DESC LIMIT ?"
	return sql, append(args, NormalizeLimit(q.Limit))
}
