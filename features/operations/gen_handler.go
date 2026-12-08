// Code gegenereerd door DevTeam2 uit spec.yaml. NIET MET DE HAND WIJZIGEN: pas de spec aan.

package operations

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

// getOperation — GET /api/v1/operations/{id}
func (h handlers) getOperation(w http.ResponseWriter, r *http.Request) {
	var req GetOperationRequest
	req.ID = r.PathValue("id")
	who, _ := platform.PrincipalFrom(r.Context())
	res, err := GetOperation(r.Context(), h.env, who, req)
	if err != nil {
		writeErr(w, err)
		return
	}
	platform.WriteJSON(w, 200, res)
}

// listOperationLogs — GET /api/v1/operations/{id}/logs
func (h handlers) listOperationLogs(w http.ResponseWriter, r *http.Request) {
	var req ListOperationLogsRequest
	req.ID = r.PathValue("id")
	req.Step = r.URL.Query().Get("step")
	req.After = r.URL.Query().Get("after")
	req.Limit = r.URL.Query().Get("limit")
	who, _ := platform.PrincipalFrom(r.Context())
	res, err := ListOperationLogs(r.Context(), h.env, who, req)
	if err != nil {
		writeErr(w, err)
		return
	}
	platform.WriteJSON(w, 200, res)
}

// retryOperation — POST /api/v1/operations/{id}/retry
func (h handlers) retryOperation(w http.ResponseWriter, r *http.Request) {
	var req RetryOperationRequest
	req.ID = r.PathValue("id")
	who, _ := platform.PrincipalFrom(r.Context())
	res, err := RetryOperation(r.Context(), h.env, who, req)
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
