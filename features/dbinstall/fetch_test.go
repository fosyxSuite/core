package dbinstall

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
)

const testVersion = "2025.1.2.0-b110"

// ybServer is een nep-downloadserver: /yb.tar.gz (telt aanvragen) en /yb.tar.gz.sha.
type ybServer struct {
	srv         *httptest.Server
	tarballHits int32
}

func newYBServer(t *testing.T, data []byte, shaText string) *ybServer {
	t.Helper()
	y := &ybServer{}
	mux := http.NewServeMux()
	mux.HandleFunc("/yb.tar.gz", func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&y.tarballHits, 1)
		_, _ = w.Write(data)
	})
	mux.HandleFunc("/yb.tar.gz.sha", func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, shaText)
	})
	y.srv = httptest.NewServer(mux)
	t.Cleanup(y.srv.Close)
	return y
}

func (y *ybServer) fetcher(version string) *HTTPFetcher {
	return &HTTPFetcher{Client: y.srv.Client(), Releases: map[string]Release{
		version: {URL: y.srv.URL + "/yb.tar.gz", SHA256URL: y.srv.URL + "/yb.tar.gz.sha"},
	}}
}

func (y *ybServer) hits() int { return int(atomic.LoadInt32(&y.tarballHits)) }

var tarData = []byte("pretend yugabyte tarball bytes")

func TestFetchVerifiesSha1AndSha256WithNoiseAroundTheHash(t *testing.T) {
	cases := map[string]string{
		"sha1 met naam":      sha1Hex(tarData) + "  yugabyte.tar.gz\n",
		"sha1 hoofdletters":  strings.ToUpper(sha1Hex(tarData)) + "\n",
		"sha256 kaal":        sha256Hex(tarData),
		"sha256 met witruim": "  " + strings.ToUpper(sha256Hex(tarData)) + "  yugabyte.tar.gz \r\n",
	}
	for name, text := range cases {
		y := newYBServer(t, tarData, text)
		dir := t.TempDir()
		path, expected, err := y.fetcher(testVersion).Fetch(context.Background(), testVersion, dir)
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		if filepath.Base(path) != "yugabyte-"+testVersion+"-linux-x86_64.tar.gz" || filepath.Dir(path) != dir {
			t.Errorf("%s: pad %s", name, path)
		}
		if fields := strings.Fields(expected); len(fields) == 0 || fields[0] != sha256Hex(tarData) {
			t.Errorf("%s: expected %q", name, expected)
		}
		if err := verifyChecksum(sha256Hex(tarData), expected); err != nil {
			t.Errorf("%s: steps-controle: %v", name, err)
		}
	}
}

func TestFetchMismatchOrInvalidChecksumFailsAndRemovesFile(t *testing.T) {
	for name, text := range map[string]string{
		"sha1 afwijkend":   sha1Hex([]byte("andere inhoud")),
		"sha256 afwijkend": sha256Hex([]byte("andere inhoud")),
		"geen hex":         "not found",
		"verkeerde lengte": strings.Repeat("a", 41),
		"leeg":             "",
	} {
		y := newYBServer(t, tarData, text)
		dir := t.TempDir()
		_, _, err := y.fetcher(testVersion).Fetch(context.Background(), testVersion, dir)
		if err == nil || !strings.Contains(err.Error(), "checksum klopt niet") {
			t.Errorf("%s: %v", name, err)
		}
		left, _ := filepath.Glob(filepath.Join(dir, "*"))
		if len(left) != 0 {
			t.Errorf("%s: bestand niet verwijderd: %v", name, left)
		}
	}
}

func TestFetchReusesTarballWhileChecksumStillMatches(t *testing.T) {
	y := newYBServer(t, tarData, sha1Hex(tarData))
	dir := t.TempDir()
	f := y.fetcher(testVersion)
	first, _, err := f.Fetch(context.Background(), testVersion, dir)
	if err != nil {
		t.Fatal(err)
	}
	second, expected, err := f.Fetch(context.Background(), testVersion, dir)
	if err != nil || second != first || !strings.HasPrefix(expected, sha256Hex(tarData)) {
		t.Fatalf("%s %q %v", second, expected, err)
	}
	if y.hits() != 1 {
		t.Fatalf("tarball %d keer opgevraagd, verwacht 1", y.hits())
	}
}

func TestFetchRedownloadsWhenExistingFileIsCorrupt(t *testing.T) {
	y := newYBServer(t, tarData, sha256Hex(tarData))
	dir := t.TempDir()
	f := y.fetcher(testVersion)
	path, _, err := f.Fetch(context.Background(), testVersion, dir)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("beschadigd"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, _, err := f.Fetch(context.Background(), testVersion, dir); err != nil {
		t.Fatal(err)
	}
	if got, _ := os.ReadFile(path); string(got) != string(tarData) || y.hits() != 2 {
		t.Fatalf("inhoud %q, aanvragen %d", got, y.hits())
	}
}

func TestFetchUnknownVersionIsValidationErrorWithoutAnyRequest(t *testing.T) {
	y := newYBServer(t, tarData, sha1Hex(tarData))
	_, _, err := y.fetcher(testVersion).Fetch(context.Background(), "2025.1", t.TempDir())
	if !errors.Is(err, ErrValidation) || !strings.Contains(err.Error(), testVersion) {
		t.Fatalf("%v", err)
	}
	if y.hits() != 0 {
		t.Fatal("er mag niets gedownload worden")
	}
}

func TestFetchServerErrorOnTarballLeavesNoFile(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/yb.tar.gz.sha", func(w http.ResponseWriter, r *http.Request) { _, _ = io.WriteString(w, sha1Hex(tarData)) })
	mux.HandleFunc("/yb.tar.gz", func(w http.ResponseWriter, r *http.Request) { http.Error(w, "weg", 404) })
	srv := httptest.NewServer(mux)
	defer srv.Close()
	f := &HTTPFetcher{Client: srv.Client(), Releases: map[string]Release{testVersion: {URL: srv.URL + "/yb.tar.gz", SHA256URL: srv.URL + "/yb.tar.gz.sha"}}}
	dir := t.TempDir()
	if _, _, err := f.Fetch(context.Background(), testVersion, dir); err == nil || !strings.Contains(err.Error(), "404") {
		t.Fatalf("%v", err)
	}
	if left, _ := filepath.Glob(filepath.Join(dir, "*")); len(left) != 0 {
		t.Fatalf("restanten: %v", left)
	}
}
