package dbinstall

import "testing"

func TestBuildReleasesHasWholeCatalogWithShaFiles(t *testing.T) {
	m := BuildReleases(func(string) string { return "" })
	for _, v := range []string{"2025.1.2.0-b110", "2025.1.0.0-b168"} {
		r, ok := m[v]
		if !ok || r.URL == "" || r.SHA256URL != r.URL+".sha" {
			t.Errorf("%s: %+v %v", v, r, ok)
		}
	}
	if _, ok := m["2025.1"]; ok {
		t.Fatal("2025.1 bestaat niet als download")
	}
	if r := m[DefaultVersion]; r.URL != "https://downloads.yugabyte.com/releases/2025.1.2.0/yugabyte-2025.1.2.0-b110-linux-x86_64.tar.gz" {
		t.Fatalf("%s", r.URL)
	}
}

func TestBuildReleasesEnvOverridesOnlyTheDefaultVersion(t *testing.T) {
	env := map[string]string{"DBINSTALL_YB_URL": "http://spiegel.local/yb.tar.gz"}
	m := BuildReleases(func(k string) string { return env[k] })
	if r := m[DefaultVersion]; r.URL != "http://spiegel.local/yb.tar.gz" || r.SHA256URL != "http://spiegel.local/yb.tar.gz.sha" {
		t.Fatalf("%+v", r)
	}
	if r := m["2025.1.0.0-b168"]; r.URL == "http://spiegel.local/yb.tar.gz" {
		t.Fatal("andere versies blijven uit de catalogus komen")
	}
}

func TestTarballFileNameAcceptsBuildNumber(t *testing.T) {
	if n, err := tarballFileName("2025.1.2.0-b110"); err != nil || n != "yugabyte-2025.1.2.0-b110-linux-x86_64.tar.gz" {
		t.Fatalf("%s %v", n, err)
	}
	for _, bad := range []string{"", "../x", "2025.1-b", "2025.1; rm", "v1"} {
		if _, err := tarballFileName(bad); err == nil {
			t.Errorf("%q moet falen", bad)
		}
	}
}
