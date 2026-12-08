package auth

import (
	"context"
	"errors"
	"strings"
	"testing"

	"fosyx-platform/platform"
)

func whoFor(u User) platform.Principal {
	return platform.Principal{ID: u.ID, Username: u.Username, Role: u.Role, TenantID: u.TenantID}
}

func patch(env Env, who platform.Principal, id int64, in UpdateUserInput) (UserView, error) {
	return UpdateUser(context.Background(), env, who, UpdateUserRequest{ID: id, Body: in})
}

func del(env Env, who platform.Principal, id int64) error {
	return DeleteUser(context.Background(), env, who, DeleteUserRequest{ID: id})
}

func TestUpdateUserBlockedBlocksLoginAndRevokesSessions(t *testing.T) {
	env := newEnv(t)
	admin := addUser(t, env, "boss", "pw", RoleAdmin)
	addUser(t, env, "jan", "pw", RoleUser)
	jan, _ := login(t, env, "jan", "pw")
	v, err := patch(env, whoFor(admin), 2, UpdateUserInput{Active: bp(false)})
	if err != nil || !v.Blocked {
		t.Fatalf("kreeg %+v %v", v, err)
	}
	if _, ok := platform.LoadSession(context.Background(), env.Deps.KV, jan.Token); ok {
		t.Error("oude sessie nog geldig")
	}
	if _, err := login(t, env, "jan", "pw"); !errors.Is(err, ErrInvalidCredentials) {
		t.Errorf("login geblokkeerde gebruiker: %v", err)
	}
}

func TestUpdateUserUnblockAllowsLoginAgain(t *testing.T) {
	env := newEnv(t)
	admin := addUser(t, env, "boss", "pw", RoleAdmin)
	addUser(t, env, "jan", "pw", RoleUser)
	_, _ = patch(env, whoFor(admin), 2, UpdateUserInput{Active: bp(false)})
	if _, err := patch(env, whoFor(admin), 2, UpdateUserInput{Active: bp(true)}); err != nil {
		t.Fatal(err)
	}
	if _, err := login(t, env, "jan", "pw"); err != nil {
		t.Errorf("login na deblokkeren: %v", err)
	}
}

func TestUpdateUserEmailAndRole(t *testing.T) {
	env := newEnv(t)
	admin := addUser(t, env, "boss", "pw", RoleAdmin)
	addUser(t, env, "jan", "pw", RoleUser)
	v, err := patch(env, whoFor(admin), 2, UpdateUserInput{Email: sp("Nieuw@Example.com"), Role: sp("admin")})
	if err != nil || v.Email != "nieuw@example.com" || v.Role != "admin" || v.Blocked {
		t.Fatalf("kreeg %+v %v", v, err)
	}
	u, _ := env.Store.GetUser(context.Background(), 2)
	if u.Email != "nieuw@example.com" || u.Role != "admin" || u.PasswordHash == "" {
		t.Errorf("opgeslagen: %+v", u)
	}
}

func TestUpdateUserInvalidListsFields(t *testing.T) {
	env := newEnv(t)
	admin := addUser(t, env, "boss", "pw", RoleAdmin)
	addUser(t, env, "jan", "pw", RoleUser)
	_, err := patch(env, whoFor(admin), 2, UpdateUserInput{Email: sp("geen"), Role: sp("baas")})
	if !errors.Is(err, ErrValidation) || !strings.Contains(err.Error(), "email") || !strings.Contains(err.Error(), "role") {
		t.Errorf("kreeg %v", err)
	}
}

func TestUpdateUserDuplicateEmailIsConflictButOwnEmailIsFine(t *testing.T) {
	env := newEnv(t)
	admin := addUser(t, env, "boss", "pw", RoleAdmin)
	a, _ := CreateUser(context.Background(), env, whoFor(admin), createReq("jan", "jan@example.com"))
	b, _ := CreateUser(context.Background(), env, whoFor(admin), createReq("piet", "piet@example.com"))
	if _, err := patch(env, whoFor(admin), b.ID, UpdateUserInput{Email: sp("JAN@example.com")}); !errors.Is(err, ErrConflict) {
		t.Errorf("dubbel: %v", err)
	}
	if _, err := patch(env, whoFor(admin), a.ID, UpdateUserInput{Email: sp("jan@example.com")}); err != nil {
		t.Errorf("eigen email: %v", err)
	}
}

func TestUpdateUserUnknownOrOtherTenantIsNotFound(t *testing.T) {
	env := newEnv(t)
	admin := addUser(t, env, "boss", "pw", RoleAdmin)
	other := addUser(t, env, "vreemd", "pw", RoleUser)
	if _, err := patch(env, whoFor(admin), 9999, UpdateUserInput{Active: bp(false)}); !errors.Is(err, ErrNotFound) {
		t.Errorf("onbekend: %v", err)
	}
	who := whoFor(admin)
	who.TenantID = 9
	if _, err := patch(env, who, other.ID, UpdateUserInput{Active: bp(false)}); !errors.Is(err, ErrNotFound) {
		t.Errorf("andere tenant: %v", err)
	}
	if err := del(env, who, other.ID); !errors.Is(err, ErrNotFound) {
		t.Errorf("delete andere tenant: %v", err)
	}
}

func TestLastActiveAdminIsProtected(t *testing.T) {
	env := newEnv(t)
	admin := addUser(t, env, "boss", "pw", RoleAdmin)
	who := whoFor(admin)
	for _, in := range []UpdateUserInput{{Active: bp(false)}, {Role: sp("user")}} {
		if _, err := patch(env, who, admin.ID, in); !errors.Is(err, ErrLastAdmin) {
			t.Errorf("patch %+v: %v", in, err)
		}
	}
	if err := del(env, who, admin.ID); !errors.Is(err, ErrLastAdmin) {
		t.Errorf("delete: %v", err)
	}
	if u, _ := env.Store.GetUser(context.Background(), admin.ID); u.Blocked || u.Role != RoleAdmin {
		t.Errorf("admin gewijzigd: %+v", u)
	}
}

func TestAdminCanBeRemovedWhenAnotherActiveAdminExists(t *testing.T) {
	env := newEnv(t)
	a1 := addUser(t, env, "boss", "pw", RoleAdmin)
	a2 := addUser(t, env, "boss2", "pw", RoleAdmin)
	if _, err := patch(env, whoFor(a1), a2.ID, UpdateUserInput{Role: sp("user")}); err != nil {
		t.Errorf("degraderen: %v", err)
	}
	if err := del(env, whoFor(a1), a1.ID); !errors.Is(err, ErrLastAdmin) {
		t.Errorf("a1 is nu de laatste: %v", err)
	}
}

func TestDeleteUserRemovesUserAndSessions(t *testing.T) {
	env := newEnv(t)
	admin := addUser(t, env, "boss", "pw", RoleAdmin)
	addUser(t, env, "jan", "pw", RoleUser)
	jan, _ := login(t, env, "jan", "pw")
	if err := del(env, whoFor(admin), 2); err != nil {
		t.Fatal(err)
	}
	if _, err := GetUser(context.Background(), env, whoFor(admin), GetUserRequest{ID: 2}); !errors.Is(err, ErrNotFound) {
		t.Errorf("na delete: %v", err)
	}
	if _, ok := platform.LoadSession(context.Background(), env.Deps.KV, jan.Token); ok {
		t.Error("sessie nog geldig na delete")
	}
	if err := del(env, whoFor(admin), 2); !errors.Is(err, ErrNotFound) {
		t.Errorf("dubbel delete: %v", err)
	}
}

func TestLoginBlockedUserWithRightPasswordIsRejected(t *testing.T) {
	env := newEnv(t)
	u := addUser(t, env, "jan", "pw", RoleUser)
	u.Blocked = true
	_ = env.Store.UpdateUser(context.Background(), &u)
	if _, err := login(t, env, "jan", "pw"); !errors.Is(err, ErrInvalidCredentials) {
		t.Errorf("kreeg %v", err)
	}
}
