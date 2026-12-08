package logs

import (
	"bytes"
	"encoding/json"
	"math"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

// ValidateEntry zet de invoer om naar een LogEntry. Regels: Time verplicht en geldig RFC 3339 (time.Parse met
// time.RFC3339, zonder trim; fracties van seconden zijn toegestaan), het resultaat wordt UTC; Source en Text mogen
// niet leeg zijn en niet alleen uit witruimte bestaan (strings.TrimSpace). Source en Text worden verder
// ONGEWIJZIGD bewaard. Fouten per veld in de map met sleutel "time", "source" of "text" en een tekst als
// "is required" (leeg), "must be RFC 3339" (ongeldig tijdstip) of "must not be blank" (alleen witruimte of leeg
// bij source/text). Bij fouten is de LogEntry de nulwaarde. Geen fouten: nil-map of lege map.
func ValidateEntry(in LogInput) (LogEntry, map[string]string) {
	fields := map[string]string{}

	var t time.Time
	if in.Time == "" {
		fields["time"] = "is required"
	} else if parsed, err := time.Parse(time.RFC3339, in.Time); err != nil {
		fields["time"] = "must be RFC 3339"
	} else {
		t = parsed.UTC()
	}

	if strings.TrimSpace(in.Source) == "" {
		fields["source"] = "must not be blank"
	}
	if strings.TrimSpace(in.Text) == "" {
		fields["text"] = "must not be blank"
	}

	if len(fields) > 0 {
		return LogEntry{}, fields
	}
	return LogEntry{Time: t, Source: in.Source, Text: in.Text}, nil
}

// ValidateSearch zet de zoekparameters om. from en until zijn leeg (geen grens) of RFC 3339 (anders sleutel "from"
// resp. "until" met "must be RFC 3339"). Zijn beide gezet en from >= until: sleutel "from" met
// "must be earlier than until". Tijden worden UTC. source en text komen ongewijzigd in de LogQuery (leeg = geen filter).
func ValidateSearch(from, until, source, text string) (LogQuery, map[string]string) {
	q := LogQuery{Source: source, Text: text}
	fields := map[string]string{}
	hasFrom, hasUntil := false, false
	if from != "" {
		t, err := time.Parse(time.RFC3339, from)
		if err != nil {
			fields["from"] = "must be RFC 3339"
		} else {
			q.From = t.UTC()
			hasFrom = true
		}
	}
	if until != "" {
		t, err := time.Parse(time.RFC3339, until)
		if err != nil {
			fields["until"] = "must be RFC 3339"
		} else {
			q.Until = t.UTC()
			hasUntil = true
		}
	}
	if hasFrom && hasUntil && !q.From.Before(q.Until) {
		fields["from"] = "must be earlier than until"
	}
	return q, fields
}

// MatchEntry is true als e aan alle filters van q voldoet: Time >= From (alleen als From gezet), Time < Until (alleen
// als Until gezet), Source exact gelijk (alleen als q.Source niet leeg is; hoofdlettergevoelig) en q.Text als deel van
// e.Text, hoofdletterongevoelig (alleen als q.Text niet leeg is).
func MatchEntry(e LogEntry, q LogQuery) bool {
	if !q.From.IsZero() && e.Time.Before(q.From) {
		return false
	}
	if !q.Until.IsZero() && !e.Time.Before(q.Until) {
		return false
	}
	if q.Source != "" && e.Source != q.Source {
		return false
	}
	if q.Text != "" && !strings.Contains(strings.ToLower(e.Text), strings.ToLower(q.Text)) {
		return false
	}
	return true
}

// SelectEntries geeft de regels die MatchEntry doorlaten, gesorteerd op Time oplopend (stabiel: gelijke tijd blijft in
// invoervolgorde). Het resultaat is nooit nil (leeg stuk zonder treffers). De invoer wordt niet gewijzigd.
func SelectEntries(entries []LogEntry, q LogQuery) []LogEntry {
	out := make([]LogEntry, 0, len(entries))
	for _, e := range entries {
		if MatchEntry(e, q) {
			out = append(out, e)
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		return out[i].Time.Before(out[j].Time)
	})
	return out
}

// Expired is true als de regel op tijdstip now verlopen is: days >= 1 en entryTime <= now - days*24u (een regel van
// precies `days` dagen oud is dus verlopen). days < 1 betekent: nooit verlopen.
func Expired(entryTime, now time.Time, days int) bool {
	if days < 1 {
		return false
	}
	// Voorkom overflow van time.Duration; zo'n bewaartermijn is langer dan elke realistische regel oud.
	const maxDays = int(math.MaxInt64 / int64(24*time.Hour))
	if days > maxDays {
		return false
	}
	cutoff := now.Add(-time.Duration(days) * 24 * time.Hour)
	return !entryTime.After(cutoff)
}

// FilterDayFiles geeft uit names de dagbestanden ("YYYY-MM-DD.jsonl", zie DayFileName) waarvan de UTC-dag
// [dag, dag+24u) overlapt met [from, until). Een nul-tijd is een open grens. Andere namen (tmp-bestanden,
// "retention", verkeerde datum) worden genegeerd. Resultaat oplopend op naam en nooit nil.
func FilterDayFiles(names []string, from, until time.Time) []string {
	out := []string{}
	for _, n := range names {
		if !strings.HasSuffix(n, dayFileExt) {
			continue
		}
		day, err := time.Parse("2006-01-02", strings.TrimSuffix(n, dayFileExt))
		if err != nil || DayFileName(day) != n {
			continue
		}
		start := day
		end := day.Add(24 * time.Hour)
		if !from.IsZero() && !end.After(from) {
			continue
		}
		if !until.IsZero() && !start.Before(until) {
			continue
		}
		out = append(out, n)
	}
	sort.Strings(out)
	return out
}

// ParseRetentionDays leest een bewaartermijn in dagen uit raw (spaties en regeleinden rond het getal worden
// genegeerd). Leeg, geen geheel getal of < 1: def.
func ParseRetentionDays(raw string, def int) int {
	days, err := strconv.Atoi(strings.TrimSpace(raw))
	if err != nil || days < 1 {
		return def
	}
	return days
}

// WithinLimit is true als used+add <= max. max <= 0 betekent onbeperkt (altijd true).
func WithinLimit(used, add, max int64) bool {
	if max <= 0 {
		return true
	}
	return used+add <= max
}

// ParseLines leest de inhoud van een dagbestand: één JSON-object (LogEntry) per regel. Lege regels, ongeldige JSON
// (bv. een afgebroken laatste regel na een crash), regels zonder tijd (nul-tijd) of met lege source worden
// overgeslagen. Tijden worden UTC. Volgorde blijft zoals in het bestand. Nooit nil.
func ParseLines(data []byte) []LogEntry {
	out := []LogEntry{}
	for _, line := range bytes.Split(data, []byte("\n")) {
		line = bytes.TrimSpace(line)
		if len(line) == 0 {
			continue
		}
		var e LogEntry
		if err := json.Unmarshal(line, &e); err != nil {
			continue
		}
		if e.Time.IsZero() || e.Source == "" {
			continue
		}
		e.Time = e.Time.UTC()
		out = append(out, e)
	}
	return out
}

// SafeTenant is true als s een veilige mapnaam is: 1 tot en met 64 tekens uit A-Z, a-z, 0-9, '_' en '-'.
func SafeTenant(s string) bool {
	if len(s) < 1 || len(s) > 64 {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c >= 'A' && c <= 'Z', c >= 'a' && c <= 'z', c >= '0' && c <= '9', c == '_', c == '-':
		default:
			return false
		}
	}
	return true
}

// ConfigFromEnv leest de configuratie uit getenv: LOG_DIR (standaard filepath.Join(DATA_DIR, "logs"); is DATA_DIR
// leeg: filepath.Join("data", "logs")), LOG_RETENTION_DAYS (ParseRetentionDays met DefaultRetentionDays) en
// LOG_MAX_BYTES (geheel getal > 0, anders DefaultMaxBytes).
func ConfigFromEnv(getenv func(string) string) DiskConfig {
	dir := getenv("LOG_DIR")
	if dir == "" {
		if data := getenv("DATA_DIR"); data != "" {
			dir = filepath.Join(data, "logs")
		} else {
			dir = filepath.Join("data", "logs")
		}
	}

	days := ParseRetentionDays(getenv("LOG_RETENTION_DAYS"), DefaultRetentionDays)

	maxBytes := DefaultMaxBytes
	if n, err := strconv.ParseInt(strings.TrimSpace(getenv("LOG_MAX_BYTES")), 10, 64); err == nil && n > 0 {
		maxBytes = n
	}

	return DiskConfig{
		Dir:         dir,
		DefaultDays: days,
		MaxBytes:    maxBytes,
	}
}
