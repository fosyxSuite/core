package audit

import (
	"reflect"
	"sort"
	"strings"
	"time"
	"unicode/utf8"
)

// FieldDelta beschrijft één veldwijziging. Old en New zijn uitsluitend
// toegestane openbare scalaire waarden.
type FieldDelta struct {
	Field   string `json:"field"`
	Old     any    `json:"old,omitempty"`
	New     any    `json:"new,omitempty"`
	Changed bool   `json:"changed,omitempty"`
}

// HistoryEntry koppelt een wijziging aan de actor en het moment van opslag.
// ID is een UUIDv7 in tekstvorm, uniek per veldwijziging.
type HistoryEntry struct {
	ID         string    `json:"id"`
	Actor      string    `json:"actor"`
	OccurredAt time.Time `json:"occurred_at"`
	FieldDelta
}

// HistoryPage bevat de wijzigingen van één entiteit in oplopende volgorde.
type HistoryPage struct {
	Items []HistoryEntry `json:"items"`
	Next  string         `json:"next,omitempty"`
}

// HistoryQuery bevat de gevalideerde filters voor één entiteit.
type HistoryQuery struct {
	Entity   string
	EntityID string
	After    string
	Limit    int
}

// DiffFields vergelijkt twee expliciete projecties van de opgeslagen toestand.
// Toegestane velden zijn voor user: username, email, role, blocked; voor tenant:
// name, slug, domain, status. Accepteer alleen strings en booleans. Een ontbrekende
// zijde bij aanmaak of verwijdering blijft nil. Sla gelijke waarden over, behoud
// false en de lege string als waarden, en sorteer de regels op veldnaam.
//
// passwordChanged komt uitsluitend van een geslaagde actie die een nieuw
// wachtwoord heeft opgeslagen. Voeg dan voor user één regel met field=password
// en changed=true toe, zonder Old en New. Negeer alle andere velden en alle
// samengestelde waarden, ook als zij in de projectie zijn meegegeven.
func DiffFields(entity string, before, after map[string]any, passwordChanged bool) []FieldDelta {
	// Default to empty maps if nil
	if before == nil {
		before = map[string]any{}
	}
	if after == nil {
		after = map[string]any{}
	}

	// Allowed fields per entity
	allowed := map[string]bool{}
	switch entity {
	case "user":
		allowed = map[string]bool{
			"username": true,
			"email":    true,
			"role":     true,
			"blocked":  true,
		}
	case "tenant":
		allowed = map[string]bool{
			"name":   true,
			"slug":   true,
			"domain": true,
			"status": true,
		}
	}

	// Helper to check if a value is a string or bool
	isStringOrBool := func(v any) bool {
		switch v.(type) {
		case string, bool:
			return true
		default:
			return false
		}
	}

	// Map to collect changes
	changes := make(map[string]FieldDelta)

	// Add password change if applicable
	if entity == "user" && passwordChanged {
		changes["password"] = FieldDelta{Field: "password", Changed: true}
	}

	// Iterate over allowed fields
	for field := range allowed {
		beforeVal, beforeOk := before[field]
		afterVal, afterOk := after[field]

		// Skip if value is non-string/non-bool (and not nil)
		if beforeOk && beforeVal != nil && !isStringOrBool(beforeVal) {
			continue
		}
		if afterOk && afterVal != nil && !isStringOrBool(afterVal) {
			continue
		}

		switch {
		case beforeOk && afterOk:
			if reflect.DeepEqual(beforeVal, afterVal) {
				continue
			}
			changes[field] = FieldDelta{Field: field, Old: beforeVal, New: afterVal}
		case beforeOk && !afterOk:
			changes[field] = FieldDelta{Field: field, Old: beforeVal, New: nil}
		case !beforeOk && afterOk:
			changes[field] = FieldDelta{Field: field, Old: nil, New: afterVal}
		}
	}

	// Convert map to slice
	result := make([]FieldDelta, 0, len(changes))
	for _, d := range changes {
		result = append(result, d)
	}

	// Sort by field name
	sort.Slice(result, func(i, j int) bool {
		return result[i].Field < result[j].Field
	})

	return result
}

// ValidateHistoryQuery trimt entity, entityID en after. Entity ondersteunt
// user, tenant en license. EntityID is verplichte tekst van hooguit 200 tekens.
// After is leeg of een canonieke UUIDv7 in kleine letters. Limit nul gebruikt
// NormalizeLimit(0), overige waarden moeten tussen 1 en 100 liggen.
// Retourneer alle veldfouten samen onder hun querynamen.
func ValidateHistoryQuery(entity, entityID string, limit int, after string) (HistoryQuery, map[string]string) {
	// Valideer de getrimde historiefilters en verzamel alle veldfouten.
	q := HistoryQuery{
		Entity:   strings.TrimSpace(entity),
		EntityID: strings.TrimSpace(entityID),
		After:    strings.TrimSpace(after),
		Limit:    limit,
	}
	fields := make(map[string]string)

	switch q.Entity {
	case "user", "tenant", "license":
	default:
		fields["entity"] = "must be user, tenant or license"
	}
	switch {
	case q.EntityID == "":
		fields["entity_id"] = "is required"
	case utf8.RuneCountInString(q.EntityID) > 200:
		fields["entity_id"] = "must be at most 200 characters"
	}
	switch {
	case q.Limit == 0:
		q.Limit = NormalizeLimit(0)
	case q.Limit < 1 || q.Limit > 100:
		fields["limit"] = "must be between 1 and 100"
	}
	if q.After != "" && (!IsUUID(q.After) || q.After[14] != '7' ||
		!strings.ContainsRune("89ab", rune(q.After[19])) || q.After != strings.ToLower(q.After)) {
		fields["after"] = "must be a lowercase UUIDv7"
	}
	return q, fields
}

// PageHistory ontvangt maximaal limit+1 regels van dezelfde tenant en entiteit,
// oplopend op UUIDv7, exclusief de inkomende cursor. Geef hooguit limit regels.
// Alleen als er een extra regel is, is Next de ID van de laatst teruggegeven
// regel. Een lege pagina heeft een lege, niet-nil Items-slice. Wijzig rows niet.
func PageHistory(rows []HistoryEntry, limit int) HistoryPage {
	// Gebruik de extra regel uitsluitend om de volgende cursor te bepalen.
	if limit <= 0 || len(rows) == 0 {
		return HistoryPage{Items: []HistoryEntry{}}
	}
	if len(rows) > limit {
		return HistoryPage{Items: rows[:limit:limit], Next: rows[limit-1].ID}
	}
	return HistoryPage{Items: rows}
}
