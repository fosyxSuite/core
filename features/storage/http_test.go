package storage

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"fosyx-platform/platform"
)

// api bouwt de routes met een wrapper die de Principal en tenant uit testheaders in de context zet
// (X-T = tenant-id; geen header = geen tenant). Rolcontrole (401/403) zit in Protect en staat in cmd/server.
func api(t *testing.T, quota int64) (*http.ServeMux, *DiskStorage) {
	t.Helper()
	st := NewDiskStorage(t.TempDir(), func() time.Time { return time.Date(2026, 12, 8, 10, 0, 0, 0, time.UTC) })
	if quota > 0 {
		st.SetDefaultQuota(quota)
	}
	mux := http.NewServeMux()
	register(mux, handlers{st: st}, func(f http.HandlerFunc) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx := r.Context()
			if id := r.Header.Get("X-T"); id != "" {
				var n int64
				for _, c := range id {
					n = n*10 + int64(c-'0')
				}
				ctx = platform.WithTenant(ctx, platform.TenantContext{ID: n})
			}
			f(w, r.WithContext(ctx))
		})
	})
	return mux, st
}

func do(mux *http.ServeMux, method, path, tenant, ctype, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if tenant != "" {
		req.Header.Set("X-T", tenant)
	}
	if ctype != "" {
		req.Header.Set("Content-Type", ctype)
	}
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	return rec
}

const o = BasePath + "/objects/"

func TestPutReturns201WithMetadataAndKeepsContentType(t *testing.T) {
	mux, _ := api(t, 0)
	rec := do(mux, "PUT", o+"docs/a.txt", "1", "text/plain", "hallo")
	if rec.Code != 201 {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	var info map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &info)
	for _, k := range []string{"pad", "versie", "grootte", "sha256", "content_type", "created_at"} {
		if _, ok := info[k]; !ok {
			t.Errorf("veld %s ontbreekt: %v", k, info)
		}
	}
	if info["pad"] != "docs/a.txt" || info["grootte"].(float64) != 5 || info["content_type"] != "text/plain" {
		t.Errorf("metadata: %v", info)
	}
	get := do(mux, "GET", o+"docs/a.txt", "1", "", "")
	if get.Code != 200 || get.Body.String() != "hallo" || get.Header().Get("Content-Type") != "text/plain" {
		t.Errorf("get: %d %q %q", get.Code, get.Body, get.Header().Get("Content-Type"))
	}
}

func TestSecondPutIsNewVersionAndGetByVersion(t *testing.T) {
	mux, _ := api(t, 0)
	do(mux, "PUT", o+"a", "1", "text/plain", "een")
	rec := do(mux, "PUT", o+"a", "1", "text/plain", "twee")
	if !strings.Contains(rec.Body.String(), `"versie":2`) {
		t.Fatalf("versie: %s", rec.Body)
	}
	if g := do(mux, "GET", o+"a", "1", "", ""); g.Body.String() != "twee" {
		t.Errorf("nieuwste: %q", g.Body)
	}
	if g := do(mux, "GET", o+"a?versie=1", "1", "", ""); g.Body.String() != "een" {
		t.Errorf("versie 1: %q", g.Body)
	}
	if g := do(mux, "GET", o+"a?versie=9", "1", "", ""); g.Code != 404 {
		t.Errorf("onbekende versie: %d", g.Code)
	}
	if g := do(mux, "GET", o+"nope", "1", "", ""); g.Code != 404 {
		t.Errorf("onbekend pad: %d", g.Code)
	}
	v := do(mux, "GET", o+"a/versies", "1", "", "")
	var list []ObjectInfo
	if err := json.Unmarshal(v.Body.Bytes(), &list); err != nil || len(list) != 2 {
		t.Errorf("versies: %d %s", v.Code, v.Body)
	}
	v1 := do(mux, "GET", BasePath+"/objects/a/versies", "1", "", "")
	if v1.Code != 200 {
		t.Errorf("versies enkel segment: %d", v1.Code)
	}
}

func TestListIsTenantScopedWithPaging(t *testing.T) {
	mux, _ := api(t, 0)
	do(mux, "PUT", o+"a/1", "1", "", "x")
	do(mux, "PUT", o+"a/2", "1", "", "x")
	do(mux, "PUT", o+"b/1", "1", "", "x")
	do(mux, "PUT", o+"a/other", "2", "", "x")
	rec := do(mux, "GET", BasePath+"/objects?prefix=a/&limit=1&offset=1", "1", "", "")
	var res ListResult
	_ = json.Unmarshal(rec.Body.Bytes(), &res)
	if rec.Code != 200 || res.Total != 2 || len(res.Items) != 1 || res.Limit != 1 || res.Offset != 1 || res.Items[0].Path != "a/2" {
		t.Errorf("lijst: %d %s", rec.Code, rec.Body)
	}
	empty := do(mux, "GET", BasePath+"/objects", "9", "", "")
	if !strings.Contains(empty.Body.String(), `"items":[]`) {
		t.Errorf("lege lijst: %s", empty.Body)
	}
	if bad := do(mux, "GET", BasePath+"/objects?limit=x", "1", "", ""); bad.Code != 400 {
		t.Errorf("slechte limit: %d", bad.Code)
	}
}

func TestDeleteAllOrOneVersionAndUnknown(t *testing.T) {
	mux, _ := api(t, 0)
	do(mux, "PUT", o+"a", "1", "", "1")
	do(mux, "PUT", o+"a", "1", "", "2")
	if r := do(mux, "DELETE", o+"a?versie=1", "1", "", ""); r.Code != 204 {
		t.Fatalf("versie wissen: %d", r.Code)
	}
	if g := do(mux, "GET", o+"a", "1", "", ""); g.Body.String() != "2" {
		t.Errorf("versie 2 hoort te blijven: %q", g.Body)
	}
	if r := do(mux, "DELETE", o+"a", "1", "", ""); r.Code != 204 {
		t.Errorf("alles wissen: %d", r.Code)
	}
	if r := do(mux, "DELETE", o+"a", "1", "", ""); r.Code != 404 {
		t.Errorf("onbekend pad: %d", r.Code)
	}
}

func TestInvalidPathIs400AndWritesNothing(t *testing.T) {
	mux, st := api(t, 0)
	for _, p := range []string{"", strings.Repeat("a", MaxPathLen+1), "a%00b"} {
		rec := do(mux, "PUT", o+p, "1", "", "x")
		if rec.Code != 400 {
			t.Errorf("pad %q: %d", p, rec.Code)
		}
	}
	// Hersteld: ServeMux schoont "//" en ".." zelf op en stuurt 307; deze paden testen we daarom direct op de handler.
	for _, p := range []string{"a/../b", "/abs"} {
		req := httptest.NewRequest("PUT", o+"x", strings.NewReader("x"))
		req.SetPathValue("pad", p)
		rec := httptest.NewRecorder()
		handlers{st: st}.put(rec, req.WithContext(platform.WithTenant(req.Context(), platform.TenantContext{ID: 1})))
		if rec.Code != 400 {
			t.Errorf("%q: %d", p, rec.Code)
		}
	}
	if res, _ := st.List(context.Background(), "1", "", 10, 0); res.Total != 0 {
		t.Errorf("er is toch iets geschreven: %+v", res)
	}
}

func TestOtherTenantGets404OnReadWriteDelete(t *testing.T) {
	mux, _ := api(t, 0)
	do(mux, "PUT", o+"geheim", "1", "", "x")
	if r := do(mux, "GET", o+"geheim", "2", "", ""); r.Code != 404 {
		t.Errorf("lezen: %d", r.Code)
	}
	if r := do(mux, "DELETE", o+"geheim", "2", "", ""); r.Code != 404 {
		t.Errorf("verwijderen: %d", r.Code)
	}
	if r := do(mux, "GET", o+"geheim/versies", "2", "", ""); r.Code != 404 {
		t.Errorf("versies: %d", r.Code)
	}
	if r := do(mux, "PUT", o+"geheim", "2", "", "y"); !strings.Contains(r.Body.String(), `"versie":1`) {
		t.Errorf("schrijven door B maakt eigen object: %s", r.Body)
	}
	if g := do(mux, "GET", o+"geheim", "1", "", ""); g.Body.String() != "x" {
		t.Errorf("A is gewijzigd: %q", g.Body)
	}
}

func TestQuotaExceededIs413AndQuotaEndpoint(t *testing.T) {
	mux, _ := api(t, 10)
	if r := do(mux, "PUT", o+"a", "1", "", "12345"); r.Code != 201 {
		t.Fatalf("binnen quotum: %d", r.Code)
	}
	r := do(mux, "PUT", o+"b", "1", "", "1234567")
	if r.Code != 413 || !strings.Contains(r.Body.String(), "error") {
		t.Errorf("boven quotum: %d %s", r.Code, r.Body)
	}
	q := do(mux, "GET", BasePath+"/quota", "1", "", "")
	var u map[string]int64
	_ = json.Unmarshal(q.Body.Bytes(), &u)
	if q.Code != 200 || u["gebruikt"] != 5 || u["quotum"] != 10 {
		t.Errorf("quota: %d %s", q.Code, q.Body)
	}
}

func TestNoTenantIs403(t *testing.T) {
	mux, _ := api(t, 0)
	if r := do(mux, "PUT", o+"a", "", "", "x"); r.Code != 403 {
		t.Errorf("zonder tenant: %d", r.Code)
	}
}

func TestBinaryBodyRoundTrip(t *testing.T) {
	mux, _ := api(t, 0)
	data := []byte{0, 1, 2, 255, 254}
	req := httptest.NewRequest("PUT", o+"bin", bytes.NewReader(data))
	req.Header.Set("X-T", "1")
	mux.ServeHTTP(httptest.NewRecorder(), req)
	g := do(mux, "GET", o+"bin", "1", "", "")
	if !bytes.Equal(g.Body.Bytes(), data) || g.Header().Get("Content-Type") != "application/octet-stream" {
		t.Errorf("bytes/type: %v %q", g.Body.Bytes(), g.Header().Get("Content-Type"))
	}
}
