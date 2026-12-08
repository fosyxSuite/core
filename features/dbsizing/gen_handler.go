// Code gegenereerd door DevTeam2 uit spec.yaml. NIET MET DE HAND WIJZIGEN: pas de spec aan.

package dbsizing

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

// listSupportedVersions — GET /api/v1/databases/sizing/versions
func (h handlers) listSupportedVersions(w http.ResponseWriter, r *http.Request) {
	var req ListSupportedVersionsRequest
	who, _ := platform.PrincipalFrom(r.Context())
	res, err := ListSupportedVersions(r.Context(), h.env, who, req)
	if err != nil {
		writeErr(w, err)
		return
	}
	platform.WriteJSON(w, 200, res)
}

// getHostCapacity — GET /api/v1/databases/sizing/host
func (h handlers) getHostCapacity(w http.ResponseWriter, r *http.Request) {
	var req GetHostCapacityRequest
	if s := r.URL.Query().Get("host"); s != "" {
		v, err := parse_int64(s)
		if err != nil {
			platform.WriteError(w, http.StatusBadRequest, "invalid host")
			return
		}
		req.Host = v
	}
	who, _ := platform.PrincipalFrom(r.Context())
	res, err := GetHostCapacity(r.Context(), h.env, who, req)
	if err != nil {
		writeErr(w, err)
		return
	}
	platform.WriteJSON(w, 200, res)
}

// proposeSizing — POST /api/v1/databases/sizing/proposal
func (h handlers) proposeSizing(w http.ResponseWriter, r *http.Request) {
	var req ProposeSizingRequest
	if !platform.ReadJSON(w, r, &req.Body) {
		return
	}
	who, _ := platform.PrincipalFrom(r.Context())
	res, err := ProposeSizing(r.Context(), h.env, who, req)
	if err != nil {
		writeErr(w, err)
		return
	}
	platform.WriteJSON(w, 200, res)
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

func parse_int64(s string) (int64, error) { return strconv.ParseInt(s, 10, 64) }
