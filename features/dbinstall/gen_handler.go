// Code gegenereerd door DevTeam2 uit spec.yaml. NIET MET DE HAND WIJZIGEN: pas de spec aan.

package dbinstall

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

// createCluster — POST /api/v1/databases/clusters
func (h handlers) createCluster(w http.ResponseWriter, r *http.Request) {
	var req CreateClusterRequest
	if !platform.ReadJSON(w, r, &req.Body) {
		return
	}
	who, _ := platform.PrincipalFrom(r.Context())
	res, err := CreateCluster(r.Context(), h.env, who, req)
	if err != nil {
		writeErr(w, err)
		return
	}
	platform.WriteJSON(w, 202, res)
}

// cleanupOperation — POST /api/v1/databases/operations/{id}/cleanup
func (h handlers) cleanupOperation(w http.ResponseWriter, r *http.Request) {
	var req CleanupOperationRequest
	req.ID = r.PathValue("id")
	who, _ := platform.PrincipalFrom(r.Context())
	res, err := CleanupOperation(r.Context(), h.env, who, req)
	if err != nil {
		writeErr(w, err)
		return
	}
	platform.WriteJSON(w, 201, res)
}

// keepOperation — POST /api/v1/databases/operations/{id}/keep
func (h handlers) keepOperation(w http.ResponseWriter, r *http.Request) {
	var req KeepOperationRequest
	req.ID = r.PathValue("id")
	who, _ := platform.PrincipalFrom(r.Context())
	res, err := KeepOperation(r.Context(), h.env, who, req)
	if err != nil {
		writeErr(w, err)
		return
	}
	platform.WriteJSON(w, 201, res)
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
