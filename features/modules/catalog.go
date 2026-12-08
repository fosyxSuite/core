package modules

import (
	_ "embed"
	"sync"
)

//go:embed catalog.json
var catalogJSON []byte

var (
	catalogMu  sync.Mutex
	catalog    []CatalogEntry
	catalogErr error
	loaded     bool
)

func ensureLoaded() {
	if loaded {
		return
	}
	catalog, catalogErr = ParseCatalog(catalogJSON)
	loaded = true
}

// Start laadt en valideert de ingebedde catalogus. Een fout betekent: de server mag niet starten.
func Start() error {
	catalogMu.Lock()
	defer catalogMu.Unlock()
	ensureLoaded()
	return catalogErr
}

// CurrentCatalog geeft de geladen catalogus (leeg als het laden mislukte).
func CurrentCatalog() []CatalogEntry {
	catalogMu.Lock()
	defer catalogMu.Unlock()
	ensureLoaded()
	return catalog
}

// SetCatalog vervangt de catalogus (tests) en geeft een functie die het herstelt.
func SetCatalog(c []CatalogEntry) (restore func()) {
	catalogMu.Lock()
	defer catalogMu.Unlock()
	ensureLoaded()
	oldC, oldE := catalog, catalogErr
	catalog, catalogErr = c, nil
	return func() {
		catalogMu.Lock()
		defer catalogMu.Unlock()
		catalog, catalogErr = oldC, oldE
	}
}
