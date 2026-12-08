package auth

import (
	"context"
	"errors"
	"strings"
	"testing"

	"fosyx-platform/platform"
)

func changePw(env Env, u User, cur, next string) error {
	who := platform.Principal{ID: u.ID, Username: u.Username, Role: u.Role}
	return ChangePassword(context.Background(), env, who, ChangePasswordRequest{Body: ChangePasswordInput{CurrentPassword: cur, NewPassword: next}})
}

func TestChangePasswordOnlyNewPasswordWorksAfterwards(t *testing.T) {
	env := newEnv(t)
	u := addUser(t, env, "ann", "OudWachtwoord123", RoleUser)
	if err := changePw(env, u, "OudWachtwoord123", "NieuwWachtwoord123!"); err != nil {
		t.Fatal(err)
	}
	if _, err := login(t, env, "ann", "OudWachtwoord123"); !errors.Is(err, ErrInvalidCredentials) {
		t.Errorf("oud wachtwoord moet falen, kreeg %v", err)
	}
	if _, err := login(t, env, "ann", "NieuwWachtwoord123!"); err != nil {
		t.Errorf("nieuw wachtwoord moet werken: %v", err)
	}
}

func TestChangePasswordTooShortExplainsNewPassword(t *testing.T) {
	env := newEnv(t)
	u := addUser(t, env, "ann", "OudWachtwoord123", RoleUser)
	err := changePw(env, u, "OudWachtwoord123", "kort")
	if !errors.Is(err, ErrValidation) || !strings.Contains(err.Error(), "new_password") {
		t.Fatalf("kreeg %v", err)
	}
	if _, err := login(t, env, "ann", "OudWachtwoord123"); err != nil {
		t.Errorf("wachtwoord mocht niet wijzigen: %v", err)
	}
}

func TestChangePasswordWrongCurrentIsRejected(t *testing.T) {
	env := newEnv(t)
	u := addUser(t, env, "ann", "OudWachtwoord123", RoleUser)
	if err := changePw(env, u, "fout", "NieuwWachtwoord123!"); !errors.Is(err, ErrWrongPassword) {
		t.Errorf("kreeg %v", err)
	}
}

func TestChangePasswordUnknownUserIsNotFound(t *testing.T) {
	env := newEnv(t)
	err := changePw(env, User{ID: 999, Role: RoleUser}, "OudWachtwoord123", "NieuwWachtwoord123!")
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("kreeg %v", err)
	}
}

// Hersteld: addUser maakt gebruikers in tenant 5, dus de beheerder die de lijst opvraagt hoort ook bij tenant 5.
func listUsers(env Env, req ListUsersRequest) (UserPage, error) {
	return ListUsers(context.Background(), env, platform.Principal{Role: RoleAdmin, TenantID: 5}, req)
}

func TestListUsersReturnsPageWithoutPasswordHash(t *testing.T) {
	env := newEnv(t)
	addUser(t, env, "a", "pw", RoleAdmin)
	addUser(t, env, "b", "pw", RoleUser)
	got, err := listUsers(env, ListUsersRequest{})
	if err != nil || len(got.Items) != 2 || got.Total != 2 || got.Limit != DefaultListLimit || got.Offset != 0 {
		t.Fatalf("kreeg %+v %v", got, err)
	}
	if got.Items[0].Username != "a" || got.Items[1].Role != RoleUser {
		t.Errorf("items: %+v", got.Items)
	}
}

func TestListUsersLimitOffsetKeepsTotal(t *testing.T) {
	env := newEnv(t)
	addUser(t, env, "a", "pw", RoleAdmin)
	addUser(t, env, "b", "pw", RoleUser)
	addUser(t, env, "c", "pw", RoleUser)
	got, err := listUsers(env, ListUsersRequest{Limit: 1, Offset: 1})
	if err != nil || len(got.Items) != 1 || got.Items[0].Username != "b" || got.Total != 3 || got.Limit != 1 || got.Offset != 1 {
		t.Fatalf("kreeg %+v %v", got, err)
	}
}

func TestListUsersRoleFilter(t *testing.T) {
	env := newEnv(t)
	addUser(t, env, "a", "pw", RoleAdmin)
	addUser(t, env, "b", "pw", RoleUser)
	addUser(t, env, "c", "pw", RoleUser)
	got, err := listUsers(env, ListUsersRequest{Role: RoleUser, Limit: 1, Offset: 1})
	if err != nil || got.Total != 2 || len(got.Items) != 1 || got.Items[0].Username != "c" {
		t.Fatalf("kreeg %+v %v", got, err)
	}
	adm, err := listUsers(env, ListUsersRequest{Role: RoleAdmin})
	if err != nil || adm.Total != 1 || adm.Items[0].Role != RoleAdmin {
		t.Fatalf("kreeg %+v %v", adm, err)
	}
}

func TestListUsersEmptyIsNonNilAndInputValidated(t *testing.T) {
	env := newEnv(t)
	got, err := listUsers(env, ListUsersRequest{})
	if err != nil || got.Items == nil || len(got.Items) != 0 || got.Total != 0 {
		t.Errorf("kreeg %#v %v", got, err)
	}
	_, err = listUsers(env, ListUsersRequest{Limit: 500})
	if !errors.Is(err, ErrValidation) || !strings.Contains(err.Error(), "limit") {
		t.Errorf("limit: kreeg %v", err)
	}
	_, err = listUsers(env, ListUsersRequest{Role: "baas"})
	if !errors.Is(err, ErrValidation) || !strings.Contains(err.Error(), "role") {
		t.Errorf("role: kreeg %v", err)
	}
}
