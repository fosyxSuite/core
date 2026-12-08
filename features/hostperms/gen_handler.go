// Code gegenereerd door DevTeam2 uit spec.yaml. NIET MET DE HAND WIJZIGEN: pas de spec aan.

package hostperms

import (
	"errors"
	"fosyx-platform/platform"
	"log"
	"net/http"
	"strings"
)

type handlers struct {
	env Env
}

// getPermissions — GET /api/v1/hosts/{id}/permissions
func (h handlers) getPermissions(w http.ResponseWriter, r *http.Request) {
	var req GetPermissionsRequest
	if v, ok := platform.PathInt64(r, "id"); ok {
		req.ID = v
	} else {
		platform.WriteError(w, http.StatusBadRequest, "invalid id")
		return
	}
	who, _ := platform.PrincipalFrom(r.Context())
	res, err := GetPermissions(r.Context(), h.env, who, req)
	if err != nil {
		writeErr(w, err)
		return
	}
	platform.WriteJSON(w, 200, res)
}

// fixPermissions — POST /api/v1/hosts/{id}/permissions/fix
func (h handlers) fixPermissions(w http.ResponseWriter, r *http.Request) {
	var req FixPermissionsRequest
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
	res, err := FixPermissions(r.Context(), h.env, who, req)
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
