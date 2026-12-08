package moddb

import (
	"context"
	"crypto/rand"
	"database/sql"
	"io"
	"log"
	"net/http"
	"os"
	"strings"

	"fosyx-platform/platform"
)

// Runtime is wat de acties naast Env nodig hebben; de mount-laag zet hem per verzoek in de context.
type Runtime struct {
	Admin SQLAdmin
	Addr  string
	Rand  io.Reader
}

type runtimeKey struct{}

// WithRuntime geeft een context met rt (ook voor tests).
func WithRuntime(ctx context.Context, rt Runtime) context.Context {
	return context.WithValue(ctx, runtimeKey{}, rt)
}

// needRuntime haalt de Runtime uit ctx; zonder runtime een lege (geen beheerverbinding, echte willekeur).
func needRuntime(ctx context.Context) Runtime {
	rt, _ := ctx.Value(runtimeKey{}).(Runtime)
	return rt
}

// Service bouwt de service voor deze omgeving.
func (rt Runtime) Service(env Env) Service {
	r := rt.Rand
	if r == nil {
		r = rand.Reader
	}
	return Service{Store: env.Store, Admin: rt.Admin, Addr: rt.Addr, Rand: r, Now: env.Now}
}

// RuntimeFromEnv leest MODULE_DB_ADDR (één adres; CE heeft één node), MODULE_DB_ADMIN_USER (standaard yugabyte),
// MODULE_DB_ADMIN_PASSWORD en MODULE_DB_ADMIN_DB (standaard yugabyte). Zonder adres: geen Admin (waarschuwing in de log).
func RuntimeFromEnv(getenv func(string) string) Runtime {
	addr := strings.TrimSpace(getenv("MODULE_DB_ADDR"))
	rt := Runtime{Addr: addr, Rand: rand.Reader}
	if addr == "" {
		log.Print("waarschuwing: MODULE_DB_ADDR niet gezet; modules krijgen geen eigen database")
		return rt
	}
	user, db := orDefault(getenv("MODULE_DB_ADMIN_USER"), "yugabyte"), orDefault(getenv("MODULE_DB_ADMIN_DB"), "yugabyte")
	conn, err := sql.Open("pgx", BuildDSN(addr, user, getenv("MODULE_DB_ADMIN_PASSWORD"), db))
	if err != nil {
		log.Printf("waarschuwing: databasebeheer niet beschikbaar: %v", err)
		return rt
	}
	rt.Admin = PGAdmin{DB: conn}
	return rt
}

func orDefault(s, def string) string {
	if s = strings.TrimSpace(s); s != "" {
		return s
	}
	return def
}

// NewStore kiest de opslag: SQL als deps.DB gezet is, anders geheugen.
func NewStore(deps platform.Deps) Store {
	if deps.DB != nil {
		return NewSQLStore(deps.DB)
	}
	return NewMemStore()
}

// Mount koppelt de endpoints en geeft de Service terug voor installs.
func Mount(mux *http.ServeMux, deps platform.Deps) Service {
	store := NewStore(deps)
	rt := RuntimeFromEnv(os.Getenv)
	MountWith(mux, deps, store, rt)
	return rt.Service(Env{Store: store, Now: deps.Now, Events: deps.Events, Deps: deps})
}

// MountWith koppelt alle endpoints uit Routes met opslag en runtime van de aanroeper. Houd gelijk aan Register in gen_routes.go.
func MountWith(mux *http.ServeMux, deps platform.Deps, store Store, rt Runtime) {
	h := handlers{env: Env{Store: store, Now: deps.Now, Events: deps.Events, Deps: deps}}
	mux.Handle("POST /api/v1/modules/{naam}/database", deps.Auth.Protect(withRuntime(rt, h.reserveDatabase), "admin"))
	mux.Handle("DELETE /api/v1/modules/{naam}/database", deps.Auth.Protect(withRuntime(rt, h.removeModuleDatabase), "admin"))
}

func withRuntime(rt Runtime, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		next(w, r.WithContext(WithRuntime(r.Context(), rt)))
	}
}
