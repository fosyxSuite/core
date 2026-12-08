package platform

import (
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
)

func TestCatalogsHaveSameKeys(t *testing.T) {
	m := Messages()
	for key := range m["en"] {
		if v, ok := m["nl"][key]; !ok || v == "" {
			t.Errorf("sleutel %q ontbreekt in nl", key)
		}
	}
	for key := range m["nl"] {
		if _, ok := m["en"][key]; !ok {
			t.Errorf("sleutel %q ontbreekt in en", key)
		}
	}
}

func TestParseAcceptLanguage(t *testing.T) {
	cases := []struct {
		in   string
		want []string
	}{
		{"", []string{}},
		{"nl", []string{"nl"}},
		{"NL-be;q=0.8, en;q=0.9", []string{"en", "nl"}},
		{"xx, *;q=0.5, nl;q=0", []string{"xx"}},
		{"nl, nl-BE, en", []string{"nl", "en"}},
	}
	for _, c := range cases {
		got := ParseAcceptLanguage(c.in)
		if len(got) == 0 && len(c.want) == 0 {
			continue
		}
		if !reflect.DeepEqual(got, c.want) {
			t.Errorf("%q: got %v want %v", c.in, got, c.want)
		}
	}
}

func TestNegotiateLang(t *testing.T) {
	cases := map[string]string{
		"":                "en",
		"nl":              "nl",
		"en":              "en",
		"xx":              "en",
		"xx, nl;q=0.5":    "nl",
		"nl-NL,nl;q=0.9":  "nl",
		"fr;q=1, en;q=.2": "en",
	}
	for in, want := range cases {
		if got := NegotiateLang(in); got != want {
			t.Errorf("%q: got %s want %s", in, got, want)
		}
	}
}

func TestTranslateFallbacks(t *testing.T) {
	m := Messages()
	if Translate("nl", CodeNotFound) != m["nl"][CodeNotFound] {
		t.Error("nl tekst verwacht")
	}
	if Translate("xx", CodeNotFound) != m["en"][CodeNotFound] {
		t.Error("onbekende taal moet Engels geven")
	}
	if Translate("nl", "bestaat_niet") != "bestaat_niet" {
		t.Error("onbekende sleutel moet de sleutel zelf geven")
	}
}

func TestNotFoundLanguages(t *testing.T) {
	m := Messages()
	cases := []struct{ header, want string }{
		{"nl", m["nl"][CodeNotFound]},
		{"en", m["en"][CodeNotFound]},
		{"xx", m["en"][CodeNotFound]},
		{"", m["en"][CodeNotFound]},
	}
	for _, c := range cases {
		req := httptest.NewRequest(http.MethodGet, "/bestaat-niet", nil)
		if c.header != "" {
			req.Header.Set("Accept-Language", c.header)
		}
		rec := httptest.NewRecorder()
		NotFound(rec, req)
		if rec.Code != 404 {
			t.Fatalf("%q: status %d", c.header, rec.Code)
		}
		body := rec.Body.String()
		if !strings.Contains(body, `"error":"`+c.want+`"`) || !strings.Contains(body, `"code":"not_found"`) {
			t.Errorf("%q: body %s", c.header, body)
		}
	}
}
