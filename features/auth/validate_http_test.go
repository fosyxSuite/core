package auth

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func postLogin(t *testing.T, body string) *httptest.ResponseRecorder {
	t.Helper()
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusTeapot) })
	req := httptest.NewRequest("POST", loginPath, strings.NewReader(body))
	rec := httptest.NewRecorder()
	ValidateLoginBody(next).ServeHTTP(rec, req)
	return rec
}

func decodeFields(t *testing.T, rec *httptest.ResponseRecorder) (string, map[string]string) {
	t.Helper()
	var out struct {
		Error  string            `json:"error"`
		Fields map[string]string `json:"fields"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	return out.Error, out.Fields
}

func TestLoginEmptyBodyListsBothFields(t *testing.T) {
	rec := postLogin(t, `{}`)
	if rec.Code != 400 {
		t.Fatalf("status %d", rec.Code)
	}
	msg, f := decodeFields(t, rec)
	want := "validation failed: password: is required; username: is required"
	if msg != want || len(f) != 2 || f["username"] != "is required" || f["password"] != "is required" {
		t.Fatalf("antwoord: %q %v", msg, f)
	}
}

func TestLoginMissingOneFieldListsOnlyThatField(t *testing.T) {
	rec := postLogin(t, `{"username":"ann"}`)
	msg, f := decodeFields(t, rec)
	if rec.Code != 400 || len(f) != 1 || f["password"] == "" {
		t.Fatalf("status %d fields %v", rec.Code, f)
	}
	if msg != "validation failed: password: is required" {
		t.Fatalf("error: %q", msg)
	}
}

func TestLoginMissingUsernameOnlyExplainsUsername(t *testing.T) {
	rec := postLogin(t, `{"username":"","password":"x"}`)
	msg, f := decodeFields(t, rec)
	if rec.Code != 400 || len(f) != 1 || f["username"] == "" || msg != "validation failed: username: is required" {
		t.Fatalf("status %d %q %v", rec.Code, msg, f)
	}
}

func TestLoginValidBodyPassesThrough(t *testing.T) {
	rec := postLogin(t, `{"username":"ann","password":"x"}`)
	if rec.Code != http.StatusTeapot {
		t.Fatalf("verwacht doorgifte, kreeg %d", rec.Code)
	}
}
