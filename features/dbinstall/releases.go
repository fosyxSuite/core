package dbinstall

import "fosyx-platform/features/ybcatalog"

// BuildReleases bouwt de downloadcatalogus: elke versie uit ybcatalog met het checksumbestand op URL+".sha".
// Is DBINSTALL_YB_URL gezet (via getenv), dan vervangt die URL (met URL+".sha") alleen de release van DefaultVersion.
func BuildReleases(getenv func(string) string) map[string]Release {
	m := map[string]Release{}
	for _, r := range ybcatalog.All() {
		m[r.Version] = Release{URL: r.URL, SHA256URL: r.URL + ".sha"}
	}
	if u := getenv("DBINSTALL_YB_URL"); u != "" {
		m[DefaultVersion] = Release{URL: u, SHA256URL: u + ".sha"}
	}
	return m
}
