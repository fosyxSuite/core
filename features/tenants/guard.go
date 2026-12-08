package tenants

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"

	"fosyx-platform/features/auth"
	"fosyx-platform/platform"
)

const loginPath = "/api/v1/auth/login"

// LoginBlocked is true als het wachtwoord juist is én de gebruiker bij een geblokkeerde tenant hoort.
// De gebruikersnaam wordt gezocht met auth.LookupLoginUser: precies zoals Login (TrimSpace, exact, dan ToLower),
// dus hoofdletters en spaties rond de naam vinden dezelfde gebruiker. Onbekende gebruiker, fout wachtwoord,
// tenant 0, onbekende tenant of actieve tenant geven (false, nil): zo lekt de status niet naar wie alleen een naam raadt.
// Alleen echte opslagfouten komen als error terug.
func LoginBlocked(ctx context.Context, authStore auth.Store, store Store, username, password string) (bool, error) {
	user, err := auth.LookupLoginUser(ctx, authStore, username)
	if errors.Is(err, auth.ErrNotFound) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if !auth.VerifyPassword(password, user.PasswordHash) || user.TenantID == 0 {
		return false, nil
	}
	t, err := store.GetTenant(ctx, user.TenantID)
	if errors.Is(err, ErrNotFound) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return t.Status == StatusBlocked, nil
}

// GuardLogin omhult next. Alleen bij POST /api/v1/auth/login leest hij de body, herstelt die voor next en antwoordt 403
// als LoginBlocked true is. Alles anders (ook onleesbare body of een opslagfout, die gelogd wordt) gaat ongewijzigd
// door naar next, dat dan 200 of 401 geeft.
func GuardLogin(next http.Handler, authStore auth.Store, store Store) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost && r.URL.Path == loginPath {
			body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 1<<20))
			r.Body = io.NopCloser(bytes.NewReader(body))
			var in auth.LoginInput
			if err == nil && json.Unmarshal(body, &in) == nil {
				blocked, lerr := LoginBlocked(r.Context(), authStore, store, in.Username, in.Password)
				if lerr != nil {
					log.Printf("waarschuwing: tenantcontrole bij inloggen mislukt: %v", lerr)
				} else if blocked {
					platform.WriteLocalizedError(w, r, http.StatusForbidden, platform.CodeForbidden, nil)
					return
				}
			}
		}
		next.ServeHTTP(w, r)
	})
}

// MountAuth geeft een nieuwe mux waarin alles naar inner gaat, maar POST /api/v1/auth/login eerst door GuardLogin.
// Zo blijft de signatuur van newMux (*http.ServeMux) gelijk.
func MountAuth(inner *http.ServeMux, authStore auth.Store, store Store) *http.ServeMux {
	outer := http.NewServeMux()
	outer.Handle("/", inner)
	outer.Handle("POST "+loginPath, GuardLogin(inner, authStore, store))
	return outer
}
