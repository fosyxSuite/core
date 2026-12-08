package platform

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestProtectLocalized(t *testing.T) {
	a := &Auth{Secret: []byte("s")}
	h := a.Protect(func(w http.ResponseWriter, r *http.Request) {})
	req := httptest.NewRequest("GET", "/x", nil)
	req.Header.Set("Accept-Language", "nl")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != 401 || !strings.Contains(rec.Body.String(), Messages()["nl"][CodeUnauthorized]) {
		t.Errorf("%d %s", rec.Code, rec.Body.String())
	}
}

func TestReadJSONInvalidIsLocalized(t *testing.T) {
	req := httptest.NewRequest("POST", "/x", strings.NewReader("{"))
	req.Header.Set("Accept-Language", "nl")
	rec := httptest.NewRecorder()
	var dst map[string]any
	if ReadJSON(rec, req, &dst) || rec.Code != 400 {
		t.Fatalf("verwacht 400, kreeg %d", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), Messages()["nl"][CodeInvalidJSON]) {
		t.Error(rec.Body.String())
	}
}

func TestPathInt64(t *testing.T) {
	r := httptest.NewRequest("GET", "/x", nil)
	r.SetPathValue("id", "12")
	if n, ok := PathInt64(r, "id"); !ok || n != 12 {
		t.Error("12 verwacht")
	}
	r.SetPathValue("id", "0")
	if _, ok := PathInt64(r, "id"); ok {
		t.Error("0 is ongeldig")
	}
}
