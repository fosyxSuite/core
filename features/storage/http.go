package storage

import (
	"errors"
	"io"
	"log"
	"net/http"
	"strings"

	"fosyx-platform/platform"
)

// BasePath is de voorvoegsel van alle storage-routes.
const BasePath = "/api/v1/storage"

// Routes zijn de patronen die Mount koppelt (voor de OpenAPI-contracttest). GET .../objects/{pad...} geeft
// ook ".../{pad}/versies" terug voor paden met meerdere segmenten (SplitVersionsPath).
var Routes = []string{
	"PUT " + BasePath + "/objects/{pad...}",
	"GET " + BasePath + "/objects/{pad...}",
	"DELETE " + BasePath + "/objects/{pad...}",
	"GET " + BasePath + "/objects",
	"GET " + BasePath + "/objects/{pad}/versies",
	"GET " + BasePath + "/quota",
}

type handlers struct{ st Storage }

// Mount koppelt de storage-API; elke route alleen voor rol admin (ook voor apps).
func Mount(mux *http.ServeMux, deps platform.Deps, st Storage) {
	register(mux, handlers{st: st}, func(f http.HandlerFunc) http.Handler {
		return deps.Auth.Protect(f, "admin")
	})
}

func register(mux *http.ServeMux, h handlers, wrap func(http.HandlerFunc) http.Handler) {
	o := BasePath + "/objects"
	mux.Handle("PUT "+o+"/{pad...}", wrap(h.put))
	mux.Handle("GET "+o+"/{pad...}", wrap(h.get))
	mux.Handle("DELETE "+o+"/{pad...}", wrap(h.remove))
	mux.Handle("GET "+o, wrap(h.list))
	mux.Handle("GET "+o+"/{pad}/versies", wrap(h.versionsOne))
	mux.Handle("GET "+BasePath+"/quota", wrap(h.quota))
}

func fail(w http.ResponseWriter, err error) {
	st := StatusForError(err)
	if st == http.StatusInternalServerError {
		log.Printf("fout: storage: %v", err)
		platform.WriteError(w, st, "internal error")
		return
	}
	platform.WriteError(w, st, err.Error())
}

// tenant geeft de tenant van het verzoek; zonder tenant is 403 al beantwoord.
func tenant(w http.ResponseWriter, r *http.Request) (string, bool) {
	who, _ := platform.PrincipalFrom(r.Context())
	t, err := TenantKey(r.Context(), who)
	if err != nil {
		fail(w, err)
		return "", false
	}
	return t, true
}

func (h handlers) put(w http.ResponseWriter, r *http.Request) {
	t, ok := tenant(w, r)
	if !ok {
		return
	}
	ct := strings.TrimSpace(r.Header.Get("Content-Type"))
	if ct == "" {
		ct = "application/octet-stream"
	}
	info, err := h.st.Put(r.Context(), t, r.PathValue("pad"), r.Body, ct)
	if err != nil {
		fail(w, err)
		return
	}
	platform.WriteJSON(w, http.StatusCreated, info)
}

func (h handlers) get(w http.ResponseWriter, r *http.Request) {
	t, ok := tenant(w, r)
	if !ok {
		return
	}
	pad := r.PathValue("pad")
	if base, isV := SplitVersionsPath(pad); isV {
		h.writeVersions(w, r, t, base)
		return
	}
	v, err := ParseVersion(r.URL.Query().Get("versie"))
	if err != nil {
		fail(w, err)
		return
	}
	rc, info, err := h.st.Get(r.Context(), t, pad, v)
	if err != nil {
		fail(w, err)
		return
	}
	defer rc.Close()
	w.Header().Set("Content-Type", info.ContentType)
	w.WriteHeader(http.StatusOK)
	_, _ = io.Copy(w, rc)
}

func (h handlers) remove(w http.ResponseWriter, r *http.Request) {
	t, ok := tenant(w, r)
	if !ok {
		return
	}
	v, err := ParseVersion(r.URL.Query().Get("versie"))
	if err == nil {
		err = h.st.Delete(r.Context(), t, r.PathValue("pad"), v)
	}
	if err != nil {
		fail(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h handlers) list(w http.ResponseWriter, r *http.Request) {
	t, ok := tenant(w, r)
	if !ok {
		return
	}
	prefix, limit, offset, err := ParseListQuery(r.URL.Query())
	if err != nil {
		fail(w, err)
		return
	}
	res, err := h.st.List(r.Context(), t, prefix, limit, offset)
	if err != nil {
		fail(w, err)
		return
	}
	if res.Items == nil {
		res.Items = []ObjectInfo{}
	}
	platform.WriteJSON(w, http.StatusOK, res)
}

func (h handlers) versionsOne(w http.ResponseWriter, r *http.Request) {
	if t, ok := tenant(w, r); ok {
		h.writeVersions(w, r, t, r.PathValue("pad"))
	}
}

func (h handlers) writeVersions(w http.ResponseWriter, r *http.Request, t, pad string) {
	vs, err := h.st.Versions(r.Context(), t, pad)
	if err != nil {
		fail(w, err)
		return
	}
	platform.WriteJSON(w, http.StatusOK, vs)
}

func (h handlers) quota(w http.ResponseWriter, r *http.Request) {
	t, ok := tenant(w, r)
	if !ok {
		return
	}
	u, err := h.st.Usage(r.Context(), t)
	if err != nil {
		fail(w, err)
		return
	}
	platform.WriteJSON(w, http.StatusOK, u)
}

var _ = errors.Is
