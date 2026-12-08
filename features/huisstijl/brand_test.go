package huisstijl

import (
	"encoding/xml"
	"io"
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

var hexColor = regexp.MustCompile(`#[0-9A-Fa-f]{6}`)

func readSVG(t *testing.T, name string) string {
	t.Helper()
	data, err := os.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func requireSelfContainedSVG(t *testing.T, name, svg string) {
	t.Helper()
	d := xml.NewDecoder(strings.NewReader(svg))
	for {
		_, err := d.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatalf("%s is geen goed gevormde XML: %v", name, err)
		}
	}
	rest := strings.ReplaceAll(svg, "http://www.w3.org/2000/svg", "")
	for _, bad := range []string{"<text", "font-family", "@import", "href", "http:", "https:", "<image", "<style", "<script"} {
		if strings.Contains(rest, bad) {
			t.Errorf("%s bevat %q: niet zelfstandig", name, bad)
		}
	}
}

func TestLogoVariantenHebbenDezelfdeVormenEnJuisteKleuren(t *testing.T) {
	colour := readSVG(t, "brand/fosyx-logo-color.svg")
	white := readSVG(t, "brand/fosyx-logo-white.svg")
	black := readSVG(t, "brand/fosyx-logo-black.svg")
	shape := func(s string) string { return hexColor.ReplaceAllString(s, "#X") }
	if shape(colour) != shape(white) || shape(colour) != shape(black) {
		t.Error("de drie logo's moeten dezelfde vormen en verhoudingen hebben")
	}
	for _, c := range []struct{ name, svg, want string }{
		{"wit", white, "#FFFFFF"}, {"zwart", black, "#000000"},
	} {
		for _, found := range hexColor.FindAllString(c.svg, -1) {
			if found != c.want {
				t.Errorf("logo %s bevat kleur %s", c.name, found)
			}
		}
		if !strings.Contains(c.svg, c.want) {
			t.Errorf("logo %s mist %s", c.name, c.want)
		}
	}
	for _, want := range []string{"#5928A2", "#172438"} {
		if !strings.Contains(colour, want) {
			t.Errorf("kleurenlogo mist %s", want)
		}
	}
	for name, svg := range map[string]string{"color": colour, "white": white, "black": black} {
		requireSelfContainedSVG(t, name, svg)
		if !strings.Contains(svg, `viewBox="0 0 336 96"`) || !strings.Contains(svg, markPath) {
			t.Errorf("logo %s mist de vaste viewBox of het beeldmerk", name)
		}
		if !strings.Contains(svg, "<title") {
			t.Errorf("logo %s mist een titel", name)
		}
	}
}

func TestFaviconBeeldmerkPastBinnenHetRaster(t *testing.T) {
	svg := readSVG(t, "brand/favicon.svg")
	requireSelfContainedSVG(t, "favicon", svg)
	if !strings.Contains(svg, `viewBox="0 0 32 32"`) || !strings.Contains(svg, markPath) {
		t.Fatal("favicon moet viewBox 32x32 en het vaste beeldmerk hebben")
	}
	m := regexp.MustCompile(`translate\(([0-9.]+) ([0-9.]+)\) scale\(([0-9.]+)\)`).FindStringSubmatch(svg)
	if m == nil {
		t.Fatal("transform ontbreekt")
	}
	tx, _ := strconv.ParseFloat(m[1], 64)
	ty, _ := strconv.ParseFloat(m[2], 64)
	s, _ := strconv.ParseFloat(m[3], 64)
	if tx < 0 || ty < 0 || tx+96*s > 32 || ty+96*s > 32 {
		t.Errorf("beeldmerk valt buiten 32x32: offset %v,%v schaal %v", tx, ty, s)
	}
	// Op 16 px (halve schaal) blijft de F-stam minstens 2 px breed.
	if stem := 14 * s * 0.5; stem < 2 {
		t.Errorf("F-stam op 16 px te smal: %.2f px", stem)
	}
}

func TestAppIcoonVoorCoreEnCRMVerschiltAlleenInDeNaam(t *testing.T) {
	core, err := AppIconSVG("Core")
	if err != nil {
		t.Fatal(err)
	}
	crm, err := AppIconSVG("CRM")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(core, ">FosyxCore</title>") || !strings.Contains(crm, ">FosyxCRM</title>") {
		t.Error("naam ontbreekt in titel")
	}
	norm := func(s, name string) string { return strings.ReplaceAll(s, name, "NAME") }
	if norm(core, "FosyxCore") != norm(crm, "FosyxCRM") {
		t.Error("beeldmerk, kleuren en indeling moeten gelijk zijn")
	}
	for _, svg := range []string{core, crm} {
		requireSelfContainedSVG(t, "app-icoon", svg)
		if !strings.Contains(svg, markPath) || !strings.Contains(svg, "#5928A2") {
			t.Error("app-icoon mist beeldmerk of huiskleur")
		}
	}
}

func TestAppIcoonWeigertOngeldigeFunctie(t *testing.T) {
	for _, bad := range []string{"", "1CRM", "C RM", `C"><script`, "A<b", strings.Repeat("a", 21)} {
		if _, err := AppIconSVG(bad); err == nil {
			t.Errorf("functie %q hoort geweigerd te worden", bad)
		}
	}
	if name, err := AppName("ERP"); err != nil || name != "FosyxERP" {
		t.Errorf("AppName = %q, %v", name, err)
	}
}

func TestMenuIconenSpriteEnGidsKomenOvereen(t *testing.T) {
	sprite := readSVG(t, "brand/menu-icons.svg")
	requireSelfContainedSVG(t, "menu-icons", sprite)
	guide := readSVG(t, "huisstijl.md")
	ids := regexp.MustCompile(`<symbol id="(menu-[a-z]+)"`).FindAllStringSubmatch(sprite, -1)
	if len(ids) < 8 {
		t.Fatalf("te weinig iconen: %d", len(ids))
	}
	for _, id := range ids {
		if !strings.Contains(guide, "`"+id[1]+"`") {
			t.Errorf("gids vermeldt icoon %s niet", id[1])
		}
	}
	for _, want := range []string{
		"features/huisstijl/brand/menu-icons.svg",
		"features/huisstijl/brand/fosyx-logo-color.svg",
		"features/huisstijl/brand/fosyx-logo-white.svg",
		"features/huisstijl/brand/fosyx-logo-black.svg",
		"features/huisstijl/brand/favicon.svg",
		"Eigen tekeningen",
		"Auteur: Fosyx",
		"Apache License 2.0",
		"Lettertypen van derden",
		"Iconen van derden: geen",
	} {
		if !strings.Contains(guide, want) {
			t.Errorf("gids mist %q", want)
		}
	}
}
