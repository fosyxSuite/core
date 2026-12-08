package audit

import (
	"encoding/json"
	"reflect"
	"testing"
)

func TestDiffFieldsUsesStoredValuesAndMasksSecrets(t *testing.T) {
	tests := []struct {
		name            string
		entity          string
		before, after   map[string]any
		passwordChanged bool
		want            []FieldDelta
	}{
		{
			name:   "role and password change with unrelated secrets",
			entity: "user",
			before: map[string]any{
				"role": "user", "email": "same@example.org",
				"password": "old-secret", "password_hash": "old-hash",
			},
			after: map[string]any{
				"role": "admin", "email": "same@example.org",
				"password": "new-secret", "password_hash": "new-hash",
				"token": "new-token",
			},
			passwordChanged: true,
			want: []FieldDelta{
				{Field: "password", Changed: true},
				{Field: "role", Old: "user", New: "admin"},
			},
		},
		{
			name:   "unblocking retains false",
			entity: "user",
			before: map[string]any{"blocked": true},
			after:  map[string]any{"blocked": false},
			want:   []FieldDelta{{Field: "blocked", Old: true, New: false}},
		},
		{
			name:   "empty domain is a stored value",
			entity: "tenant",
			before: map[string]any{"domain": "example.org"},
			after:  map[string]any{"domain": ""},
			want:   []FieldDelta{{Field: "domain", Old: "example.org", New: ""}},
		},
		{
			name:   "tenant creation has no previous status",
			entity: "tenant",
			after:  map[string]any{"status": "active"},
			want:   []FieldDelta{{Field: "status", New: "active"}},
		},
		{
			name:   "user deletion has no new role",
			entity: "user",
			before: map[string]any{"role": "user"},
			want:   []FieldDelta{{Field: "role", Old: "user"}},
		},
		{
			name:   "raw credentials and nested objects are ignored",
			entity: "user",
			after: map[string]any{
				"password": "secret", "token": "token",
				"email": map[string]any{"secret": "nested"},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := DiffFields(tt.entity, tt.before, tt.after, tt.passwordChanged)
			if len(got) != len(tt.want) {
				t.Fatalf("got %d changes, want %d", len(got), len(tt.want))
			}
			for i, want := range tt.want {
				if !reflect.DeepEqual(got[i], want) {
					t.Fatalf("change %d differs for field %q", i, want.Field)
				}
			}
		})
	}
}

func TestPasswordChangeJSONOnlyContainsFieldAndChanged(t *testing.T) {
	changes := DiffFields("user", nil, nil, true)
	if len(changes) != 1 {
		t.Fatalf("got %d changes, want one", len(changes))
	}
	b, err := json.Marshal(changes[0])
	if err != nil {
		t.Fatal(err)
	}
	if string(b) != `{"field":"password","changed":true}` {
		t.Fatal("password change must contain only field and changed")
	}
}

const (
	historyID1 = "0193a26b-0000-7000-8000-000000000001"
	historyID2 = "0193a26b-0000-7000-8000-000000000002"
)

func TestValidateHistoryQueryReportsInvalidFields(t *testing.T) {
	tests := []struct {
		name, entity, entityID, after string
		limit                         int
		wantFields                    []string
	}{
		{"missing entity", "", historyID1, "", 1, []string{"entity"}},
		{"missing ID", "user", " ", "", 1, []string{"entity_id"}},
		{"invalid values", "other", historyID1, "invalid", 101, []string{"entity", "after", "limit"}},
		{"negative limit", "user", historyID1, "", -1, []string{"limit"}},
		{"valid cursor", "user", historyID1, historyID2, 1, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			q, fields := ValidateHistoryQuery(tt.entity, tt.entityID, tt.limit, tt.after)
			if len(fields) != len(tt.wantFields) {
				t.Fatalf("got errors %v, want fields %v", fields, tt.wantFields)
			}
			for _, name := range tt.wantFields {
				if fields[name] == "" {
					t.Errorf("missing error for %q", name)
				}
			}
			if len(fields) == 0 && (q.Entity != tt.entity || q.EntityID != tt.entityID ||
				q.After != tt.after || q.Limit != tt.limit) {
				t.Fatalf("unexpected query %+v", q)
			}
		})
	}
}

func TestPageHistoryUsesLastVisibleIDAndHasNoTotal(t *testing.T) {
	rows := []HistoryEntry{{ID: historyID1}, {ID: historyID2}}
	tests := []struct {
		name string
		rows []HistoryEntry
		want []HistoryEntry
		next string
	}{
		{"first page", rows, rows[:1], historyID1},
		{"last page", rows[1:], rows[1:], ""},
		{"empty page", nil, []HistoryEntry{}, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			page := PageHistory(tt.rows, 1)
			if !reflect.DeepEqual(page.Items, tt.want) || page.Next != tt.next {
				t.Fatalf("unexpected page %+v", page)
			}
			b, err := json.Marshal(page)
			if err != nil {
				t.Fatal(err)
			}
			var fields map[string]json.RawMessage
			if err := json.Unmarshal(b, &fields); err != nil {
				t.Fatal(err)
			}
			for name := range fields {
				if name != "items" && name != "next" {
					t.Errorf("unexpected response field %q", name)
				}
			}
		})
	}
}
