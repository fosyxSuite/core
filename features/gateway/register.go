package gateway

import (
	"net/http"
	"os"

	"fosyx-platform/platform"
)

// ConfigRoute is het patroon van het YAML-eindpunt (niet in spec.yaml: de generator kan geen rauwe YAML teruggeven).
const ConfigRoute = "GET /api/v1/gateway/apisix-config"

// Mount koppelt alle gateway-endpoints: de gegenereerde routes (Register) plus de YAML-configuratie, alleen admin.
func Mount(mux *http.ServeMux, deps platform.Deps) {
	Register(mux, deps)
	mux.Handle(ConfigRoute, deps.Auth.Protect(configHandler(deps, os.Getenv), "admin"))
}

// configHandler geeft het gegenereerde apisix.yaml als application/yaml. De uitvoer wordt eerst met ValidateConfig
// gecontroleerd; een ongeldige uitvoer is een 500 (programmeerfout), geen kapotte configuratie naar buiten.
func configHandler(deps platform.Deps, getenv func(string) string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		apps, err := LoadApps(r.Context(), deps.KV)
		if err != nil {
			platform.WriteError(w, http.StatusInternalServerError, "internal error")
			return
		}
		doc, err := GenerateConfig(apps, OptionsFromEnv(getenv))
		if err == nil {
			err = ValidateConfig(doc)
		}
		if err != nil {
			platform.WriteError(w, http.StatusInternalServerError, "internal error")
			return
		}
		w.Header().Set("Content-Type", "application/yaml; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(doc))
	}
}
