package settings

import (
	"context"
	"errors"
	"log"
	"net/http"
	"strings"

	"fosyx-platform/features/modules"
	"fosyx-platform/platform"
)

// Routes zijn de patronen die Mount koppelt.
var Routes = []string{"GET /api/v1/settings/platform", "PUT /api/v1/settings/platform"}

type handlers struct {
	repo  Repo
	mods  InstalledModules
	mover Mover
}

// unavailableMover is de voorlopige mover: geeft altijd een nette fout.
type unavailableMover struct{}

func (unavailableMover) Move(context.Context, Settings, Settings) error {
	return errors.New("overzetten nog niet beschikbaar")
}

// storeModules leest de geïnstalleerde modules uit de modulestore.
type storeModules struct{ st modules.Store }

func (s storeModules) Installed(ctx context.Context) (map[string]bool, error) {
	return installedFromStore(ctx, s.st), nil
}

// installedFromStore geeft de geïnstalleerde modules (naam in kleine letters); bij ontbrekende gegevens: leeg.
func installedFromStore(ctx context.Context, st modules.Store) map[string]bool {
	out := map[string]bool{}
	if st == nil {
		return out
	}
	rows, err := st.ListInstalledModule(ctx, 1000, 0)
	if err != nil {
		return out
	}
	for _, r := range rows {
		out[strings.ToLower(r.Name)] = true
	}
	return out
}

// Mount koppelt GET/PUT /api/v1/settings/platform (alleen admin). Geeft nooit paniek.
func Mount(mux *http.ServeMux, deps platform.Deps) {
	if deps.Auth == nil {
		return
	}
	var repo Repo = NewMemRepo()
	var ms modules.Store = modules.NewMemStore()
	if deps.DB != nil {
		repo = NewSQLRepo(deps.DB)
		ms = modules.NewSQLStore(deps.DB)
	}
	h := handlers{repo: repo, mods: storeModules{st: ms}, mover: unavailableMover{}}
	mux.Handle("GET /api/v1/settings/platform", deps.Auth.Protect(h.get, "admin"))
	mux.Handle("PUT /api/v1/settings/platform", deps.Auth.Protect(h.put, "admin"))
}

func fail(w http.ResponseWriter, err error) {
	var pe *PlanError
	if errors.As(err, &pe) {
		platform.WriteError(w, pe.Status, pe.Msg)
		return
	}
	log.Printf("fout: settings: %v", err)
	platform.WriteError(w, http.StatusInternalServerError, "internal error")
}

func (h handlers) get(w http.ResponseWriter, r *http.Request) {
	s, err := h.repo.Load(r.Context())
	if err != nil {
		fail(w, err)
		return
	}
	platform.WriteJSON(w, http.StatusOK, s)
}

func (h handlers) put(w http.ResponseWriter, r *http.Request) {
	var in Input
	if !platform.ReadJSON(w, r, &in) {
		return
	}
	if pe := ValidateInput(in); pe != nil {
		fail(w, pe)
		return
	}
	ctx := r.Context()
	cur, err := h.repo.Load(ctx)
	if err != nil {
		fail(w, err)
		return
	}
	inst, err := h.mods.Installed(ctx)
	if err != nil {
		fail(w, err)
		return
	}
	d, pe := Plan(cur, in, inst)
	if pe != nil {
		fail(w, pe)
		return
	}
	if d.NeedMove {
		if err := h.mover.Move(ctx, cur, d.Next); err != nil {
			platform.WriteError(w, http.StatusServiceUnavailable, err.Error())
			return
		}
	}
	if err := h.repo.Save(ctx, d.Next); err != nil {
		fail(w, err)
		return
	}
	platform.WriteJSON(w, http.StatusOK, d.Next)
}
