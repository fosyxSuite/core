// Code gegenereerd door DevTeam2 uit spec.yaml. NIET MET DE HAND WIJZIGEN: pas de spec aan.

package moddb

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

// reserveDatabase — POST /api/v1/modules/{naam}/database
func (h handlers) reserveDatabase(w http.ResponseWriter, r *http.Request) {
	var req ReserveDatabaseRequest
	req.Naam = r.PathValue("naam")
	who, _ := platform.PrincipalFrom(r.Context())
	res, err := ReserveDatabase(r.Context(), h.env, who, req)
	if err != nil {
		writeErr(w, err)
		return
	}
	platform.WriteJSON(w, 201, res)
}

// removeModuleDatabase — DELETE /api/v1/modules/{naam}/database
func (h handlers) removeModuleDatabase(w http.ResponseWriter, r *http.Request) {
	var req RemoveModuleDatabaseRequest
	req.Naam = r.PathValue("naam")
	req.Actie = r.URL.Query().Get("actie")
	if s := r.URL.Query().Get("bevestig"); s != "" {
		v, err := parse_bool(s)
		if err != nil {
			platform.WriteError(w, http.StatusBadRequest, "invalid bevestig")
			return
		}
		req.Bevestig = v
	}
	who, _ := platform.PrincipalFrom(r.Context())
	if err := RemoveModuleDatabase(r.Context(), h.env, who, req); err != nil {
		writeErr(w, err)
		return
	}
	platform.WriteJSON(w, 204, nil)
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
