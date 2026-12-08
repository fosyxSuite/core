package platform

import (
	_ "embed"
	"net/http"
)

// Version is de versie van de applicatie.
const Version = "0.1.0"

//go:embed openapi.json
var openAPIDoc []byte

// RegisterRoot zet GET /, GET /health en GET /openapi.json in de mux.
// /health is een liveness-route: geen authenticatie, geen afhankelijkheden.
// /openapi.json bevat ook de monitoring-paden (zie monitor_openapi.go).
// GET / geeft een consolepagina voor browsers (Accept: text/html) die het token uit de adresbalk haalt,
// en voor alle andere clients de JSON met naam en versie.
func RegisterRoot(mux *http.ServeMux) {
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		if wantsHTML(r.Header.Get("Accept")) {
			writeConsole(w)
			return
		}
		WriteJSON(w, http.StatusOK, map[string]string{
			"name": "Fosyx Platform", "version": Version, "openapi": "/openapi.json",
		})
	})
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		WriteJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("GET /openapi.json", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(servedOpenAPI())
	})
}
