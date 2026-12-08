package modules

import (
	"reflect"
	"strings"
	"testing"
)

func e(naam string, deps ...string) CatalogEntry {
	if deps == nil {
		deps = []string{}
	}
	return CatalogEntry{Naam: naam, Versie: "1.0.0", Edities: []string{"CE"}, Afhankelijkheden: deps, MVPKlaar: true}
}

func TestIsSemver(t *testing.T) {
	for s, want := range map[string]bool{
		"1.0.0": true, "0.1.0": true, "10.20.30": true, "1.0.0-rc.1": true, "2.3.4+b5": true,
		"": false, "1.0": false, "v1.0.0": false, "01.0.0": false, "1.0.0-": false, "1.0.x": false,
	} {
		if got := IsSemver(s); got != want {
			t.Errorf("IsSemver(%q) = %v", s, got)
		}
	}
}

func TestValidateCatalog(t *testing.T) {
	bad := e("X")
	bad.Versie = "1.0"
	badEd := e("Y")
	badEd.Edities = []string{"XX"}
	noEd := e("Z")
	noEd.Edities = nil
	cases := []struct {
		name string
		c    []CatalogEntry
		want string // "" = geldig
	}{
		{"leeg", nil, ""},
		{"geldig", []CatalogEntry{e("A", "B"), e("B")}, ""},
		{"kring", []CatalogEntry{e("A", "B"), e("B", "A")}, "A -> B -> A"},
		{"zelf", []CatalogEntry{e("A", "A")}, "kring"},
		{"onbekend", []CatalogEntry{e("A", "Nope")}, `"Nope"`},
		{"dubbel", []CatalogEntry{e("A"), e("a")}, "dubbele"},
		{"versie", []CatalogEntry{bad}, "ongeldige versie"},
		{"editie", []CatalogEntry{badEd}, "ongeldige editie"},
		{"geen editie", []CatalogEntry{noEd}, "ongeldige editie"},
		{"hoofdletters", []CatalogEntry{e("A", "b"), e("B")}, ""},
	}
	for _, c := range cases {
		err := ValidateCatalog(c.c)
		if c.want == "" && err != nil {
			t.Errorf("%s: %v", c.name, err)
		}
		if c.want != "" && (err == nil || !strings.Contains(err.Error(), c.want)) {
			t.Errorf("%s: fout %v mist %q", c.name, err, c.want)
		}
	}
}

func TestParseCatalog(t *testing.T) {
	c, err := ParseCatalog([]byte(`[{"naam":"A","versie":"1.0.0","edities":["CE"],"mvp_klaar":true}]`))
	if err != nil || len(c) != 1 || c[0].Afhankelijkheden == nil {
		t.Fatalf("%v %v", c, err)
	}
	if _, err := ParseCatalog([]byte(`{kapot`)); err == nil || !strings.HasPrefix(err.Error(), "catalogus: ") {
		t.Fatalf("json: %v", err)
	}
	_, err = ParseCatalog([]byte(`[{"naam":"A","versie":"1.0.0","edities":["CE"],"afhankelijkheden":["B"]},{"naam":"B","versie":"1.0.0","edities":["CE"],"afhankelijkheden":["A"]}]`))
	if err == nil || !strings.Contains(err.Error(), "A -> B -> A") || !strings.HasPrefix(err.Error(), "catalogus: ") {
		t.Fatalf("kring: %v", err)
	}
}

func TestEmbeddedCatalogIsValid(t *testing.T) {
	c, err := ParseCatalog(catalogJSON)
	if err != nil || len(c) < 3 {
		t.Fatalf("%v %v", len(c), err)
	}
	for _, name := range []string{"FosyxDBM", "fosyxdbm"} {
		if _, ok := FindModule(c, name); ok {
			t.Fatalf("%s mag niet meer in de catalogus staan", name)
		}
	}
	for _, m := range c {
		for _, d := range m.Afhankelijkheden {
			if strings.EqualFold(d, "FosyxDBM") {
				t.Fatalf("%s hangt nog van FosyxDBM af", m.Naam)
			}
		}
	}
	_, missing, err := ResolveInstall(c, "FosyxLog", map[string]bool{})
	if err != nil || len(missing) != 0 {
		t.Fatalf("FosyxLog moet zonder ontbrekende afhankelijkheden kunnen: %v %v", missing, err)
	}
	_, missing, err = ResolveInstall(c, "FosyxData", map[string]bool{})
	if err != nil || !reflect.DeepEqual(missing, []string{"FosyxLog"}) {
		t.Fatalf("%v %v", missing, err)
	}
}

func TestFindModuleIgnoresCase(t *testing.T) {
	c := []CatalogEntry{e("FosyxLog")}
	if got, ok := FindModule(c, "fOsYxLoG"); !ok || got.Naam != "FosyxLog" {
		t.Fatalf("%v %v", got, ok)
	}
	if _, ok := FindModule(c, "nope"); ok {
		t.Fatal("onbekend gevonden")
	}
}

func TestInstalledSetLowercasesNames(t *testing.T) {
	s := InstalledSet([]InstalledModule{{Name: "FosyxLog"}})
	if !s["fosyxlog"] || len(s) != 1 {
		t.Fatalf("%v", s)
	}
	if got := InstalledSet(nil); got == nil || len(got) != 0 {
		t.Fatalf("%v", got)
	}
}

func TestResolveInstall(t *testing.T) {
	chain := []CatalogEntry{e("A", "B"), e("B", "C"), e("C")}
	diamond := []CatalogEntry{e("A", "B", "C"), e("B", "D"), e("C", "D"), e("D")}
	cases := []struct {
		name      string
		c         []CatalogEntry
		naam      string
		installed map[string]bool
		order     []string
		missing   []string
	}{
		{"geen afhankelijkheden", chain, "C", nil, []string{"C"}, []string{}},
		{"meerdere niveaus", chain, "A", nil, []string{"C", "B", "A"}, []string{"C", "B"}},
		{"hoofdletterongevoelig", chain, "a", nil, []string{"C", "B", "A"}, []string{"C", "B"}},
		{"dep al geinstalleerd", chain, "A", map[string]bool{"b": true}, []string{"A"}, []string{}},
		{"diepe dep geinstalleerd", chain, "A", map[string]bool{"c": true}, []string{"B", "A"}, []string{"B"}},
		{"alles geinstalleerd", chain, "A", map[string]bool{"b": true, "c": true}, []string{"A"}, []string{}},
		{"diamant zonder dubbelen", diamond, "A", nil, []string{"D", "B", "C", "A"}, []string{"D", "B", "C"}},
		{"zelf al geinstalleerd", chain, "A", map[string]bool{"a": true}, []string{"A"}, []string{}},
	}
	for _, c := range cases {
		order, missing, err := ResolveInstall(c.c, c.naam, c.installed)
		if err != nil || !reflect.DeepEqual(order, c.order) || !reflect.DeepEqual(missing, c.missing) {
			t.Errorf("%s: order=%v missing=%v err=%v", c.name, order, missing, err)
		}
	}
}

func TestResolveInstallErrors(t *testing.T) {
	if _, _, err := ResolveInstall([]CatalogEntry{e("A", "B"), e("B", "A")}, "A", nil); err == nil || !strings.Contains(err.Error(), "A -> B -> A") {
		t.Errorf("kring: %v", err)
	}
	if _, _, err := ResolveInstall([]CatalogEntry{e("A", "Nope")}, "A", nil); err == nil || !strings.Contains(err.Error(), "Nope") {
		t.Errorf("onbekende afhankelijkheid: %v", err)
	}
	if _, _, err := ResolveInstall([]CatalogEntry{e("A")}, "Nope", nil); err == nil || !strings.Contains(err.Error(), "Nope") {
		t.Errorf("onbekende module: %v", err)
	}
}

func TestNotInstallableReason(t *testing.T) {
	x := e("X")
	if NotInstallableReason(x) != "" {
		t.Fatal("mvp_klaar moet geen reden geven")
	}
	x.MVPKlaar = false
	if NotInstallableReason(x) != MsgNotMVPReady {
		t.Fatal("reden ontbreekt")
	}
}

func TestBuildModuleView(t *testing.T) {
	c := []CatalogEntry{e("A", "B"), e("B")}
	c[1].MVPKlaar = false
	v, err := BuildModuleView(c, c[0], map[string]bool{})
	if err != nil || v.Naam != "A" || !v.Installeerbaar || v.Reden != "" || v.Geinstalleerd ||
		!reflect.DeepEqual(v.Ontbrekend, []string{"B"}) || !reflect.DeepEqual(v.Installatievolgorde, []string{"B", "A"}) {
		t.Fatalf("%+v %v", v, err)
	}
	v, _ = BuildModuleView(c, c[1], map[string]bool{"b": true})
	if v.Installeerbaar || v.Reden == "" || !v.Geinstalleerd || v.Ontbrekend == nil || len(v.Ontbrekend) != 0 ||
		!reflect.DeepEqual(v.Installatievolgorde, []string{"B"}) {
		t.Fatalf("%+v", v)
	}
	if v.Edities == nil || v.Afhankelijkheden == nil {
		t.Fatal("lijsten mogen niet nil zijn")
	}
}

func TestBuildModulePage(t *testing.T) {
	p := BuildModulePage(nil, nil)
	if p.Items == nil || p.Total != 0 {
		t.Fatalf("%+v", p)
	}
	p = BuildModulePage([]CatalogEntry{e("A"), e("B")}, map[string]bool{"a": true})
	if p.Total != 2 || len(p.Items) != 2 || p.Items[0].Naam != "A" || !p.Items[0].Geinstalleerd || p.Items[1].Geinstalleerd {
		t.Fatalf("%+v", p)
	}
}
