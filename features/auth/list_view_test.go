package auth

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestListUsersOverHTTPHasEmailAndBlockedNoHash(t *testing.T) {
	a := newAPI(t)
	admin := a.token("boss", "AdminWachtwoord1!")
	body := `{"username":"jan","email":"jan@example.com","password":"Geheim12345!","role":"user"}`
	if rec := a.call("POST", "/api/v1/users", admin, body); rec.Code != 201 {
		t.Fatalf("create: %d", rec.Code)
	}
	rec := a.call("GET", "/api/v1/users", admin, "")
	if rec.Code != 200 || strings.Contains(strings.ToLower(rec.Body.String()), "password") {
		t.Fatalf("lijst: %d %s", rec.Code, rec.Body.String())
	}
	var page struct {
		Items []map[string]any `json:"items"`
		Total int              `json:"total"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &page); err != nil || len(page.Items) < 3 || page.Total < 3 {
		t.Fatalf("lijst: %v %s", err, rec.Body.String())
	}
	for _, m := range page.Items {
		if _, ok := m["email"]; !ok {
			t.Errorf("email ontbreekt: %v", m)
		}
		if _, ok := m["blocked"].(bool); !ok {
			t.Errorf("blocked ontbreekt: %v", m)
		}
	}
}
