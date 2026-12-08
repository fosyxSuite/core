package auth

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"fosyx-platform/platform"
)

func mkKey(t *testing.T, env Env, admin, owner User, name string) ApiKeyCreated {
	t.Helper()
	k, err := CreateApiKey(context.Background(), env, whoFor(admin), CreateApiKeyRequest{ID: owner.ID, Body: CreateApiKeyInput{Name: name}})
	if err != nil {
		t.Fatal(err)
	}
	return k
}

func TestCreateApiKeyShowsSecretOnceAndStoresOnlyHash(t *testing.T) {
	env := newEnv(t)
	admin := addUser(t, env, "boss", "pw", RoleAdmin)
	jan := addUser(t, env, "jan", "pw", RoleUser)
	k := mkKey(t, env, admin, jan, "ci")
	if !strings.HasPrefix(k.Secret, APIKeyPrefix) || k.Name != "ci" || k.Status != "active" || !strings.HasPrefix(k.Secret, k.Prefix) {
		t.Errorf("%+v", k)
	}
	stored, err := env.Store.GetApiKey(context.Background(), k.ID)
	if err != nil || stored.KeyHash != HashAPIKey(k.Secret) || stored.KeyHash == k.Secret {
		t.Errorf("opslag: %+v %v", stored, err)
	}
	list, err := ListApiKeys(context.Background(), env, whoFor(admin), ListApiKeysRequest{ID: jan.ID})
	if err != nil || len(list) != 1 || list[0].Name != "ci" || list[0].Prefix != k.Prefix {
		t.Errorf("lijst: %+v %v", list, err)
	}
}

func TestCreateApiKeyRejectsBadNameAndUnknownUser(t *testing.T) {
	env := newEnv(t)
	admin := addUser(t, env, "boss", "pw", RoleAdmin)
	for _, n := range []string{"", "  ", strings.Repeat("x", 65)} {
		_, err := CreateApiKey(context.Background(), env, whoFor(admin), CreateApiKeyRequest{ID: admin.ID, Body: CreateApiKeyInput{Name: n}})
		if !errors.Is(err, ErrValidation) {
			t.Errorf("naam %q: %v", n, err)
		}
	}
	_, err := CreateApiKey(context.Background(), env, whoFor(admin), CreateApiKeyRequest{ID: 99, Body: CreateApiKeyInput{Name: "x"}})
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("onbekende gebruiker: %v", err)
	}
}

func TestApiKeyOfOtherTenantUserIsNotFound(t *testing.T) {
	env := newEnv(t)
	admin := addUser(t, env, "boss", "pw", RoleAdmin)
	other := User{Username: "x", PasswordHash: "h", Role: RoleUser, TenantID: 9, CreatedAt: testNow}
	_ = env.Store.CreateUser(context.Background(), &other)
	_, err := ListApiKeys(context.Background(), env, whoFor(admin), ListApiKeysRequest{ID: other.ID})
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("kreeg %v", err)
	}
}

func TestResolveKeyGivesOwnerRoleAndRevokeStopsIt(t *testing.T) {
	env := newEnv(t)
	ctx := context.Background()
	admin := addUser(t, env, "boss", "pw", RoleAdmin)
	jan := addUser(t, env, "jan", "pw", RoleUser)
	k := mkKey(t, env, admin, jan, "ci")
	p, err := ResolveAPIKey(ctx, env.Store, k.Secret)
	if err != nil || p.Role != RoleUser || p.ID != jan.ID || p.TenantID != jan.TenantID {
		t.Fatalf("kreeg %+v %v", p, err)
	}
	if err := RevokeApiKey(ctx, env, whoFor(admin), RevokeApiKeyRequest{ID: jan.ID, KeyId: k.ID}); err != nil {
		t.Fatal(err)
	}
	if _, err := ResolveAPIKey(ctx, env.Store, k.Secret); !errors.Is(err, ErrInvalidCredentials) {
		t.Errorf("ingetrokken: %v", err)
	}
	list, _ := ListApiKeys(ctx, env, whoFor(admin), ListApiKeysRequest{ID: jan.ID})
	if len(list) != 1 || list[0].Status != "revoked" {
		t.Errorf("lijst: %+v", list)
	}
	if err := RevokeApiKey(ctx, env, whoFor(admin), RevokeApiKeyRequest{ID: admin.ID, KeyId: k.ID}); !errors.Is(err, ErrNotFound) {
		t.Errorf("sleutel van andere gebruiker: %v", err)
	}
}

func TestResolveKeyRejectsBlockedDeletedAndGarbage(t *testing.T) {
	env := newEnv(t)
	ctx := context.Background()
	admin := addUser(t, env, "boss", "pw", RoleAdmin)
	jan := addUser(t, env, "jan", "pw", RoleUser)
	k := mkKey(t, env, admin, jan, "ci")
	_, _ = patch(env, whoFor(admin), jan.ID, UpdateUserInput{Active: bp(false)})
	if _, err := ResolveAPIKey(ctx, env.Store, k.Secret); !errors.Is(err, ErrInvalidCredentials) {
		t.Errorf("geblokkeerd: %v", err)
	}
	_, _ = patch(env, whoFor(admin), jan.ID, UpdateUserInput{Active: bp(true)})
	if _, err := ResolveAPIKey(ctx, env.Store, k.Secret); err != nil {
		t.Errorf("gedeblokkeerd: %v", err)
	}
	if err := del(env, whoFor(admin), jan.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := ResolveAPIKey(ctx, env.Store, k.Secret); !errors.Is(err, ErrInvalidCredentials) {
		t.Errorf("verwijderd: %v", err)
	}
	for _, s := range []string{"", "fxk_nope", "abc"} {
		if _, err := ResolveAPIKey(ctx, env.Store, s); !errors.Is(err, ErrInvalidCredentials) {
			t.Errorf("%q: %v", s, err)
		}
	}
}

func TestAPIKeyLayerAuthenticatesWithOwnerRole(t *testing.T) {
	env := newEnv(t)
	admin := addUser(t, env, "boss", "pw", RoleAdmin)
	jan := addUser(t, env, "jan", "pw", RoleUser)
	k := mkKey(t, env, admin, jan, "ci")
	env.Deps.Auth = &platform.Auth{Secret: []byte("s"), Now: env.Now, KV: env.Deps.KV}
	ok := func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(200) }
	layer := APIKeyLayer(env.Store, env.Deps)
	userH := layer(env.Deps.Auth.Protect(ok, RoleUser))
	adminH := layer(env.Deps.Auth.Protect(ok, RoleAdmin))
	do := func(h http.Handler, bearer string) int {
		r := httptest.NewRequest("GET", "/x", nil)
		r.Header.Set("Authorization", "Bearer "+bearer)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w.Code
	}
	if c := do(userH, k.Secret); c != 200 {
		t.Errorf("user-route: %d", c)
	}
	if c := do(adminH, k.Secret); c != 403 {
		t.Errorf("admin-route met user-sleutel: %d", c)
	}
	if c := do(userH, "fxk_onbekend"); c != 401 {
		t.Errorf("onbekende sleutel: %d", c)
	}
	_ = RevokeApiKey(context.Background(), env, whoFor(admin), RevokeApiKeyRequest{ID: jan.ID, KeyId: k.ID})
	if c := do(userH, k.Secret); c != 401 {
		t.Errorf("ingetrokken: %d", c)
	}
}
