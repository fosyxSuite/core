package auth

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"strings"

	"fosyx-platform/platform"
)

// Acties: één functie per endpoint. De HTTP-laag (gen_handler.go) roept ze aan.
// Hersteld: CreateUser controleert de gebruikersnaam nu per tenant (scope.ByUsername) in plaats van globaal.

// getByLoginName zoekt exact; bij ErrNotFound nog eens met de naam in kleine letters.
func getByLoginName(ctx context.Context, env Env, username string) (User, error) {
	user, err := env.Store.GetUserByUsername(ctx, username)
	if errors.Is(err, ErrNotFound) {
		if lower := strings.ToLower(username); lower != username {
			return env.Store.GetUserByUsername(ctx, lower)
		}
	}
	return user, err
}

// findLoginUser zoekt de gebruiker; bij ErrNotFound eenmalig seeden en opnieuw zoeken.
func findLoginUser(ctx context.Context, env Env, username string) (User, error) {
	user, err := getByLoginName(ctx, env, username)
	if err == nil {
		return user, nil
	}
	if !errors.Is(err, ErrNotFound) {
		return User{}, err
	}
	if serr := SeedUsers(ctx, env, seedConfigFromEnv()); serr != nil {
		return User{}, ErrInvalidCredentials
	}
	user, err = getByLoginName(ctx, env, username)
	if errors.Is(err, ErrNotFound) {
		return User{}, ErrInvalidCredentials
	}
	return user, err
}

// Login — POST /api/v1/auth/login.
func Login(ctx context.Context, env Env, who platform.Principal, req LoginRequest) (LoginResult, error) {
	fields := ValidateLogin(req.Body)
	if len(fields) > 0 {
		return LoginResult{}, fmt.Errorf("%w: %s", ErrValidation, FormatFieldErrors(fields))
	}
	user, err := lookupForLogin(ctx, env, NormalizeUsername(req.Body.Username))
	if err != nil {
		return LoginResult{}, err
	}
	if !VerifyPassword(req.Body.Password, user.PasswordHash) || user.Blocked {
		return LoginResult{}, ErrInvalidCredentials
	}
	ttl := TokenTTL(seedConfigFromEnv().TokenTTLSeconds)
	token, err := platform.NewToken()
	if err != nil {
		return LoginResult{}, err
	}
	princ := platform.Principal{ID: user.ID, Username: user.Username, Role: user.Role, TenantID: user.TenantID}
	if err := platform.SaveSession(ctx, env.Deps.KV, token, princ, ttl); err != nil {
		return LoginResult{}, err
	}
	if err := TrackSession(ctx, env.Deps.KV, princ, token, ttl); err != nil {
		return LoginResult{}, err
	}
	return LoginResult{Token: token, ExpiresIn: int64(ttl.Seconds()), Role: user.Role, TenantID: user.TenantID}, nil
}

// Me — GET /api/v1/auth/me.
func Me(ctx context.Context, env Env, who platform.Principal, req MeRequest) (CurrentUser, error) {
	u, err := env.Store.GetUser(ctx, who.ID)
	if err != nil {
		return CurrentUser{}, err
	}
	return CurrentUser{ID: u.ID, Username: u.Username, Role: u.Role, TenantID: u.TenantID}, nil
}

// Logout — POST /api/v1/auth/logout.
func Logout(ctx context.Context, env Env, who platform.Principal, req LogoutRequest) error {
	_ = platform.DeleteSession(ctx, env.Deps.KV, who.Token)
	return nil
}

// ChangePassword — POST /api/v1/auth/password.
func ChangePassword(ctx context.Context, env Env, who platform.Principal, req ChangePasswordRequest) error {
	if fields := ValidatePasswordChange(req.Body); len(fields) > 0 {
		return FieldError{Fields: fields}
	}
	user, err := env.Store.GetUser(ctx, who.ID)
	if err != nil {
		return err
	}
	if !VerifyPassword(req.Body.CurrentPassword, user.PasswordHash) {
		return ErrWrongPassword
	}
	newHash, err := newPasswordHash(req.Body.NewPassword)
	if err != nil {
		return err
	}
	user.PasswordHash = newHash
	return env.Store.UpdateUser(ctx, &user)
}

// ListUsers — GET /api/v1/users.
func ListUsers(ctx context.Context, env Env, who platform.Principal, req ListUsersRequest) (UserPage, error) {
	limit, offset, fields := ValidatePaging(req.Limit, req.Offset)
	if msg := ValidateRoleFilter(req.Role); msg != "" {
		fields["role"] = msg
	}
	if len(fields) > 0 {
		return UserPage{}, FieldError{Fields: fields}
	}
	all, err := ScopeFor(ctx, env.Store, who).List(ctx, req.Role)
	if err != nil {
		return UserPage{}, err
	}
	return PageUsers(SliceUsers(all, limit, offset), len(all), limit, offset), nil
}

// CreateUser — POST /api/v1/users.
func CreateUser(ctx context.Context, env Env, who platform.Principal, req CreateUserRequest) (UserView, error) {
	if fields := ValidateNewUser(req.Body); len(fields) > 0 {
		return UserView{}, FieldError{Fields: fields}
	}
	username := NormalizeUsername(req.Body.Username)
	email := NormalizeEmail(req.Body.Email)
	scope := ScopeFor(ctx, env.Store, who)
	// Hersteld: gebruikersnaam uniek per tenant (was globaal via env.Store.GetUserByUsername).
	if _, err := scope.ByUsername(ctx, username); err == nil {
		return UserView{}, ErrConflict
	} else if !errors.Is(err, ErrNotFound) {
		return UserView{}, err
	}
	if _, err := scope.ByEmail(ctx, email); err == nil {
		return UserView{}, ErrConflict
	} else if !errors.Is(err, ErrNotFound) {
		return UserView{}, err
	}
	hash, err := newPasswordHash(req.Body.Password)
	if err != nil {
		return UserView{}, err
	}
	u := User{TenantID: scope.TenantID, Username: username, Email: email, PasswordHash: hash,
		Role: req.Body.Role, Blocked: false, CreatedAt: env.Now()}
	if err := env.Store.CreateUser(ctx, &u); err != nil {
		return UserView{}, err
	}
	return ToUserView(u), nil
}

// GetUser — GET /api/v1/users/{id}.
func GetUser(ctx context.Context, env Env, who platform.Principal, req GetUserRequest) (UserView, error) {
	u, err := ScopeFor(ctx, env.Store, who).Get(ctx, req.ID)
	if err != nil {
		return UserView{}, err
	}
	return ToUserView(u), nil
}

// UpdateUser — PATCH /api/v1/users/{id}.
func UpdateUser(ctx context.Context, env Env, who platform.Principal, req UpdateUserRequest) (UserView, error) {
	scope := ScopeFor(ctx, env.Store, who)
	user, err := scope.Get(ctx, req.ID)
	if err != nil {
		return UserView{}, err
	}
	if fields := ValidateUserUpdate(req.Body); len(fields) > 0 {
		return UserView{}, FieldError{Fields: fields}
	}
	if req.Body.Email != nil {
		found, err := scope.ByEmail(ctx, NormalizeEmail(*req.Body.Email))
		if err == nil && found.ID != user.ID {
			return UserView{}, ErrConflict
		} else if err != nil && !errors.Is(err, ErrNotFound) {
			return UserView{}, err
		}
	}
	updated := ApplyUserUpdate(user, req.Body)
	admins, err := scope.List(ctx, RoleAdmin)
	if err != nil {
		return UserView{}, err
	}
	if WouldRemoveLastAdmin(admins, user, updated) {
		return UserView{}, ErrLastAdmin
	}
	if err := env.Store.UpdateUser(ctx, &updated); err != nil {
		return UserView{}, err
	}
	if updated.Blocked || updated.Role != user.Role {
		if err := RevokeUserSessions(ctx, env.Deps.KV, updated.TenantID, updated.ID); err != nil {
			return UserView{}, err
		}
	}
	return ToUserView(updated), nil
}

// DeleteUser — DELETE /api/v1/users/{id}.
func DeleteUser(ctx context.Context, env Env, who platform.Principal, req DeleteUserRequest) error {
	scope := ScopeFor(ctx, env.Store, who)
	user, err := scope.Get(ctx, req.ID)
	if err != nil {
		return err
	}
	admins, err := scope.List(ctx, RoleAdmin)
	if err != nil {
		return err
	}
	if WouldRemoveLastAdmin(admins, user, User{}) {
		return ErrLastAdmin
	}
	if err := env.Store.DeleteUser(ctx, user.ID); err != nil {
		return err
	}
	return RevokeUserSessions(ctx, env.Deps.KV, user.TenantID, user.ID)
}

// CreateApiKey — POST /api/v1/users/{id}/api-keys.
// Maakt een API-sleutel voor een gebruiker van de eigen tenant. Stappen: (1) scope = ScopeFor(ctx, env.Store, who);
// user, err = scope.Get(ctx, req.ID) (ErrNotFound blijft). (2) name = strings.TrimSpace(req.Body.Name); msg =
// ValidateKeyName(name); niet leeg -> return FieldError{Fields: map[string]string{"name": msg}}. (3) 32 willekeurige
// bytes uit crypto/rand; secret, prefix = NewAPIKey(bytes). (4) k := ApiKey{TenantID: user.TenantID, UserID: user.ID,
// Name: name, Prefix: prefix, KeyHash: HashAPIKey(secret), CreatedAt: env.Now()}; env.Store.CreateApiKey(ctx, &k).
// (5) return ApiKeyCreated{ApiKeyView: ToKeyView(k), Secret: secret}. Het geheim wordt nergens anders bewaard of getoond.
// Fouten: ErrNotFound, ErrValidation.
func CreateApiKey(ctx context.Context, env Env, who platform.Principal, req CreateApiKeyRequest) (ApiKeyCreated, error) {
	scope := ScopeFor(ctx, env.Store, who)
	user, err := scope.Get(ctx, req.ID)
	if err != nil {
		return ApiKeyCreated{}, err
	}

	name := strings.TrimSpace(req.Body.Name)
	if msg := ValidateKeyName(name); msg != "" {
		return ApiKeyCreated{}, FieldError{Fields: map[string]string{"name": msg}}
	}

	random := make([]byte, 32)
	if _, err := rand.Read(random); err != nil {
		return ApiKeyCreated{}, fmt.Errorf("random: %w", err)
	}
	secret, prefix := NewAPIKey(random)

	k := ApiKey{
		TenantID:  user.TenantID,
		UserID:    user.ID,
		Name:      name,
		Prefix:    prefix,
		KeyHash:   HashAPIKey(secret),
		CreatedAt: env.Now(),
	}
	if err := env.Store.CreateApiKey(ctx, &k); err != nil {
		return ApiKeyCreated{}, err
	}

	return ApiKeyCreated{ApiKeyView: ToKeyView(k), Secret: secret}, nil
}

// ListApiKeys — GET /api/v1/users/{id}/api-keys.
// Lijst de sleutels van een gebruiker van de eigen tenant. scope.Get(ctx, req.ID) (ErrNotFound blijft);
// keys = env.Store.ListApiKeysByUser(ctx, req.ID); geef ToKeyView per sleutel in volgorde, nooit nil (lege lijst).
// Nooit hash of geheim.
// Fouten: ErrNotFound.
func ListApiKeys(ctx context.Context, env Env, who platform.Principal, req ListApiKeysRequest) ([]ApiKeyView, error) {
	scope := ScopeFor(ctx, env.Store, who)
	if _, err := scope.Get(ctx, req.ID); err != nil {
		return nil, err
	}
	keys, err := env.Store.ListApiKeysByUser(ctx, req.ID)
	if err != nil {
		return nil, err
	}
	views := make([]ApiKeyView, 0, len(keys))
	for _, k := range keys {
		views = append(views, ToKeyView(k))
	}
	return views, nil
}

// RevokeApiKey — DELETE /api/v1/users/{id}/api-keys/{keyId}.
// Trekt een sleutel in (blijft in de lijst met status "revoked"). scope.Get(ctx, req.ID) (ErrNotFound blijft);
// k, err = env.Store.GetApiKey(ctx, <keyId uit req; het veld heet KeyId of KeyID, zie gen_types.go>); k.UserID != req.ID
// -> ErrNotFound. Zet k.Revoked = true en env.Store.UpdateApiKey(ctx, &k). Al ingetrokken is geen fout. Daarna geeft
// ResolveAPIKey voor die sleutel ErrInvalidCredentials (401).
// Fouten: ErrNotFound.
func RevokeApiKey(ctx context.Context, env Env, who platform.Principal, req RevokeApiKeyRequest) error {
	scope := ScopeFor(ctx, env.Store, who)
	if _, err := scope.Get(ctx, req.ID); err != nil {
		return err
	}

	k, err := env.Store.GetApiKey(ctx, req.KeyId)
	if err != nil {
		return err
	}
	if k.UserID != req.ID {
		return ErrNotFound
	}

	k.Revoked = true
	return env.Store.UpdateApiKey(ctx, &k)
}
