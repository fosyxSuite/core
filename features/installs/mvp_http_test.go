package installs

import (
	"net/http"
	"strings"
	"testing"

	"fosyx-platform/features/modules"
)

// Directe API-aanroep voor een module zonder klaar MVP: 409 met vaste body, niets gestart, GET toont geen installatie.
func TestPostForModuleWithoutReadyMVPIs409WithFixedBodyAndStartsNothing(t *testing.T) {
	f, h, tok := newAPI(t)
	t.Cleanup(modules.SetCatalog([]modules.CatalogEntry{
		{Naam: "FosyxDBM", Versie: "1.2.0", Edities: []string{"CE"}, Afhankelijkheden: []string{}, MVPKlaar: false},
	}))
	rec := call(h, "POST", "/api/v1/modules/FosyxDBM/install", tok["admin"], goodBody)
	if rec.Code != http.StatusConflict {
		t.Fatalf("verwacht 409, kreeg %d: %s", rec.Code, rec.Body.String())
	}
	want := `{"error":"mvp_not_ready","message":"Het MVP van deze module is nog niet klaar; installeren is nog niet mogelijk."}`
	if strings.TrimSpace(rec.Body.String()) != want {
		t.Fatalf("onverwachte body: %s", rec.Body.String())
	}
	f.nothingCreated()
	get := call(h, "GET", "/api/v1/modules/FosyxDBM/install", tok["admin"], "")
	if get.Code != http.StatusOK || strings.TrimSpace(get.Body.String()) != "null" {
		t.Fatalf("verwacht 200 null, kreeg %d %s", get.Code, get.Body.String())
	}
}

// Een gebruiker met rol user krijgt 403 op de installatie-API.
func TestPostAsUserIs403(t *testing.T) {
	_, h, tok := newAPI(t)
	rec := call(h, "POST", "/api/v1/modules/FosyxDBM/install", tok["user"], goodBody)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("verwacht 403, kreeg %d", rec.Code)
	}
}
