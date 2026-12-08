// Code gegenereerd door DevTeam2 uit spec.yaml. NIET MET DE HAND WIJZIGEN: pas de spec aan.

package logs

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

// createLog — POST /api/v1/logs
func (h handlers) createLog(w http.ResponseWriter, r *http.Request) {
	var req CreateLogRequest
	if !platform.ReadJSON(w, r, &req.Body) {
		return
	}
	who, _ := platform.PrincipalFrom(r.Context())
	res, err := CreateLog(r.Context(), h.env, who, req)
	if err != nil {
		writeErr(w, err)
		return
	}
	platform.WriteJSON(w, 201, res)
}

// searchLogs — GET /api/v1/logs
func (h handlers) searchLogs(w http.ResponseWriter, r *http.Request) {
	var req SearchLogsRequest
	req.TenantID = r.URL.Query().Get("tenant_id")
	req.From = r.URL.Query().Get("from")
	req.Until = r.URL.Query().Get("until")
	req.Source = r.URL.Query().Get("source")
	req.Text = r.URL.Query().Get("text")
	who, _ := platform.PrincipalFrom(r.Context())
	res, err := SearchLogs(r.Context(), h.env, who, req)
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
