package logs

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

// confSetup is de enige plek waar een variant (CE-schijf, EE OpenSearch) verschilt. De suite hieronder
// kent alleen HTTP en deze hulpfuncties, dus dezelfde gevallen draaien voor elke FosyxLog-implementatie.
type confSetup struct {
	Handler      http.Handler
	Now          time.Time                              // vaste klok van de opstelling
	Token        func(tenant int64, role string) string // geldig Core-token met tenant en rol
	SetRetention func(tenant int64, days int) error     // bewaartermijn per tenant
	Sweep        func(now time.Time) error              // één opruimronde
	Restart      func() http.Handler                    // herstart: nieuwe instantie op dezelfde opslag
	Break        func() (restore func())                // maakt de opslag onbeschikbaar
	Usage        func() int64                           // optioneel: schijfgebruik voor logging
}

type confMaker func(t *testing.T) confSetup

type confLine struct {
	Time   string `json:"time"`
	Source string `json:"source"`
	Text   string `json:"text"`
}

func confDo(h http.Handler, method, path, token, body string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	if token != "" {
		r.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, r)
	return rec
}

func confPost(h http.Handler, tok string, tm time.Time, src, text string) *httptest.ResponseRecorder {
	b, _ := json.Marshal(map[string]string{"time": tm.UTC().Format(time.RFC3339), "source": src, "text": text})
	return confDo(h, "POST", "/api/v1/logs", tok, string(b))
}

func confSearch(t *testing.T, h http.Handler, tok, query string) []confLine {
	t.Helper()
	rec := confDo(h, "GET", "/api/v1/logs"+query, tok, "")
	if rec.Code != 200 {
		t.Fatalf("zoeken %q: %d %s", query, rec.Code, rec.Body)
	}
	var out struct {
		Items []confLine `json:"items"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil || out.Items == nil {
		t.Fatalf("antwoord %q: %v (%s)", query, err, rec.Body)
	}
	return out.Items
}

func confTime(t time.Time) string { return url.QueryEscape(t.UTC().Format(time.RFC3339)) }

func runConformance(t *testing.T, mk confMaker) {
	t.Run("ingest is 201 en overleeft herstart", func(t *testing.T) {
		s := mk(t)
		tok := s.Token(1, "admin")
		if rec := confPost(s.Handler, tok, s.Now.Add(-time.Hour), "app", "hallo"); rec.Code != 201 {
			t.Fatalf("%d %s", rec.Code, rec.Body)
		}
		h := s.Restart()
		if got := confSearch(t, h, s.Token(1, "admin"), ""); len(got) != 1 || got[0].Text != "hallo" || got[0].Source != "app" {
			t.Fatalf("na herstart: %+v", got)
		}
	})
	t.Run("ongeldige invoer is 400 en wordt niet opgeslagen", func(t *testing.T) {
		s := mk(t)
		tok := s.Token(1, "admin")
		for _, body := range []string{
			"", "{", "[]", `{}`,
			`{"source":"a","text":"b"}`,
			`{"time":"gisteren","source":"a","text":"b"}`,
			`{"time":"2026-12-07T10:00:00","source":"a","text":"b"}`,
			`{"time":"2026-12-07T10:00:00Z","source":"  ","text":"b"}`,
			`{"time":"2026-12-07T10:00:00Z","source":"a","text":"\t\n"}`,
			`{"time":"2026-12-07T10:00:00Z","text":"b"}`,
		} {
			if rec := confDo(s.Handler, "POST", "/api/v1/logs", tok, body); rec.Code != 400 {
				t.Errorf("%q: %d", body, rec.Code)
			}
		}
		if got := confSearch(t, s.Handler, tok, ""); len(got) != 0 {
			t.Fatalf("opgeslagen: %+v", got)
		}
	})
	t.Run("zoeken filtert op tijd, bron en tekst", func(t *testing.T) {
		s := mk(t)
		tok := s.Token(1, "admin")
		base := s.Now.Add(-48 * time.Hour)
		confPost(s.Handler, tok, base, "app", "Disk Full")
		confPost(s.Handler, tok, base.Add(time.Hour), "web", "disk ok")
		confPost(s.Handler, tok, base.Add(2*time.Hour), "app", "netwerk")
		q := func(query string) int { return len(confSearch(t, s.Handler, tok, query)) }
		if q("") != 3 || q("?source=app") != 2 || q("?source=ap") != 0 || q("?text=DISK") != 2 {
			t.Error("bron- of tekstfilter")
		}
		if q("?from="+confTime(base.Add(time.Hour))) != 2 || q("?until="+confTime(base.Add(time.Hour))) != 1 {
			t.Error("from is inclusief, until exclusief")
		}
		if q("?from="+confTime(base)+"&until="+confTime(base.Add(3*time.Hour))+"&source=app&text=netwerk") != 1 {
			t.Error("combinatie")
		}
		if got := confSearch(t, s.Handler, tok, "?text=bestaatniet"); len(got) != 0 {
			t.Errorf("geen treffers: %+v", got)
		}
	})
	t.Run("ongeldige zoekgrenzen zijn 400", func(t *testing.T) {
		s := mk(t)
		tok := s.Token(1, "admin")
		same := confTime(s.Now)
		for _, q := range []string{"?from=onzin", "?until=onzin", "?from=" + same + "&until=" + same,
			"?from=" + confTime(s.Now.Add(time.Hour)) + "&until=" + same} {
			if rec := confDo(s.Handler, "GET", "/api/v1/logs"+q, tok, ""); rec.Code != 400 {
				t.Errorf("%s: %d", q, rec.Code)
			}
		}
	})
	t.Run("tenantisolatie en expliciete andere tenant is 403", func(t *testing.T) {
		s := mk(t)
		a, b := s.Token(1, "admin"), s.Token(2, "admin")
		confPost(s.Handler, a, s.Now, "app", "van een")
		if got := confSearch(t, s.Handler, b, ""); len(got) != 0 {
			t.Fatalf("tenant 2 ziet data van 1: %+v", got)
		}
		body := fmt.Sprintf(`{"tenant_id":"2","time":%q,"source":"x","text":"y"}`, s.Now.Format(time.RFC3339))
		if rec := confDo(s.Handler, "POST", "/api/v1/logs", a, body); rec.Code != 403 {
			t.Errorf("post andere tenant: %d", rec.Code)
		}
		if rec := confDo(s.Handler, "GET", "/api/v1/logs?tenant_id=2", a, ""); rec.Code != 403 {
			t.Errorf("get andere tenant: %d", rec.Code)
		}
		if len(confSearch(t, s.Handler, b, "")) != 0 || len(confSearch(t, s.Handler, a, "")) != 1 {
			t.Error("403 mag niets geschreven hebben")
		}
		own := strings.Replace(body, `"2"`, `"1"`, 1)
		if rec := confDo(s.Handler, "POST", "/api/v1/logs", a, own); rec.Code != 201 {
			t.Errorf("eigen tenant expliciet: %d", rec.Code)
		}
		if rec := confDo(s.Handler, "GET", "/api/v1/logs?tenant_id=1", a, ""); rec.Code != 200 {
			t.Errorf("eigen tenant expliciet: %d", rec.Code)
		}
	})
	t.Run("rol user is 403, geen of ongeldig token is 401", func(t *testing.T) {
		s := mk(t)
		user := s.Token(1, "user")
		for _, tok := range []string{user, "", "ongeldig-token"} {
			want := 403
			if tok != user {
				want = 401
			}
			if rec := confPost(s.Handler, tok, s.Now, "a", "b"); rec.Code != want {
				t.Errorf("post %q: %d", tok, rec.Code)
			}
			if rec := confDo(s.Handler, "GET", "/api/v1/logs", tok, ""); rec.Code != want {
				t.Errorf("get %q: %d", tok, rec.Code)
			}
		}
	})
	t.Run("bewaartermijn per tenant", func(t *testing.T) {
		s := mk(t)
		if err := s.SetRetention(1, 7); err != nil {
			t.Fatal(err)
		}
		if err := s.SetRetention(2, 30); err != nil {
			t.Fatal(err)
		}
		a, b := s.Token(1, "admin"), s.Token(2, "admin")
		old := s.Now.Add(-7 * 24 * time.Hour)
		if confPost(s.Handler, a, old, "app", "oud een").Code != 201 || confPost(s.Handler, b, old, "app", "oud twee").Code != 201 {
			t.Fatal("ingest")
		}
		if err := s.Sweep(s.Now); err != nil {
			t.Fatal(err)
		}
		if got := confSearch(t, s.Handler, a, ""); len(got) != 0 {
			t.Errorf("tenant met 7 dagen: %+v", got)
		}
		if got := confSearch(t, s.Handler, b, ""); len(got) != 1 || got[0].Text != "oud twee" {
			t.Errorf("tenant met 30 dagen: %+v", got)
		}
	})
	t.Run("schijflimiet geeft 503 en laat alles ongewijzigd", func(t *testing.T) {
		s := mk(t)
		tok := s.Token(1, "admin")
		text := strings.Repeat("x", 100)
		accepted := 0
		for i := 0; i < 500; i++ {
			rec := confPost(s.Handler, tok, s.Now.Add(time.Duration(-i)*time.Minute), "app", text)
			if rec.Code == 503 {
				break
			}
			if rec.Code != 201 {
				t.Fatalf("%d", rec.Code)
			}
			accepted++
		}
		if accepted == 0 || accepted == 500 {
			t.Fatalf("limiet niet bereikt of direct vol: %d", accepted)
		}
		var before int64
		if s.Usage != nil {
			before = s.Usage()
		}
		if rec := confPost(s.Handler, tok, s.Now, "app", text); rec.Code != 503 {
			t.Fatalf("boven limiet: %d", rec.Code)
		}
		if s.Usage != nil && s.Usage() != before {
			t.Errorf("schijfgebruik veranderd: %d -> %d", before, s.Usage())
		}
		if got := confSearch(t, s.Handler, tok, ""); len(got) != accepted {
			t.Errorf("regels %d, wil %d", len(got), accepted)
		}
	})
	t.Run("onbeschikbare opslag geeft 503", func(t *testing.T) {
		s := mk(t)
		tok := s.Token(1, "admin")
		if confPost(s.Handler, tok, s.Now, "app", "voor").Code != 201 {
			t.Fatal("ingest")
		}
		restore := s.Break()
		if rec := confPost(s.Handler, tok, s.Now, "app", "tijdens"); rec.Code != 503 {
			t.Errorf("schrijven: %d", rec.Code)
		}
		if rec := confDo(s.Handler, "GET", "/api/v1/logs", tok, ""); rec.Code != 503 {
			t.Errorf("lezen: %d %s", rec.Code, rec.Body)
		}
		restore()
		got := confSearch(t, s.Handler, tok, "")
		if len(got) != 1 || got[0].Text != "voor" {
			t.Errorf("na herstel: %+v", got)
		}
	})
}
