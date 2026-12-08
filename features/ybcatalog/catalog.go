// Package ybcatalog is de ingebouwde catalogus van YugabyteDB-releases (versie → download-URL).
package ybcatalog

import "strings"

// Release is één downloadbare YugabyteDB-versie met buildnummer, bv. "2025.1.2.0-b110".
type Release struct {
	Version string
	URL     string
}

const base = "https://downloads.yugabyte.com/releases/"

// All geeft de catalogus, nieuwste eerst (een nieuw exemplaar per aanroep). Het checksumbestand staat op URL + ".sha".
func All() []Release {
	return []Release{
		{Version: "2025.1.2.0-b110", URL: base + "2025.1.2.0/yugabyte-2025.1.2.0-b110-linux-x86_64.tar.gz"},
		{Version: "2025.1.0.0-b168", URL: base + "2025.1.0.0/yugabyte-2025.1.0.0-b168-linux-x86_64.tar.gz"},
	}
}

// Versions geeft de versienamen in cataloguvolgorde (nieuwste eerst).
func Versions() []string {
	all := All()
	out := make([]string, len(all))
	for i, r := range all {
		out[i] = r.Version
	}
	return out
}

// Default is de nieuwste versie in de catalogus.
func Default() string { return All()[0].Version }

// URL geeft de download-URL van version (exacte, hoofdlettergevoelige match).
func URL(version string) (string, bool) {
	for _, r := range All() {
		if r.Version == version {
			return r.URL, true
		}
	}
	return "", false
}

// FileName geeft de tarballnaam van een release: het laatste padsegment van de URL.
func FileName(r Release) string {
	return r.URL[strings.LastIndex(r.URL, "/")+1:]
}
