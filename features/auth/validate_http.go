package auth

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"

	"fosyx-platform/platform"
)

const loginPath = "/api/v1/auth/login"

// ValidateLoginBody is een HTTP-wrapper rond de hele mux. Bij POST /api/v1/auth/login controleert hij de body met
// ValidateLogin en geeft bij fouten 400 {"error":"validation failed: password: is required; username: is required",
// "code":"validation_failed","fields":{veld: uitleg}}. De uitleg per veld staat dus in `error` én in `fields`.
// Alle andere verzoeken, en geldige of onleesbare bodies, gaan ongewijzigd door naar next.
func ValidateLoginBody(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost && r.URL.Path == loginPath {
			body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 1<<20))
			r.Body = io.NopCloser(bytes.NewReader(body))
			if err == nil {
				var in LoginInput
				if json.Unmarshal(body, &in) == nil {
					if fields := ValidateLogin(in); len(fields) > 0 {
						platform.WriteJSON(w, http.StatusBadRequest, platform.ErrorBody{
							Error:  ErrValidation.Error() + ": " + FormatFieldErrors(fields),
							Code:   platform.CodeValidationFailed,
							Fields: fields,
						})
						return
					}
				}
			}
		}
		next.ServeHTTP(w, r)
	})
}
