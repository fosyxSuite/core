// Code gegenereerd door DevTeam2 uit spec.yaml. NIET MET DE HAND WIJZIGEN: pas de spec aan.

package sqlconsole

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

// openSession — POST /api/v1/databases/sqlconsole/sessions
func (h handlers) openSession(w http.ResponseWriter, r *http.Request) {
	var req OpenSessionRequest
	if !platform.ReadJSON(w, r, &req.Body) {
		return
	}
	who, _ := platform.PrincipalFrom(r.Context())
	res, err := OpenSession(r.Context(), h.env, who, req)
	if err != nil {
		writeErr(w, err)
		return
	}
	platform.WriteJSON(w, 201, res)
}

// runQuery — POST /api/v1/databases/sqlconsole/sessions/{id}/query
func (h handlers) runQuery(w http.ResponseWriter, r *http.Request) {
	var req RunQueryRequest
	req.ID = r.PathValue("id")
	if !platform.ReadJSON(w, r, &req.Body) {
		return
	}
	who, _ := platform.PrincipalFrom(r.Context())
	res, err := RunQuery(r.Context(), h.env, who, req)
	if err != nil {
		writeErr(w, err)
		return
	}
	platform.WriteJSON(w, 200, res)
}

// closeSession — DELETE /api/v1/databases/sqlconsole/sessions/{id}
func (h handlers) closeSession(w http.ResponseWriter, r *http.Request) {
	var req CloseSessionRequest
	req.ID = r.PathValue("id")
	who, _ := platform.PrincipalFrom(r.Context())
	if err := CloseSession(r.Context(), h.env, who, req); err != nil {
		writeErr(w, err)
		return
	}
	platform.WriteJSON(w, 204, nil)
}

// listHistory — GET /api/v1/databases/sqlconsole/history
func (h handlers) listHistory(w http.ResponseWriter, r *http.Request) {
	var req ListHistoryRequest
	if s := r.URL.Query().Get("cluster"); s != "" {
		v, err := parse_int64(s)
		if err != nil {
			platform.WriteError(w, http.StatusBadRequest, "invalid cluster")
			return
		}
		req.Cluster = v
	}
	if s := r.URL.Query().Get("after"); s != "" {
		v, err := parse_int64(s)
		if err != nil {
			platform.WriteError(w, http.StatusBadRequest, "invalid after")
			return
		}
		req.After = v
	}
	if s := r.URL.Query().Get("limit"); s != "" {
		v, err := parse_int(s)
		if err != nil {
			platform.WriteError(w, http.StatusBadRequest, "invalid limit")
			return
		}
		req.Limit = v
	}
	who, _ := platform.PrincipalFrom(r.Context())
	res, err := ListHistory(r.Context(), h.env, who, req)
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
