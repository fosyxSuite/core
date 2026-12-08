// Code gegenereerd door DevTeam2 uit spec.yaml. NIET MET DE HAND WIJZIGEN: pas de spec aan.

package dbpct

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

// execCommand — POST /api/v1/hosts/{id}/containers/{vmid}/exec
func (h handlers) execCommand(w http.ResponseWriter, r *http.Request) {
	var req ExecCommandRequest
	if v, ok := platform.PathInt64(r, "id"); ok {
		req.ID = v
	} else {
		platform.WriteError(w, http.StatusBadRequest, "invalid id")
		return
	}
	req.Vmid = r.PathValue("vmid")
	if !platform.ReadJSON(w, r, &req.Body) {
		return
	}
	who, _ := platform.PrincipalFrom(r.Context())
	res, err := ExecCommand(r.Context(), h.env, who, req)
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
