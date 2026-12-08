// Code gegenereerd door DevTeam2 uit spec.yaml. NIET MET DE HAND WIJZIGEN: pas de spec aan.

package auth

import (
	"errors"
	"fosyx-platform/platform"
	"log"
	"net/http"
	"strconv"
	"strings"
)

type handlers struct {
	env Env
}

// login — POST /api/v1/auth/login
func (h handlers) login(w http.ResponseWriter, r *http.Request) {
	var req LoginRequest
	if !platform.ReadJSON(w, r, &req.Body) {
		return
	}
	who, _ := platform.PrincipalFrom(r.Context())
	res, err := Login(r.Context(), h.env, who, req)
	if err != nil {
		writeErr(w, err)
		return
	}
	platform.WriteJSON(w, 200, res)
}

// me — GET /api/v1/auth/me
func (h handlers) me(w http.ResponseWriter, r *http.Request) {
	var req MeRequest
	who, _ := platform.PrincipalFrom(r.Context())
	res, err := Me(r.Context(), h.env, who, req)
	if err != nil {
		writeErr(w, err)
		return
	}
	platform.WriteJSON(w, 200, res)
}

// logout — POST /api/v1/auth/logout
func (h handlers) logout(w http.ResponseWriter, r *http.Request) {
	var req LogoutRequest
	who, _ := platform.PrincipalFrom(r.Context())
	if err := Logout(r.Context(), h.env, who, req); err != nil {
		writeErr(w, err)
		return
	}
	platform.WriteJSON(w, 204, nil)
}

// changePassword — POST /api/v1/auth/password
func (h handlers) changePassword(w http.ResponseWriter, r *http.Request) {
	var req ChangePasswordRequest
	if !platform.ReadJSON(w, r, &req.Body) {
		return
	}
	who, _ := platform.PrincipalFrom(r.Context())
	if err := ChangePassword(r.Context(), h.env, who, req); err != nil {
		writeErr(w, err)
		return
	}
	platform.WriteJSON(w, 204, nil)
}

// listUsers — GET /api/v1/users
func (h handlers) listUsers(w http.ResponseWriter, r *http.Request) {
	var req ListUsersRequest
	if s := r.URL.Query().Get("limit"); s != "" {
		v, err := parse_int(s)
		if err != nil {
			platform.WriteError(w, http.StatusBadRequest, "invalid limit")
			return
		}
		req.Limit = v
	}
	if s := r.URL.Query().Get("offset"); s != "" {
		v, err := parse_int(s)
		if err != nil {
			platform.WriteError(w, http.StatusBadRequest, "invalid offset")
			return
		}
		req.Offset = v
	}
	req.Role = r.URL.Query().Get("role")
	req.Q = r.URL.Query().Get("q")
	who, _ := platform.PrincipalFrom(r.Context())
	res, err := ListUsers(r.Context(), h.env, who, req)
	if err != nil {
		writeErr(w, err)
		return
	}
	platform.WriteJSON(w, 200, res)
}

// createUser — POST /api/v1/users
func (h handlers) createUser(w http.ResponseWriter, r *http.Request) {
	var req CreateUserRequest
	if !platform.ReadJSON(w, r, &req.Body) {
		return
	}
	who, _ := platform.PrincipalFrom(r.Context())
	res, err := CreateUser(r.Context(), h.env, who, req)
	if err != nil {
		writeErr(w, err)
		return
	}
	platform.WriteJSON(w, 201, res)
}

// getUser — GET /api/v1/users/{id}
func (h handlers) getUser(w http.ResponseWriter, r *http.Request) {
	var req GetUserRequest
	if v, ok := platform.PathInt64(r, "id"); ok {
		req.ID = v
	} else {
		platform.WriteError(w, http.StatusBadRequest, "invalid id")
		return
	}
	who, _ := platform.PrincipalFrom(r.Context())
	res, err := GetUser(r.Context(), h.env, who, req)
	if err != nil {
		writeErr(w, err)
		return
	}
	platform.WriteJSON(w, 200, res)
}

// updateUser — PATCH /api/v1/users/{id}
func (h handlers) updateUser(w http.ResponseWriter, r *http.Request) {
	var req UpdateUserRequest
	if v, ok := platform.PathInt64(r, "id"); ok {
		req.ID = v
	} else {
		platform.WriteError(w, http.StatusBadRequest, "invalid id")
		return
	}
	if !platform.ReadJSON(w, r, &req.Body) {
		return
	}
	who, _ := platform.PrincipalFrom(r.Context())
	res, err := UpdateUser(r.Context(), h.env, who, req)
	if err != nil {
		writeErr(w, err)
		return
	}
	platform.WriteJSON(w, 200, res)
}

// deleteUser — DELETE /api/v1/users/{id}
func (h handlers) deleteUser(w http.ResponseWriter, r *http.Request) {
	var req DeleteUserRequest
	if v, ok := platform.PathInt64(r, "id"); ok {
		req.ID = v
	} else {
		platform.WriteError(w, http.StatusBadRequest, "invalid id")
		return
	}
	who, _ := platform.PrincipalFrom(r.Context())
	if err := DeleteUser(r.Context(), h.env, who, req); err != nil {
		writeErr(w, err)
		return
	}
	platform.WriteJSON(w, 204, nil)
}

// createApiKey — POST /api/v1/users/{id}/api-keys
func (h handlers) createApiKey(w http.ResponseWriter, r *http.Request) {
	var req CreateApiKeyRequest
	if v, ok := platform.PathInt64(r, "id"); ok {
		req.ID = v
	} else {
		platform.WriteError(w, http.StatusBadRequest, "invalid id")
		return
	}
	if !platform.ReadJSON(w, r, &req.Body) {
		return
	}
	who, _ := platform.PrincipalFrom(r.Context())
	res, err := CreateApiKey(r.Context(), h.env, who, req)
	if err != nil {
		writeErr(w, err)
		return
	}
	platform.WriteJSON(w, 201, res)
}

// listApiKeys — GET /api/v1/users/{id}/api-keys
func (h handlers) listApiKeys(w http.ResponseWriter, r *http.Request) {
	var req ListApiKeysRequest
	if v, ok := platform.PathInt64(r, "id"); ok {
		req.ID = v
	} else {
		platform.WriteError(w, http.StatusBadRequest, "invalid id")
		return
	}
	who, _ := platform.PrincipalFrom(r.Context())
	res, err := ListApiKeys(r.Context(), h.env, who, req)
	if err != nil {
		writeErr(w, err)
		return
	}
	platform.WriteJSON(w, 200, res)
}

// revokeApiKey — DELETE /api/v1/users/{id}/api-keys/{keyId}
func (h handlers) revokeApiKey(w http.ResponseWriter, r *http.Request) {
	var req RevokeApiKeyRequest
	if v, ok := platform.PathInt64(r, "id"); ok {
		req.ID = v
	} else {
		platform.WriteError(w, http.StatusBadRequest, "invalid id")
		return
	}
	if v, ok := platform.PathInt64(r, "keyId"); ok {
		req.KeyId = v
	} else {
		platform.WriteError(w, http.StatusBadRequest, "invalid keyId")
		return
	}
	who, _ := platform.PrincipalFrom(r.Context())
	if err := RevokeApiKey(r.Context(), h.env, who, req); err != nil {
		writeErr(w, err)
		return
	}
	platform.WriteJSON(w, 204, nil)
}

// writeErr zet een fout om naar de status uit de spec; onbekende fouten worden 500.
func writeErr(w http.ResponseWriter, err error) {
	for _, e := range errorStatus {
		if errors.Is(err, e.err) {
			// Verpakt de actie de spec-fout met extra tekst ("not found: example 5"), stuur dan de vaste
			// spec-melding: alleen die heeft een stabiele foutcode en vertaling. Een eigen fouttype met een
			// preciezere melding die de spec-tekst niet bevat ("invalid limit" bij ErrInvalidList) blijft staan.
			msg := err.Error()
			if base := e.err.Error(); msg != base && strings.Contains(msg, base) {
				msg = base
			}
			platform.WriteError(w, e.status, msg)
			return
		}
	}
	log.Printf("interne fout: %v", err)
	platform.WriteError(w, http.StatusInternalServerError, "internal error")
}

func parse_int(s string) (int, error) { return strconv.Atoi(s) }

func parse_bool(s string) (bool, error) { return strconv.ParseBool(s) }
