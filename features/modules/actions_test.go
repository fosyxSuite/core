package modules

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"

	"fosyx-platform/platform"
)

var t0 = time.Date(2026, 12, 7, 12, 0, 0, 0, time.UTC)
var admin = platform.Principal{ID: 1, Username: "admin", Role: "admin"}

func testCatalog() []CatalogEntry {
	d := e("Delta")
	d.MVPKlaar = false
	return []CatalogEntry{e("Alfa", "Beta"), e("Beta", "Gamma"), e("Gamma"), d}
}

func setup(t *testing.T) Env {
	t.Helper()
	t.Cleanup(SetCatalog(testCatalog()))
	return NewTestEnv(t0)
}

func install(t *testing.T, env Env, name string) {
	t.Helper()
	if err := env.Store.CreateInstalledModule(context.Background(), &InstalledModule{Name: name, Version: "1.0.0", InstalledAt: t0}); err != nil {
		t.Fatal(err)
	}
}

func TestListModulesShowsWholeCatalogWithFlags(t *testing.T) {
	env := setup(t)
	install(t, env, "Gamma")
	p, err := ListModules(context.Background(), env, admin, ListModulesRequest{})
	if err != nil || p.Total != 4 || len(p.Items) != 4 {
		t.Fatalf("%+v %v", p, err)
	}
	if p.Items[2].Naam != "Gamma" || !p.Items[2].Geinstalleerd || p.Items[0].Geinstalleerd {
		t.Fatalf("%+v", p.Items)
	}
	if d := p.Items[3]; d.Naam != "Delta" || d.Installeerbaar || d.Geinstalleerd || d.Reden == "" {
		t.Fatalf("niet-MVP-module: %+v", d)
	}
}

func TestGetModuleIgnoresCaseAndReportsMissingInOrder(t *testing.T) {
	env := setup(t)
	v, err := GetModule(context.Background(), env, admin, GetModuleRequest{Naam: "aLfA"})
	if err != nil || v.Naam != "Alfa" {
		t.Fatalf("%+v %v", v, err)
	}
	if !reflect.DeepEqual(v.Ontbrekend, []string{"Gamma", "Beta"}) || !reflect.DeepEqual(v.Installatievolgorde, []string{"Gamma", "Beta", "Alfa"}) {
		t.Fatalf("%+v", v)
	}
}

func TestGetModuleWithInstalledDependencyHasNothingMissing(t *testing.T) {
	env := setup(t)
	install(t, env, "Beta")
	v, err := GetModule(context.Background(), env, admin, GetModuleRequest{Naam: "Alfa"})
	if err != nil || len(v.Ontbrekend) != 0 || !reflect.DeepEqual(v.Installatievolgorde, []string{"Alfa"}) {
		t.Fatalf("%+v %v", v, err)
	}
}

func TestGetModuleUnknownIsNotFound(t *testing.T) {
	env := setup(t)
	if _, err := GetModule(context.Background(), env, admin, GetModuleRequest{Naam: "Nope"}); !errors.Is(err, ErrNotFound) {
		t.Fatalf("%v", err)
	}
}

func TestGetModuleInstalledFlagTrue(t *testing.T) {
	env := setup(t)
	install(t, env, "Alfa")
	v, err := GetModule(context.Background(), env, admin, GetModuleRequest{Naam: "alfa"})
	if err != nil || !v.Geinstalleerd {
		t.Fatalf("%+v %v", v, err)
	}
}
