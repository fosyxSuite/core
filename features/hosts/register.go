package hosts

import (
	"bytes"
	"encoding/json"
	"log"
	"net/http"
	"os"

	"fosyx-platform/platform"
)

// Mount koppelt de host-endpoints met de echte Proxmox-adapter en de sleutel uit HOSTS_TOKEN_KEY.
// Een ontbrekende of ongeldige sleutel is een waarschuwing, geen reden om te stoppen.
func Mount(mux *http.ServeMux, deps platform.Deps) {
	MountWith(mux, deps, RuntimeFromEnv(os.Getenv))
}

// RuntimeFromEnv bouwt de Runtime uit omgevingsvariabelen (HOSTS_TOKEN_KEY, PROXMOX_INSECURE_TLS=1).
func RuntimeFromEnv(getenv func(string) string) Runtime {
	key, err := ParseKey(getenv(KeyEnv))
	if err != nil {
		log.Printf("waarschuwing: %s ontbreekt of is ongeldig; hosts toevoegen is niet mogelijk", KeyEnv)
		key = nil
	}
	return Runtime{Adapter: NewProxmoxAPI(getenv("PROXMOX_INSECURE_TLS") == "1"), Key: key}
}

// MountWith koppelt de gegenereerde routes achter een middleware die de Runtime in de context zet en foutcodes
// (code/fields) in het JSON-antwoord aanvult. Ook /api/v1/hosts/{id}/templates valt hieronder.
func MountWith(mux *http.ServeMux, deps platform.Deps, rt Runtime) {
	inner := http.NewServeMux()
	Register(inner, deps)
	h := withRuntime(rt, withErrorCodes(inner))
	mux.Handle("/api/v1/hosts", h)
	mux.Handle("/api/v1/hosts/", h)
}

func withRuntime(rt Runtime, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		next.ServeHTTP(w, r.WithContext(WithRuntime(r.Context(), rt)))
	})
}

// capture vangt het antwoord op zodat een foutbody kan worden aangevuld.
type capture struct {
	h      http.Header
	status int
	buf    bytes.Buffer
}

func (c *capture) Header() http.Header         { return c.h }
func (c *capture) WriteHeader(s int)           { c.status = s }
func (c *capture) Write(b []byte) (int, error) { return c.buf.Write(b) }

// adjustStatus maakt van een 202 een 200 als de body meldt dat de template al aanwezig is (er is dan niets gestart).
// Alle andere combinaties blijven ongewijzigd.
func adjustStatus(status int, body []byte) int {
	if status == http.StatusAccepted && bytes.Contains(body, []byte(`"status":"`+TemplateAlreadyPresent+`"`)) {
		return http.StatusOK
	}
	return status
}

func withErrorCodes(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c := &capture{h: http.Header{}, status: http.StatusOK}
		next.ServeHTTP(c, r)
		body := c.buf.Bytes()
		if c.status >= 400 {
			body = enrichError(c.status, body)
		}
		for k, v := range c.h {
			if k != "Content-Length" {
				w.Header()[k] = v
			}
		}
		w.WriteHeader(adjustStatus(c.status, body))
		_, _ = w.Write(body)
	})
}

// enrichError vult code en fields aan als de body een ErrorBody zonder code is.
func enrichError(status int, body []byte) []byte {
	var eb platform.ErrorBody
	if json.Unmarshal(body, &eb) != nil || eb.Code != "" {
		return body
	}
	code, text, fields := SplitError(status, eb.Error)
	if code == "" && fields == nil {
		return body
	}
	eb.Error, eb.Code, eb.Fields = text, code, fields
	out, err := json.Marshal(eb)
	if err != nil {
		return body
	}
	return append(out, '\n')
}
