package main

import (
	"context"
	"crypto/rand"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib" // registreert de databasedriver "pgx" (PostgreSQL)
	"github.com/jmoiron/sqlx"

	"fosyx-platform/features/audit"
	"fosyx-platform/features/auth"
	"fosyx-platform/features/dbclusters"
	"fosyx-platform/features/dbinstall"
	"fosyx-platform/features/dbpct"
	"fosyx-platform/features/dbsizing"
	"fosyx-platform/features/edition"
	"fosyx-platform/features/gateway"
	"fosyx-platform/features/gui"
	"fosyx-platform/features/hostperms"
	"fosyx-platform/features/hosts"
	"fosyx-platform/features/hosttoken"
	"fosyx-platform/features/huisstijl"
	"fosyx-platform/features/installs"
	"fosyx-platform/features/license"
	logsfeat "fosyx-platform/features/logs"
	"fosyx-platform/features/moddb"
	"fosyx-platform/features/modules"
	"fosyx-platform/features/monitoring"
	"fosyx-platform/features/operations"
	"fosyx-platform/features/outbox"
	"fosyx-platform/features/settings"
	"fosyx-platform/features/sqlconsole"
	"fosyx-platform/features/storage"
	"fosyx-platform/features/tenants"
	"fosyx-platform/platform"
)

// dbDriver is de databasedriver (PostgreSQL via pgx).
const dbDriver = "pgx"

// main start de server: configuratie, Redis (met terugval op geheugen), optionele database, seed, logdienst en HTTP.
func main() {
	cfg := platform.LoadConfig()
	ctx := context.Background()
	deps := platform.Deps{Now: time.Now, Events: platform.NewBroker(16)}
	kv, err := connectKV(ctx, cfg)
	if err != nil {
		log.Printf("waarschuwing: Redis niet beschikbaar, geheugenopslag gebruikt: %v", err)
		kv = platform.NewMemoryKV(time.Now)
	}
	deps.KV = kv
	deps.Auth = &platform.Auth{Secret: jwtSecret(cfg.JWTSecret), Now: time.Now, KV: kv}
	if cfg.DBDSN != "" {
		db, err := connectDB(cfg.DBDSN)
		if err != nil {
			log.Printf("waarschuwing: database niet beschikbaar: %v", err)
		} else {
			deps.DB = db
		}
	}
	authStore := auth.NewStore(deps)
	if err := auth.SeedOnStart(ctx, deps, authStore); err != nil {
		log.Printf("waarschuwing: startgebruikers niet aangemaakt: %v", err)
	}
	logsfeat.Start(ctx, deps)
	handler := buildHandler(deps, newMux(deps, authStore))
	addr := ":" + cfg.Port
	log.Printf("luistert op %s", addr)
	log.Fatal(http.ListenAndServe(addr, handler))
}

// jwtSecret geeft het geheim uit de omgeving; ontbreekt het, dan een willekeurig geheim voor deze run.
func jwtSecret(s string) []byte {
	if s != "" {
		return []byte(s)
	}
	log.Print("waarschuwing: JWT_SECRET niet gezet; willekeurig geheim voor deze run")
	b := make([]byte, 32)
	_, _ = rand.Read(b)
	return b
}

// connectKV verbindt met Redis uit cfg.RedisURL; zonder of met een ongeldige URL een duidelijke fout over REDIS_URL.
func connectKV(ctx context.Context, cfg platform.Config) (platform.KeyValueStore, error) {
	u := strings.TrimSpace(cfg.RedisURL)
	if u == "" {
		return nil, fmt.Errorf("REDIS_URL is niet gezet")
	}
	if !strings.HasPrefix(u, "redis://") && !strings.HasPrefix(u, "rediss://") {
		return nil, fmt.Errorf("REDIS_URL ongeldig: verwacht redis:// of rediss://")
	}
	cctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	r, err := platform.NewRedisKV(cctx, u)
	if err != nil {
		return nil, err
	}
	return r, nil
}

// connectDB opent PostgreSQL en controleert met een ping (5 s) of de database bereikbaar is.
func connectDB(dsn string) (*sqlx.DB, error) {
	db, err := sqlx.Open(dbDriver, dsn)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		_ = db.Close()
		return nil, err
	}
	return db, nil
}

// buildHandler zet de monitoringroutes (publiek, niet gelimiteerd) naast de app, die achter de rate limiter,
// de FosyxID-poort en de loginvalidatie zit. De monitor-middleware meet alles, ook geweigerde verzoeken.
func buildHandler(deps platform.Deps, app http.Handler) http.Handler {
	mon := newMonitor(deps)
	limit := platform.RateLimit(deps.KV, platform.RateLimitConfigFromEnv(os.Getenv), deps.Now)
	inner := fosyxIDLayer(os.Getenv, deps, auth.ValidateLoginBody(app))
	top := http.NewServeMux()
	mon.Register(top)
	top.Handle("/", limit(inner))
	return platform.Wrap(mon.Middleware(top))
}

// newMux koppelt alle features. De auth-opslag komt van buiten, zodat seed en endpoints dezelfde instantie delen.
// De tenantopslag wordt hier gemaakt en gedeeld door de tenant-endpoints, de inlogguard en de tenant-middleware.
// Volgorde per request: API-sleutel -> tenantcontext (tenants.MountContext) -> inlogguard (tenants.MountAuth) -> routes.
// De API-sleutellaag (auth.APIKeyLayer) zet "Bearer fxk_..." om in een korte sessie met de rol van de eigenaar.
// Zonder HOSTS_TOKEN_KEY bewaart Core zijn sleutel voor host-tokens in DATA_DIR.
func newMux(deps platform.Deps, authStore auth.Store) *http.ServeMux {
	mux := http.NewServeMux()
	root := http.NewServeMux()
	platform.RegisterRoot(root)
	mux.Handle("/", root)
	edition.RegisterOpenAPI(mux, root)
	// Features koppelen zich hier.
	huisstijl.Mount(mux)       // zelf gehoste lettertypen en tokens onder /assets/
	gui.Mount(mux, deps, root) // webinterface: GET /, /login, /modules en /gui/...
	auth.RegisterWithStore(mux, deps, authStore)
	tenantStore := tenants.NewStore(deps)
	if _, err := tenants.EnsureDefault(context.Background(), tenantStore, deps.Now()); err != nil {
		log.Printf("waarschuwing: standaardtenant niet aangemaakt: %v", err)
	}
	tenants.RegisterWithStore(mux, deps, tenantStore)
	license.Register(mux, deps)
	edition.Register(mux, deps)
	audit.Register(mux, deps)
	logsfeat.Register(mux, deps)                                          // CE-logging: POST/GET /api/v1/logs (backend via logsfeat.Start)
	storage.Mount(mux, deps, storage.StorageFromEnv(os.Getenv, deps.Now)) // objectopslag: /api/v1/storage (alleen admin, tenant uit context)
	outbox.Register(mux, deps)
	gateway.Mount(mux, deps)
	hostsRT := hosts.RuntimeForApp(os.Getenv, hostsInUse(deps)) // Proxmox-adapter (PROXMOX_FAKE=1: nep) en sleutel (HOSTS_TOKEN_KEY), gedeeld met installs en dbpct
	if len(hostsRT.Key) == 0 {
		hostsRT.Key = hosts.ResolveKey(os.Getenv, os.Getenv("DATA_DIR")) // geen HOSTS_TOKEN_KEY: eigen sleutel in DATA_DIR (0600)
	}
	hosts.MountWith(mux, deps, hostsRT)                          // meerdere Proxmox-hosts: /api/v1/hosts (+ overview, history, containers en templates)
	hostperms.Mount(mux, deps, hostsRT)                          // Proxmox-rechten van het host-token controleren en via SSH herstellen (alleen admin)
	hosttoken.Mount(mux, deps)                                   // Proxmox-token met één knop aanmaken: POST /api/v1/hosts/token-setup (alleen admin)
	dbpct.Mount(mux, deps, hostsRT)                              // commando's in LXC-containers met allowlist
	dbsizing.Mount(mux, deps, hostsRT)                           // dimensionering van databaseclusters (alleen admin)
	dbclusters.Mount(mux, deps)                                  // databaseclusters per tenant (lezen)
	dbCatalog := dbinstall.Mount(mux, deps, hostsRT)             // installatie van een cluster (alleen admin); geeft de stapcatalogus
	sqlconsole.Mount(mux, deps, hostsRT)                         // SQL-console voor clusters (alleen admin)
	operations.Mount(mux, deps, dbCatalog)                       // hervatbare operaties met stappen en logs: /api/v1/operations/{id}
	monitoring.Mount(mux, deps)                                  // status van applicaties per host
	modules.Mount(mux, deps)                                     // modulecatalogus
	settings.Mount(mux, deps)                                    // platform-instellingen: GET/PUT /api/v1/settings/platform (alleen admin)
	modDB := moddb.Mount(mux, deps)                              // eigen database en rol per module (MODULE_DB_ADDR, CE: één node)
	installs.MountWithModDB(mux, deps, hostsRT, modDBFor(modDB)) // modules installeren (+ werker)
	guarded := tenants.MountAuth(mux, authStore, tenantStore)
	outer := http.NewServeMux()
	outer.Handle("/", auth.APIKeyLayer(authStore, deps)(tenants.MountContext(guarded, deps, tenantStore)))
	return outer
}

// modDBFor geeft de database-dienst alleen aan installs als er een beheerverbinding is (MODULE_DB_ADDR gezet);
// anders nil, zodat installaties zonder database blijven werken zoals eerder.
func modDBFor(s moddb.Service) installs.ModDB {
	if !s.Configured() {
		return nil
	}
	return s
}
