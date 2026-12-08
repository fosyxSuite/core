// Code gegenereerd door DevTeam2 uit spec.yaml. NIET MET DE HAND WIJZIGEN: pas de spec aan.

package hosts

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

// createHost — POST /api/v1/hosts
func (h handlers) createHost(w http.ResponseWriter, r *http.Request) {
	var req CreateHostRequest
	if !platform.ReadJSON(w, r, &req.Body) {
		return
	}
	who, _ := platform.PrincipalFrom(r.Context())
	res, err := CreateHost(r.Context(), h.env, who, req)
	if err != nil {
		writeErr(w, err)
		return
	}
	platform.WriteJSON(w, 201, res)
}

// checkHostConnection — POST /api/v1/hosts/check
func (h handlers) checkHostConnection(w http.ResponseWriter, r *http.Request) {
	var req CheckHostConnectionRequest
	if !platform.ReadJSON(w, r, &req.Body) {
		return
	}
	who, _ := platform.PrincipalFrom(r.Context())
	res, err := CheckHostConnection(r.Context(), h.env, who, req)
	if err != nil {
		writeErr(w, err)
		return
	}
	platform.WriteJSON(w, 200, res)
}

// listHosts — GET /api/v1/hosts
func (h handlers) listHosts(w http.ResponseWriter, r *http.Request) {
	var req ListHostsRequest
	who, _ := platform.PrincipalFrom(r.Context())
	res, err := ListHosts(r.Context(), h.env, who, req)
	if err != nil {
		writeErr(w, err)
		return
	}
	platform.WriteJSON(w, 200, res)
}

// getHostOverview — GET /api/v1/hosts/overview
func (h handlers) getHostOverview(w http.ResponseWriter, r *http.Request) {
	var req GetHostOverviewRequest
	who, _ := platform.PrincipalFrom(r.Context())
	res, err := GetHostOverview(r.Context(), h.env, who, req)
	if err != nil {
		writeErr(w, err)
		return
	}
	platform.WriteJSON(w, 200, res)
}

// getHost — GET /api/v1/hosts/{id}
func (h handlers) getHost(w http.ResponseWriter, r *http.Request) {
	var req GetHostRequest
	if v, ok := platform.PathInt64(r, "id"); ok {
		req.ID = v
	} else {
		platform.WriteError(w, http.StatusBadRequest, "invalid id")
		return
	}
	who, _ := platform.PrincipalFrom(r.Context())
	res, err := GetHost(r.Context(), h.env, who, req)
	if err != nil {
		writeErr(w, err)
		return
	}
	platform.WriteJSON(w, 200, res)
}

// getHostHistory — GET /api/v1/hosts/{id}/history
func (h handlers) getHostHistory(w http.ResponseWriter, r *http.Request) {
	var req GetHostHistoryRequest
	if v, ok := platform.PathInt64(r, "id"); ok {
		req.ID = v
	} else {
		platform.WriteError(w, http.StatusBadRequest, "invalid id")
		return
	}
	who, _ := platform.PrincipalFrom(r.Context())
	res, err := GetHostHistory(r.Context(), h.env, who, req)
	if err != nil {
		writeErr(w, err)
		return
	}
	platform.WriteJSON(w, 200, res)
}

// deleteHost — DELETE /api/v1/hosts/{id}
func (h handlers) deleteHost(w http.ResponseWriter, r *http.Request) {
	var req DeleteHostRequest
	if v, ok := platform.PathInt64(r, "id"); ok {
		req.ID = v
	} else {
		platform.WriteError(w, http.StatusBadRequest, "invalid id")
		return
	}
	who, _ := platform.PrincipalFrom(r.Context())
	if err := DeleteHost(r.Context(), h.env, who, req); err != nil {
		writeErr(w, err)
		return
	}
	platform.WriteJSON(w, 204, nil)
}

// listContainers — GET /api/v1/hosts/{id}/containers
func (h handlers) listContainers(w http.ResponseWriter, r *http.Request) {
	var req ListContainersRequest
	if v, ok := platform.PathInt64(r, "id"); ok {
		req.ID = v
	} else {
		platform.WriteError(w, http.StatusBadRequest, "invalid id")
		return
	}
	who, _ := platform.PrincipalFrom(r.Context())
	res, err := ListContainers(r.Context(), h.env, who, req)
	if err != nil {
		writeErr(w, err)
		return
	}
	platform.WriteJSON(w, 200, res)
}

// listTemplates — GET /api/v1/hosts/{id}/templates
func (h handlers) listTemplates(w http.ResponseWriter, r *http.Request) {
	var req ListTemplatesRequest
	if v, ok := platform.PathInt64(r, "id"); ok {
		req.ID = v
	} else {
		platform.WriteError(w, http.StatusBadRequest, "invalid id")
		return
	}
	req.Q = r.URL.Query().Get("q")
	who, _ := platform.PrincipalFrom(r.Context())
	res, err := ListTemplates(r.Context(), h.env, who, req)
	if err != nil {
		writeErr(w, err)
		return
	}
	platform.WriteJSON(w, 200, res)
}

// downloadTemplate — POST /api/v1/hosts/{id}/templates/download
func (h handlers) downloadTemplate(w http.ResponseWriter, r *http.Request) {
	var req DownloadTemplateRequest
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
	res, err := DownloadTemplate(r.Context(), h.env, who, req)
	if err != nil {
		writeErr(w, err)
		return
	}
	platform.WriteJSON(w, 202, res)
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
