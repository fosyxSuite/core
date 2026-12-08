package ybcatalog

import (
	"reflect"
	"strings"
	"testing"
)

func TestCatalogHasBothKnownReleasesNewestFirst(t *testing.T) {
	want := []string{"2025.1.2.0-b110", "2025.1.0.0-b168"}
	if got := Versions(); !reflect.DeepEqual(got, want) {
		t.Fatalf("%v", got)
	}
	if Default() != "2025.1.2.0-b110" {
		t.Fatalf("default %s", Default())
	}
}

func TestEveryURLMatchesItsVersion(t *testing.T) {
	for _, r := range All() {
		if !strings.HasPrefix(r.URL, "https://downloads.yugabyte.com/releases/") ||
			FileName(r) != "yugabyte-"+r.Version+"-linux-x86_64.tar.gz" {
			t.Errorf("%+v", r)
		}
	}
}

func TestURLLookupIsExactAndVersionsReturnsCopy(t *testing.T) {
	if _, ok := URL("2025.1"); ok {
		t.Fatal("2025.1 is geen download")
	}
	if u, ok := URL("2025.1.0.0-b168"); !ok || !strings.Contains(u, "2025.1.0.0-b168") {
		t.Fatalf("%s %v", u, ok)
	}
	v := Versions()
	v[0] = "x"
	if Versions()[0] == "x" {
		t.Fatal("moet een kopie zijn")
	}
}
