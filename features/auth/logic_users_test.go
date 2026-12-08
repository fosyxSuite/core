package auth

import (
	"errors"
	"strings"
	"testing"
)

func TestFieldErrorIsValidationAndNamesField(t *testing.T) {
	err := error(FieldError{Fields: map[string]string{"new_password": "is required"}})
	if !errors.Is(err, ErrValidation) {
		t.Error("FieldError moet ErrValidation zijn")
	}
	if !strings.Contains(err.Error(), "new_password") || strings.Contains(err.Error(), ErrValidation.Error()) {
		t.Errorf("melding: %q", err.Error())
	}
}

func TestValidatePasswordChange(t *testing.T) {
	cases := []struct {
		name string
		in   ChangePasswordInput
		want map[string]string
	}{
		{"geldig", ChangePasswordInput{"oud", "NieuwWachtwoord123!"}, map[string]string{}},
		{"alles leeg", ChangePasswordInput{}, map[string]string{"current_password": "is required", "new_password": "is required"}},
		{"te kort", ChangePasswordInput{"oud", "kort"}, map[string]string{"new_password": "must be at least 12 characters"}},
		{"te lang", ChangePasswordInput{"oud", strings.Repeat("a", 201)}, map[string]string{"new_password": "is too long"}},
		{"gelijk", ChangePasswordInput{"AlGelijkWachtwoord1", "AlGelijkWachtwoord1"}, map[string]string{"new_password": "must differ from current_password"}},
		{"huidig leeg", ChangePasswordInput{"", "NieuwWachtwoord123!"}, map[string]string{"current_password": "is required"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := ValidatePasswordChange(c.in)
			if got == nil || len(got) != len(c.want) {
				t.Fatalf("kreeg %v, wil %v", got, c.want)
			}
			for k, v := range c.want {
				if got[k] != v {
					t.Errorf("%s: kreeg %q, wil %q", k, got[k], v)
				}
			}
		})
	}
}

func TestValidatePaging(t *testing.T) {
	cases := []struct {
		name          string
		limit, offset int
		wantL, wantO  int
		badField      string
	}{
		{"standaard", 0, 0, DefaultListLimit, 0, ""},
		{"eigen waarden", 10, 20, 10, 20, ""},
		{"maximum", 200, 0, 200, 0, ""},
		{"limit te groot", 201, 0, 0, 0, "limit"},
		{"limit negatief", -1, 0, 0, 0, "limit"},
		{"offset negatief", 5, -1, 0, 0, "offset"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			l, o, f := ValidatePaging(c.limit, c.offset)
			if f == nil {
				t.Fatal("fields mag niet nil zijn")
			}
			if c.badField != "" {
				if f[c.badField] == "" {
					t.Errorf("verwacht fout bij %s, kreeg %v", c.badField, f)
				}
				return
			}
			if len(f) != 0 || l != c.wantL || o != c.wantO {
				t.Errorf("kreeg %d %d %v", l, o, f)
			}
		})
	}
}
