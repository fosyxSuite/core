package platform

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func getRoot(accept string) *httptest.ResponseRecorder {
	req := httptest.NewRequest("GET", "/?x=1", nil)
	if accept != "" {
		req.Header.Set("Accept", accept)
	}
	rec := httptest.NewRecorder()
	testHandler().ServeHTTP(rec, req)
	return rec
}

func TestRootServesConsoleHTMLToBrowsers(t *testing.T) {
	rec := getRoot("text/html,application/xhtml+xml,*/*;q=0.8")
	if rec.Code != 200 || !strings.HasPrefix(rec.Header().Get("Content-Type"), "text/html") {
		t.Fatalf("console: %d %q", rec.Code, rec.Header().Get("Content-Type"))
	}
	if rec.Header().Get("Cache-Control") != "no-store" || rec.Header().Get("Referrer-Policy") != "no-referrer" {
		t.Fatalf("headers: %v", rec.Header())
	}
}

func TestRootStaysJSONWithoutHTMLAccept(t *testing.T) {
	for _, accept := range []string{"", "application/json", "*/*"} {
		rec := getRoot(accept)
		if !strings.HasPrefix(rec.Header().Get("Content-Type"), "application/json") {
			t.Fatalf("accept %q gaf %q", accept, rec.Header().Get("Content-Type"))
		}
	}
}

func TestConsoleScriptRemovesTokenBeforeFirstPaint(t *testing.T) {
	body := getRoot("text/html").Body.String()
	script := strings.Index(body, "dt_token")
	head := strings.Index(body, "</head>")
	if script < 0 || script > head {
		t.Fatal("script staat niet in <head>")
	}
	for _, want := range []string{"u.hash", "u.searchParams", "history.replaceState", "sessionStorage", "if(t){"} {
		if !strings.Contains(body, want) {
			t.Fatalf("script mist %q", want)
		}
	}
	if strings.Contains(body, "pushState") || strings.Contains(body, "<script src") {
		t.Fatal("geen pushState of extern script toegestaan")
	}
}

func TestConsolePageShowsNoProtectedData(t *testing.T) {
	body := getRoot("text/html").Body.String()
	for _, bad := range []string{"Bearer", "/api/v1/users", "/api/v1/tenants"} {
		if strings.Contains(body, bad) {
			t.Fatalf("pagina bevat %q", bad)
		}
	}
}

func TestWantsHTML(t *testing.T) {
	cases := map[string]bool{"text/html": true, "TEXT/HTML,*/*": true, "application/json": false, "": false, "*/*": false}
	for in, want := range cases {
		if wantsHTML(in) != want {
			t.Errorf("wantsHTML(%q) != %v", in, want)
		}
	}
}
