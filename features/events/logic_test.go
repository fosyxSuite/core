package events

import (
	"bytes"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"
)

var t0 = time.Date(2026, 12, 7, 10, 0, 0, 0, time.UTC)

func goodInput() NewEventInput {
	return NewEventInput{Source: "/fosyx/platform", Type: "user.created", TenantID: "acme"}
}

func TestNewEventHasSpecversionIDTimeAndTenant(t *testing.T) {
	e, err := NewEvent(goodInput(), t0, "abc123")
	if err != nil {
		t.Fatal(err)
	}
	if e.SpecVersion != "1.0" || e.ID != "abc123" || !e.Time.Equal(t0) || e.TenantID != "acme" {
		t.Fatalf("event onjuist: %+v", e)
	}
}

func TestNewEventDefaultsContentTypeWhenDataPresent(t *testing.T) {
	in := goodInput()
	in.Data = json.RawMessage(`{"a":1}`)
	e, err := NewEvent(in, t0, "x")
	if err != nil || e.DataContentType != DefaultContentType {
		t.Fatalf("got %+v, %v", e, err)
	}
}

func TestNewEventIDIsUniquePerReaderContent(t *testing.T) {
	a, err1 := NewEventID(bytes.NewReader(bytes.Repeat([]byte{1}, 16)))
	b, err2 := NewEventID(bytes.NewReader(bytes.Repeat([]byte{2}, 16)))
	if err1 != nil || err2 != nil || a == b || len(a) != 32 {
		t.Fatalf("a=%q b=%q %v %v", a, b, err1, err2)
	}
	if a != strings.Repeat("01", 16) {
		t.Fatalf("hex onjuist: %q", a)
	}
}

func TestNewEventIDShortReaderFails(t *testing.T) {
	if _, err := NewEventID(bytes.NewReader([]byte{1, 2})); err == nil {
		t.Fatal("verwacht fout")
	}
}

func TestNewEventWithoutTypeOrSourceIsValidationError(t *testing.T) {
	cases := map[string]func(*NewEventInput){
		"type":   func(i *NewEventInput) { i.Type = "" },
		"source": func(i *NewEventInput) { i.Source = "  " },
	}
	for field, mod := range cases {
		in := goodInput()
		mod(&in)
		_, err := NewEvent(in, t0, "id1")
		if !errors.Is(err, ErrInvalid) || !strings.Contains(err.Error(), field) {
			t.Errorf("%s: err = %v", field, err)
		}
	}
}

func TestValidateEventReportsAllMissingFields(t *testing.T) {
	err := ValidateEvent(Event{})
	if !errors.Is(err, ErrInvalid) {
		t.Fatalf("err = %v", err)
	}
	for _, f := range []string{"specversion", "id", "source", "type", "tenantid", "time"} {
		if !strings.Contains(err.Error(), f) {
			t.Errorf("melding noemt %s niet: %v", f, err)
		}
	}
}

func TestValidateEventRejectsBadTenantAndVersion(t *testing.T) {
	e, _ := NewEvent(goodInput(), t0, "i")
	e.TenantID = "ac.me"
	if !errors.Is(ValidateEvent(e), ErrInvalid) {
		t.Error("tenant met punt moet falen")
	}
	e.TenantID = "acme"
	e.SpecVersion = "0.3"
	if !errors.Is(ValidateEvent(e), ErrInvalid) {
		t.Error("verkeerde specversion moet falen")
	}
}

func TestBuildTopicAndParseBack(t *testing.T) {
	want := Topic{Tenant: "acme", App: "platform", Entity: "user", Action: "created"}
	s, err := BuildTopic(want)
	if err != nil || s != "fosyx.acme.platform.user.created" {
		t.Fatalf("s=%q err=%v", s, err)
	}
	got, err := ParseTopic(s)
	if err != nil || got != want {
		t.Fatalf("got=%+v err=%v", got, err)
	}
}

func TestTopicRejectsDotOrSpaceInTenant(t *testing.T) {
	for _, tenant := range []string{"ac.me", "ac me", "", "ACME", "ac_me"} {
		_, err := BuildTopic(Topic{Tenant: tenant, App: "platform", Entity: "user", Action: "created"})
		if !errors.Is(err, ErrInvalid) {
			t.Errorf("tenant %q: err = %v", tenant, err)
		}
	}
}

func TestBuildTopicRejectsBadOtherParts(t *testing.T) {
	bad := []Topic{
		{"acme", "pl atform", "user", "created"},
		{"acme", "platform", "us.er", "created"},
		{"acme", "platform", "user", ""},
	}
	for _, tp := range bad {
		if _, err := BuildTopic(tp); !errors.Is(err, ErrInvalid) {
			t.Errorf("%+v: err = %v", tp, err)
		}
	}
}

func TestParseTopicErrors(t *testing.T) {
	bad := []string{
		"", "fosyx.acme.platform.user", "fosyx.acme.platform.user.created.extra",
		"other.acme.platform.user.created", "fosyx.ac me.platform.user.created",
		"fosyx..platform.user.created", "fosyx.Acme.platform.user.created",
	}
	for _, s := range bad {
		if _, err := ParseTopic(s); !errors.Is(err, ErrInvalid) {
			t.Errorf("%q: err = %v", s, err)
		}
	}
}

func TestValidToken(t *testing.T) {
	cases := map[string]bool{
		"acme": true, "a-b-9": true, "0": true, "": false, "a.b": false,
		"a b": false, "A": false, "é": false, "a_b": false,
	}
	for s, want := range cases {
		if got := ValidToken(s); got != want {
			t.Errorf("ValidToken(%q) = %v", s, got)
		}
	}
}

func TestMarshalUnmarshalRoundTripUsesCloudEventsNames(t *testing.T) {
	in := goodInput()
	in.Subject = "user-1"
	in.Data = json.RawMessage(`{"name":"jan"}`)
	e, _ := NewEvent(in, t0, "id9")
	raw, err := MarshalEvent(e)
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	if err := json.Unmarshal(raw, &m); err != nil {
		t.Fatal(err)
	}
	for _, k := range []string{"specversion", "id", "source", "type", "subject", "time", "datacontenttype", "data", "tenantid"} {
		if _, ok := m[k]; !ok {
			t.Errorf("sleutel %s ontbreekt in %s", k, raw)
		}
	}
	back, err := UnmarshalEvent(raw)
	if err != nil || back.ID != "id9" || back.TenantID != "acme" || !back.Time.Equal(t0) {
		t.Fatalf("back=%+v err=%v", back, err)
	}
}

func TestMarshalInvalidAndUnmarshalGarbageFail(t *testing.T) {
	if _, err := MarshalEvent(Event{}); !errors.Is(err, ErrInvalid) {
		t.Errorf("marshal: %v", err)
	}
	if _, err := UnmarshalEvent([]byte("{niet json")); !errors.Is(err, ErrInvalid) {
		t.Errorf("garbage: %v", err)
	}
	if _, err := UnmarshalEvent([]byte(`{"specversion":"1.0"}`)); !errors.Is(err, ErrInvalid) {
		t.Errorf("onvolledig: %v", err)
	}
}
