package auth

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"fosyx-platform/platform"
)

var adminWho = platform.Principal{ID: 1, Username: "boss", Role: RoleAdmin, TenantID: 5}

func createReq(name, email string) CreateUserRequest {
	return CreateUserRequest{Body: CreateUserInput{Username: name, Email: email, Password: "Geheim12345!", Role: "user"}}
}

func TestCreateUserReturnsViewWithoutPassword(t *testing.T) {
	env := newEnv(t)
	v, err := CreateUser(context.Background(), env, adminWho, createReq("jan", "Jan@Example.com"))
	if err != nil {
		t.Fatal(err)
	}
	if v.ID == 0 || v.Username != "jan" || v.Email != "jan@example.com" || v.Role != "user" || v.Blocked || v.TenantID != 5 {
		t.Errorf("view: %+v", v)
	}
	raw, _ := json.Marshal(v)
	if strings.Contains(strings.ToLower(string(raw)), "password") || strings.Contains(string(raw), "Geheim12345") {
		t.Errorf("antwoord bevat wachtwoord: %s", raw)
	}
	u, _ := env.Store.GetUser(context.Background(), v.ID)
	if !VerifyPassword("Geheim12345!", u.PasswordHash) {
		t.Error("wachtwoord niet gehasht opgeslagen")
	}
}

func TestCreateUserDuplicateUsernameIsConflict(t *testing.T) {
	env := newEnv(t)
	if _, err := CreateUser(context.Background(), env, adminWho, createReq("jan", "jan@example.com")); err != nil {
		t.Fatal(err)
	}
	_, err := CreateUser(context.Background(), env, adminWho, createReq("jan", "ander@example.com"))
	if !errors.Is(err, ErrConflict) {
		t.Errorf("kreeg %v", err)
	}
}

func TestCreateUserDuplicateEmailIsConflict(t *testing.T) {
	env := newEnv(t)
	if _, err := CreateUser(context.Background(), env, adminWho, createReq("jan", "jan@example.com")); err != nil {
		t.Fatal(err)
	}
	_, err := CreateUser(context.Background(), env, adminWho, createReq("piet", "JAN@example.com"))
	if !errors.Is(err, ErrConflict) {
		t.Errorf("kreeg %v", err)
	}
}

func TestCreateUserInvalidBodyListsEveryField(t *testing.T) {
	env := newEnv(t)
	_, err := CreateUser(context.Background(), env, adminWho, CreateUserRequest{Body: CreateUserInput{Email: "geen-email", Role: "baas"}})
	if !errors.Is(err, ErrValidation) {
		t.Fatalf("kreeg %v", err)
	}
	for _, f := range []string{"username", "email", "password", "role"} {
		if !strings.Contains(err.Error(), f) {
			t.Errorf("veld %s ontbreekt in %q", f, err.Error())
		}
	}
}

func TestGetUserReturnsViewOrNotFound(t *testing.T) {
	env := newEnv(t)
	created, _ := CreateUser(context.Background(), env, adminWho, createReq("jan", "jan@example.com"))
	v, err := GetUser(context.Background(), env, adminWho, GetUserRequest{ID: created.ID})
	if err != nil || v.Username != "jan" || v.ID != created.ID {
		t.Errorf("kreeg %+v %v", v, err)
	}
	_, err = GetUser(context.Background(), env, adminWho, GetUserRequest{ID: 9999})
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("kreeg %v", err)
	}
}

func TestGetUserOtherTenantIsNotFound(t *testing.T) {
	env := newEnv(t)
	other := addUser(t, env, "vreemd", "pw", RoleUser) // tenant 5
	who := adminWho
	who.TenantID = 9
	if _, err := GetUser(context.Background(), env, who, GetUserRequest{ID: other.ID}); !errors.Is(err, ErrNotFound) {
		t.Errorf("kreeg %v", err)
	}
}
