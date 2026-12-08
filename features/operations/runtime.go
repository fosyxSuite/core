package operations

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"sync"
	"time"

	"fosyx-platform/platform"
)

// Catalog levert de stappen van een operatietype (de echte stappen gebruiken Core-hosts, dbpct en secrets en
// komen uit latere items). Tests gebruiken een nep-catalogus.
type Catalog interface {
	StepsFor(opType string, clusterID int64) ([]StepDef, error)
}

// Runtime is de configuratie van de engine: de catalogus en hoe achtergrondwerk gestart wordt (standaard een goroutine).
type Runtime struct {
	Catalog Catalog
	Go      func(func())
}

var (
	rtMu  sync.RWMutex
	rtCur Runtime
)

// SetRuntime stelt de runtime in (bij Mount, en in tests).
func SetRuntime(r Runtime) {
	rtMu.Lock()
	rtCur = r
	rtMu.Unlock()
}

func currentRuntime() Runtime {
	rtMu.RLock()
	r := rtCur
	rtMu.RUnlock()
	if r.Go == nil {
		r.Go = func(f func()) { go f() }
	}
	return r
}

// ErrNoCatalog betekent dat er geen stappen beschikbaar zijn voor dit operatietype.
var ErrNoCatalog = errors.New("geen stapcatalogus beschikbaar voor deze operatie")

// resolveDefs haalt de stapdefinities van een operatie uit de catalogus.
func resolveDefs(op Operation) ([]StepDef, error) {
	c := currentRuntime().Catalog
	if c == nil {
		return nil, ErrNoCatalog
	}
	return c.StepsFor(op.Type, op.ClusterID)
}

// launch start Execute voor opID op de achtergrond; de uitkomst staat in de operatie zelf.
func launch(st Store, now func() time.Time, opID string, defs []StepDef) {
	currentRuntime().Go(func() {
		if err := Execute(context.Background(), st, now, opID, defs); err != nil {
			log.Printf("operatie %s: uitvoeren afgebroken: %v", opID, err)
		}
	})
}

// ResumeAll voert Recover uit en start daarna elke hervatte operatie opnieuw. Ontbreken de stappen in de catalogus,
// dan faalt de stap ("geen definitie") en wordt de operatie FAILED met reden.
func ResumeAll(ctx context.Context, st Store, now func() time.Time) error {
	res, err := Recover(ctx, st, now())
	if err != nil {
		return err
	}
	for _, id := range res.ResumeIDs {
		op, err := st.GetOperation(ctx, id)
		if err != nil {
			return err
		}
		defs, derr := resolveDefs(op)
		if derr != nil {
			log.Printf("operatie %s: geen stappen gevonden: %v", id, derr)
		}
		launch(st, now, id, defs)
	}
	return nil
}

func background(st Store, now func() time.Time) {
	ctx := context.Background()
	if err := ResumeAll(ctx, st, now); err != nil {
		log.Printf("waarschuwing: operaties hervatten na herstart mislukt: %v", err)
	}
	days := RetentionDays(os.Getenv("OPERATIONS_LOG_RETENTION_DAYS"))
	for {
		if _, err := PurgeLogs(ctx, st, now(), time.Duration(days)*24*time.Hour); err != nil {
			log.Printf("waarschuwing: logregels opruimen mislukt: %v", err)
		}
		time.Sleep(24 * time.Hour)
	}
}

// Mount stelt de runtime in, maakt de indexen, koppelt de endpoints en start (met database) het herstel na herstart
// en de dagelijkse opruiming van oude logregels. cat mag nil zijn zolang er nog geen operatietypen bestaan.
func Mount(mux *http.ServeMux, deps platform.Deps, cat Catalog) {
	SetRuntime(Runtime{Catalog: cat})
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := EnsureSchema(ctx, deps); err != nil {
		log.Printf("waarschuwing: indexen van operaties aanmaken mislukt: %v", err)
	}
	Register(mux, deps)
	if deps.DB != nil {
		now := deps.Now
		if now == nil {
			now = time.Now
		}
		go background(NewSQLStore(deps.DB), now)
	}
}
