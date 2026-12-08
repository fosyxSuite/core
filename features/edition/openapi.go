package edition

import (
	_ "embed"
	"log"
	"net/http"
	"net/http/httptest"

	"fosyx-platform/platform"
)

//go:embed openapi.json
var editionOpenAPI []byte

// OpenAPIFinish is een optionele laatste bewerking op het samengevoegde document (bv. alle routes en x-roles toevoegen).
// cmd/server zet hem in een init(). Een fout wordt gelogd en het ongewijzigde document wordt geleverd.
var OpenAPIFinish func(doc []byte) ([]byte, error)

// RegisterOpenAPI voegt de edition-routes toe aan het platformdocument.
// Het platformdocument wordt eenmalig tijdens registratie ingelezen.
func RegisterOpenAPI(mux *http.ServeMux, root http.Handler) {
	base := httptest.NewRecorder()
	root.ServeHTTP(base, httptest.NewRequest(http.MethodGet, "/openapi.json", nil))
	doc, err := platform.MergeOpenAPI(base.Body.Bytes(), editionOpenAPI)
	if err != nil {
		log.Printf("waarschuwing: edition OpenAPI toevoegen mislukt: %v", err)
		mux.Handle("GET /openapi.json", root)
		return
	}
	if OpenAPIFinish != nil {
		if done, ferr := OpenAPIFinish(doc); ferr != nil {
			log.Printf("waarschuwing: OpenAPI aanvullen mislukt: %v", ferr)
		} else {
			doc = done
		}
	}
	mux.HandleFunc("GET /openapi.json", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(doc)
	})
}
