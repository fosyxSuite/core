package auth

import "testing"

func sp(s string) *string { return &s }
func bp(b bool) *bool     { return &b }

func TestValidateUserUpdate(t *testing.T) {
	cases := []struct {
		name  string
		in    UpdateUserInput
		field string
	}{
		{"leeg", UpdateUserInput{}, "body"},
		{"email ongeldig", UpdateUserInput{Email: sp("geen-email")}, "email"},
		{"email leeg", UpdateUserInput{Email: sp("  ")}, "email"},
		{"role ongeldig", UpdateUserInput{Role: sp("baas")}, "role"},
		{"role leeg", UpdateUserInput{Role: sp("")}, "role"},
		{"alleen active", UpdateUserInput{Active: bp(false)}, ""},
		{"alles geldig", UpdateUserInput{Email: sp(" Jan@Example.com "), Role: sp("admin"), Active: bp(true)}, ""},
	}
	for _, c := range cases {
		got := ValidateUserUpdate(c.in)
		if got == nil {
			t.Errorf("%s: nil map", c.name)
			continue
		}
		if c.field == "" && len(got) != 0 {
			t.Errorf("%s: onverwacht %v", c.name, got)
		}
		if c.field != "" && got[c.field] == "" {
			t.Errorf("%s: veld %s ontbreekt in %v", c.name, c.field, got)
		}
	}
}

func TestValidateUserUpdateReportsBothFields(t *testing.T) {
	got := ValidateUserUpdate(UpdateUserInput{Email: sp("x"), Role: sp("y")})
	if got["email"] == "" || got["role"] == "" {
		t.Errorf("kreeg %v", got)
	}
}

func TestApplyUserUpdate(t *testing.T) {
	u := User{ID: 3, TenantID: 5, Username: "jan", Email: "a@b.nl", PasswordHash: "h", Role: "user"}
	got := ApplyUserUpdate(u, UpdateUserInput{Email: sp(" Nieuw@Example.com "), Role: sp("admin"), Active: bp(false)})
	if got.Email != "nieuw@example.com" || got.Role != "admin" || !got.Blocked {
		t.Errorf("kreeg %+v", got)
	}
	if got.ID != 3 || got.TenantID != 5 || got.Username != "jan" || got.PasswordHash != "h" {
		t.Errorf("vaste velden veranderd: %+v", got)
	}
	if u.Email != "a@b.nl" || u.Blocked {
		t.Errorf("origineel aangepast: %+v", u)
	}
	same := ApplyUserUpdate(u, UpdateUserInput{})
	if same != u {
		t.Errorf("lege update wijzigt iets: %+v", same)
	}
	un := ApplyUserUpdate(User{Blocked: true}, UpdateUserInput{Active: bp(true)})
	if un.Blocked {
		t.Error("active=true moet deblokkeren")
	}
}

func TestWouldRemoveLastAdmin(t *testing.T) {
	a1 := User{ID: 1, TenantID: 5, Role: RoleAdmin}
	a2 := User{ID: 2, TenantID: 5, Role: RoleAdmin}
	a2b := User{ID: 2, TenantID: 5, Role: RoleAdmin, Blocked: true}
	other := User{ID: 3, TenantID: 9, Role: RoleAdmin}
	blocked := a1
	blocked.Blocked = true
	demoted := a1
	demoted.Role = RoleUser
	cases := []struct {
		name          string
		admins        []User
		before, after User
		want          bool
	}{
		{"enige admin blokkeren", []User{a1}, a1, blocked, true},
		{"enige admin degraderen", []User{a1}, a1, demoted, true},
		{"enige admin verwijderen", []User{a1}, a1, User{}, true},
		{"tweede admin actief", []User{a1, a2}, a1, blocked, false},
		{"tweede admin geblokkeerd", []User{a1, a2b}, a1, User{}, true},
		{"admin van andere tenant telt niet", []User{a1, other}, a1, User{}, true},
		{"email wijzigen blijft admin", []User{a1}, a1, a1, false},
		{"user verwijderen", []User{a1}, User{ID: 7, TenantID: 5, Role: RoleUser}, User{}, false},
		{"al geblokkeerde admin verwijderen", []User{a1}, a2b, User{}, false},
	}
	for _, c := range cases {
		if got := WouldRemoveLastAdmin(c.admins, c.before, c.after); got != c.want {
			t.Errorf("%s: kreeg %v, wil %v", c.name, got, c.want)
		}
	}
}
