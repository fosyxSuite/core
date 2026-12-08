// Code gegenereerd door DevTeam2 uit spec.yaml. NIET MET DE HAND WIJZIGEN: pas de spec aan.

package audit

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

// createEvent — POST /api/v1/audit/events
func (h handlers) createEvent(w http.ResponseWriter, r *http.Request) {
	var req CreateEventRequest
	if !platform.ReadJSON(w, r, &req.Body) {
		return
	}
	who, _ := platform.PrincipalFrom(r.Context())
	res, err := CreateEvent(r.Context(), h.env, who, req)
	if err != nil {
		writeErr(w, err)
		return
	}
	platform.WriteJSON(w, 201, res)
}

// listEvents — GET /api/v1/audit/events
func (h handlers) listEvents(w http.ResponseWriter, r *http.Request) {
	var req ListEventsRequest
	if s := r.URL.Query().Get("limit"); s != "" {
		v, err := parse_int(s)
		if err != nil {
			platform.WriteError(w, http.StatusBadRequest, "invalid limit")
			return
		}
		req.Limit = v
	}
	req.After = r.URL.Query().Get("after")
	req.Actor = r.URL.Query().Get("actor")
	req.Action = r.URL.Query().Get("action")
	req.Entity = r.URL.Query().Get("entity")
	req.EntityID = r.URL.Query().Get("entity_id")
	req.From = r.URL.Query().Get("from")
	req.Tot = r.URL.Query().Get("tot")
	who, _ := platform.PrincipalFrom(r.Context())
	res, err := ListEvents(r.Context(), h.env, who, req)
	if err != nil {
		writeErr(w, err)
		return
	}
	platform.WriteJSON(w, 200, res)
}

// replaceEvent — PUT /api/v1/audit/events/{id}
func (h handlers) replaceEvent(w http.ResponseWriter, r *http.Request) {
	var req ReplaceEventRequest
	req.ID = r.PathValue("id")
	who, _ := platform.PrincipalFrom(r.Context())
	if err := ReplaceEvent(r.Context(), h.env, who, req); err != nil {
		writeErr(w, err)
		return
	}
	platform.WriteJSON(w, 204, nil)
}

// patchEvent — PATCH /api/v1/audit/events/{id}
func (h handlers) patchEvent(w http.ResponseWriter, r *http.Request) {
	var req PatchEventRequest
	req.ID = r.PathValue("id")
	who, _ := platform.PrincipalFrom(r.Context())
	if err := PatchEvent(r.Context(), h.env, who, req); err != nil {
		writeErr(w, err)
		return
	}
	platform.WriteJSON(w, 204, nil)
}

// deleteEvent — DELETE /api/v1/audit/events/{id}
func (h handlers) deleteEvent(w http.ResponseWriter, r *http.Request) {
	var req DeleteEventRequest
	req.ID = r.PathValue("id")
	who, _ := platform.PrincipalFrom(r.Context())
	if err := DeleteEvent(r.Context(), h.env, who, req); err != nil {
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
