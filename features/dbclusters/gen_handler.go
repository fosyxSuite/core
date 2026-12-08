// Code gegenereerd door DevTeam2 uit spec.yaml. NIET MET DE HAND WIJZIGEN: pas de spec aan.

package dbclusters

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

// listClusters — GET /api/v1/databases/clusters
func (h handlers) listClusters(w http.ResponseWriter, r *http.Request) {
	var req ListClustersRequest
	if s := r.URL.Query().Get("limit"); s != "" {
		v, err := parse_int(s)
		if err != nil {
			platform.WriteError(w, http.StatusBadRequest, "invalid limit")
			return
		}
		req.Limit = v
	}
	if s := r.URL.Query().Get("after"); s != "" {
		v, err := parse_int64(s)
		if err != nil {
			platform.WriteError(w, http.StatusBadRequest, "invalid after")
			return
		}
		req.After = v
	}
	who, _ := platform.PrincipalFrom(r.Context())
	res, err := ListClusters(r.Context(), h.env, who, req)
	if err != nil {
		writeErr(w, err)
		return
	}
	platform.WriteJSON(w, 200, res)
}

// getCluster — GET /api/v1/databases/clusters/{id}
func (h handlers) getCluster(w http.ResponseWriter, r *http.Request) {
	var req GetClusterRequest
	if v, ok := platform.PathInt64(r, "id"); ok {
		req.ID = v
	} else {
		platform.WriteError(w, http.StatusBadRequest, "invalid id")
		return
	}
	who, _ := platform.PrincipalFrom(r.Context())
	res, err := GetCluster(r.Context(), h.env, who, req)
	if err != nil {
		writeErr(w, err)
		return
	}
	platform.WriteJSON(w, 200, res)
}

// startCluster — POST /api/v1/databases/clusters/{id}/start
func (h handlers) startCluster(w http.ResponseWriter, r *http.Request) {
	var req StartClusterRequest
	if v, ok := platform.PathInt64(r, "id"); ok {
		req.ID = v
	} else {
		platform.WriteError(w, http.StatusBadRequest, "invalid id")
		return
	}
	who, _ := platform.PrincipalFrom(r.Context())
	res, err := StartCluster(r.Context(), h.env, who, req)
	if err != nil {
		writeErr(w, err)
		return
	}
	platform.WriteJSON(w, 202, res)
}

// stopCluster — POST /api/v1/databases/clusters/{id}/stop
func (h handlers) stopCluster(w http.ResponseWriter, r *http.Request) {
	var req StopClusterRequest
	if v, ok := platform.PathInt64(r, "id"); ok {
		req.ID = v
	} else {
		platform.WriteError(w, http.StatusBadRequest, "invalid id")
		return
	}
	who, _ := platform.PrincipalFrom(r.Context())
	res, err := StopCluster(r.Context(), h.env, who, req)
	if err != nil {
		writeErr(w, err)
		return
	}
	platform.WriteJSON(w, 202, res)
}

// deleteCluster — DELETE /api/v1/databases/clusters/{id}
func (h handlers) deleteCluster(w http.ResponseWriter, r *http.Request) {
	var req DeleteClusterRequest
	if v, ok := platform.PathInt64(r, "id"); ok {
		req.ID = v
	} else {
		platform.WriteError(w, http.StatusBadRequest, "invalid id")
		return
	}
	who, _ := platform.PrincipalFrom(r.Context())
	if err := DeleteCluster(r.Context(), h.env, who, req); err != nil {
		writeErr(w, err)
		return
	}
	platform.WriteJSON(w, 204, nil)
}

// startNode — POST /api/v1/databases/clusters/{id}/nodes/{node}/start
func (h handlers) startNode(w http.ResponseWriter, r *http.Request) {
	var req StartNodeRequest
	if v, ok := platform.PathInt64(r, "id"); ok {
		req.ID = v
	} else {
		platform.WriteError(w, http.StatusBadRequest, "invalid id")
		return
	}
	if v, ok := platform.PathInt64(r, "node"); ok {
		req.Node = v
	} else {
		platform.WriteError(w, http.StatusBadRequest, "invalid node")
		return
	}
	who, _ := platform.PrincipalFrom(r.Context())
	res, err := StartNode(r.Context(), h.env, who, req)
	if err != nil {
		writeErr(w, err)
		return
	}
	platform.WriteJSON(w, 202, res)
}

// stopNode — POST /api/v1/databases/clusters/{id}/nodes/{node}/stop
func (h handlers) stopNode(w http.ResponseWriter, r *http.Request) {
	var req StopNodeRequest
	if v, ok := platform.PathInt64(r, "id"); ok {
		req.ID = v
	} else {
		platform.WriteError(w, http.StatusBadRequest, "invalid id")
		return
	}
	if v, ok := platform.PathInt64(r, "node"); ok {
		req.Node = v
	} else {
		platform.WriteError(w, http.StatusBadRequest, "invalid node")
		return
	}
	who, _ := platform.PrincipalFrom(r.Context())
	res, err := StopNode(r.Context(), h.env, who, req)
	if err != nil {
		writeErr(w, err)
		return
	}
	platform.WriteJSON(w, 202, res)
}

// createClusterDatabase — POST /api/v1/databases/clusters/{id}/databases
func (h handlers) createClusterDatabase(w http.ResponseWriter, r *http.Request) {
	var req CreateClusterDatabaseRequest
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
	res, err := CreateClusterDatabase(r.Context(), h.env, who, req)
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

func parse_int64(s string) (int64, error) { return strconv.ParseInt(s, 10, 64) }
