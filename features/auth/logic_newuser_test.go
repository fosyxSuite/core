package auth

import (
	"strings"
	"testing"
	"time"
)

func TestIsValidEmail(t *testing.T) {
	cases := map[string]bool{
		"jan@example.com":                   true,
		"a.b+c@sub.ex.org":                  true,
		"geen-email":                        false,
		"":                                  false,
		"@example.com":                      false,
		"jan@":                              false,
		"jan@example":                       false,
		"jan@@example.com":                  false,
		"jan@.example.com":                  false,
		"jan@example.com.":                  false,
		"ja n@example.com":                  false,
		"jan@exa mple.com":                  false,
		strings.Repeat("a", 250) + "@x.com": false,
	}
	for in, want := range cases {
		if got := IsValidEmail(in); got != want {
			t.Errorf("IsValidEmail(%q) = %v, wil %v", in, got, want)
		}
	}
}

func TestNormalizeEmail(t *testing.T) {
	if got := NormalizeEmail("  Jan@Example.COM "); got != "jan@example.com" {
		t.Errorf("kreeg %q", got)
	}
}

func TestValidateNewUser(t *testing.T) {
	good := CreateUserInput{Username: "jan", Email: "jan@example.com", Password: "Geheim12345!", Role: "user"}
	long := good
	long.Username = strings.Repeat("x", 101)
	short := good
	short.Username = "ab"
	spaced := good
	spaced.Username = "j an"
	shortPw := good
	shortPw.Password = "kort"
	longPw := good
	longPw.Password = strings.Repeat("p", 201)
	cases := []struct {
		name string
		in   CreateUserInput
		want map[string]string
	}{
		{"geldig", good, map[string]string{}},
		{"alles fout", CreateUserInput{Username: "", Email: "geen-email", Role: "baas"}, map[string]string{
			"username": "is required", "email": "must be a valid email address",
			"password": "is required", "role": "must be admin or user"}},
		{"te lang", long, map[string]string{"username": "must be between 3 and 100 characters"}},
		{"te kort", short, map[string]string{"username": "must be between 3 and 100 characters"}},
		{"spatie", spaced, map[string]string{"username": "must not contain spaces"}},
		{"wachtwoord kort", shortPw, map[string]string{"password": "must be at least 12 characters"}},
		{"wachtwoord lang", longPw, map[string]string{"password": "is too long"}},
	}
	for _, c := range cases {
		got := ValidateNewUser(c.in)
		if got == nil || len(got) != len(c.want) {
			t.Errorf("%s: kreeg %v, wil %v", c.name, got, c.want)
			continue
		}
		for k, v := range c.want {
			if got[k] != v {
				t.Errorf("%s: veld %s = %q, wil %q", c.name, k, got[k], v)
			}
		}
	}
}

func TestToUserViewHasNoPasswordHash(t *testing.T) {
	u := User{ID: 3, TenantID: 5, Username: "jan", Email: "j@x.nl", PasswordHash: "geheim", Role: "user", CreatedAt: time.Unix(1, 0)}
	v := ToUserView(u)
	if v.ID != 3 || v.TenantID != 5 || v.Username != "jan" || v.Email != "j@x.nl" || v.Role != "user" || v.Blocked {
		t.Errorf("view: %+v", v)
	}
}
