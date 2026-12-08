package events

import (
	"encoding/json"
	"errors"
	"time"
)

// SpecVersion is de CloudEvents-versie die we gebruiken.
const SpecVersion = "1.0"

// TopicPrefix is het eerste deel van elk onderwerp.
const TopicPrefix = "fosyx"

// DefaultContentType is de standaardwaarde van datacontenttype.
const DefaultContentType = "application/json"

// ErrInvalid is de basisfout voor elke validatiefout in dit pakket (gebruik errors.Is).
var ErrInvalid = errors.New("events: invalid")

// Event is een CloudEvents 1.0-bericht in JSON-structuur, met de extensie tenantid.
type Event struct {
	SpecVersion     string          `json:"specversion"`
	ID              string          `json:"id"`
	Source          string          `json:"source"`
	Type            string          `json:"type"`
	Subject         string          `json:"subject,omitempty"`
	Time            time.Time       `json:"time"`
	DataContentType string          `json:"datacontenttype,omitempty"`
	Data            json.RawMessage `json:"data,omitempty"`
	TenantID        string          `json:"tenantid"`
}

// NewEventInput is de invoer van NewEvent.
type NewEventInput struct {
	Source          string
	Type            string
	Subject         string
	DataContentType string // leeg = DefaultContentType zodra Data gevuld is
	Data            json.RawMessage
	TenantID        string
}

// Topic zijn de delen van een onderwerp fosyx.<tenant>.<app>.<entiteit>.<actie>.
type Topic struct {
	Tenant string
	App    string
	Entity string
	Action string
}
