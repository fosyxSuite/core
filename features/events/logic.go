package events

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"time"
)

// NewEventID leest 16 bytes uit r en geeft ze als 32 kleine hex-tekens.
// Te weinig bytes of een leesfout: geef die fout terug (verpakt, niet leeg).
func NewEventID(r io.Reader) (string, error) {
	const n = 16
	buf := make([]byte, n)
	_, err := io.ReadFull(r, buf)
	if err != nil {
		return "", fmt.Errorf("read event id: %w", err)
	}
	return hex.EncodeToString(buf), nil
}

// ValidToken meldt of s een geldig onderwerpdeel is: niet leeg en alleen tekens a-z, 0-9 en '-'.
// Punt, spatie, hoofdletter en alle andere tekens zijn ongeldig.
func ValidToken(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '-' {
			continue
		}
		return false
	}
	return true
}

// BuildTopic bouwt "fosyx.<tenant>.<app>.<entiteit>.<actie>".
// Elk deel moet ValidToken zijn; anders een fout die ErrInvalid omvat en het ongeldige deel noemt.
func BuildTopic(t Topic) (string, error) {
	parts := []struct{ name, val string }{
		{"tenant", t.Tenant}, {"app", t.App}, {"entity", t.Entity}, {"action", t.Action},
	}
	out := []string{TopicPrefix}
	for _, p := range parts {
		if !ValidToken(p.val) {
			return "", fmt.Errorf("%w: %s %q", ErrInvalid, p.name, p.val)
		}
		out = append(out, p.val)
	}
	return strings.Join(out, "."), nil
}

// ParseTopic is het omgekeerde van BuildTopic: precies 5 delen gescheiden door '.', het eerste is "fosyx",
// de overige vier moeten ValidToken zijn. Anders een fout die ErrInvalid omvat.
func ParseTopic(s string) (Topic, error) {
	p := strings.Split(s, ".")
	if len(p) != 5 || p[0] != TopicPrefix {
		return Topic{}, fmt.Errorf("%w: topic %q", ErrInvalid, s)
	}
	t := Topic{Tenant: p[1], App: p[2], Entity: p[3], Action: p[4]}
	if _, err := BuildTopic(t); err != nil {
		return Topic{}, err
	}
	return t, nil
}

// ValidateEvent controleert een event en noemt alle ontbrekende velden; fout omvat ErrInvalid.
func ValidateEvent(e Event) error {
	var bad []string
	if e.SpecVersion != SpecVersion {
		bad = append(bad, "specversion")
	}
	if strings.TrimSpace(e.ID) == "" {
		bad = append(bad, "id")
	}
	if strings.TrimSpace(e.Source) == "" {
		bad = append(bad, "source")
	}
	if strings.TrimSpace(e.Type) == "" {
		bad = append(bad, "type")
	}
	if strings.TrimSpace(e.TenantID) == "" || !ValidToken(e.TenantID) {
		bad = append(bad, "tenantid")
	}
	if e.Time.IsZero() {
		bad = append(bad, "time")
	}
	if len(bad) > 0 {
		return fmt.Errorf("%w: %s", ErrInvalid, strings.Join(bad, ", "))
	}
	return nil
}

// NewEvent maakt een event en valideert het; bij een fout een lege Event en die fout.
func NewEvent(in NewEventInput, now time.Time, id string) (Event, error) {
	e := Event{
		SpecVersion:     SpecVersion,
		ID:              id,
		Source:          in.Source,
		Type:            in.Type,
		Subject:         in.Subject,
		Time:            now.UTC(),
		DataContentType: in.DataContentType,
		Data:            in.Data,
		TenantID:        in.TenantID,
	}
	if len(e.Data) > 0 && e.DataContentType == "" {
		e.DataContentType = DefaultContentType
	}
	if err := ValidateEvent(e); err != nil {
		return Event{}, err
	}
	return e, nil
}

// MarshalEvent valideert e en geeft de CloudEvents-JSON. Ongeldig: fout met ErrInvalid, geen JSON.
func MarshalEvent(e Event) ([]byte, error) {
	if err := ValidateEvent(e); err != nil {
		return nil, err
	}
	return json.Marshal(e)
}

// UnmarshalEvent leest JSON naar een Event en valideert het. Fout omvat ErrInvalid.
func UnmarshalEvent(raw []byte) (Event, error) {
	var e Event
	if err := json.Unmarshal(raw, &e); err != nil {
		return Event{}, fmt.Errorf("%w: json: %v", ErrInvalid, err)
	}
	if err := ValidateEvent(e); err != nil {
		return Event{}, err
	}
	return e, nil
}
