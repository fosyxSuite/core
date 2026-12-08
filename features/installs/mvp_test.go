package installs

import (
	"errors"
	"testing"

	"fosyx-platform/features/modules"
)

// Een module waarvan het MVP niet klaar is, start geen installatie en zet niets in de wachtrij.
func TestStartInstallRefusesModuleWithoutReadyMVP(t *testing.T) {
	f := newFx(t)
	t.Cleanup(modules.SetCatalog([]modules.CatalogEntry{
		{Naam: "FosyxDBM", Versie: "1.2.0", Edities: []string{"CE"}, Afhankelijkheden: []string{}, MVPKlaar: false},
	}))
	_, err := f.start("FosyxDBM", f.body())
	if !errors.Is(err, ErrMVPNotReady) {
		t.Fatalf("verwacht ErrMVPNotReady, kreeg %v", err)
	}
	f.nothingCreated()
}

// Een tweede aanroep voor dezelfde module en host maakt geen tweede installatie.
func TestSecondStartDoesNotCreateSecondInstallation(t *testing.T) {
	f := newFx(t)
	first := f.startOK()
	res, err := f.start("FosyxDBM", f.body())
	if err != nil || !res.Bestaand || res.ID != first {
		t.Fatalf("verwacht bestaande installatie %d, kreeg %+v %v", first, res, err)
	}
}
