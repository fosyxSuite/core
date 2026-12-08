package storage

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"strings"
	"testing"
)

type failingReader struct{ n int }

func (f *failingReader) Read(p []byte) (int, error) {
	if f.n <= 0 {
		return 0, errors.New("verbroken")
	}
	k := copy(p, bytes.Repeat([]byte("x"), min(len(p), f.n)))
	f.n -= k
	return k, nil
}

func mustPut(t *testing.T, s Storage, tenant, path, body, ct string) ObjectInfo {
	t.Helper()
	info, err := s.Put(context.Background(), tenant, path, strings.NewReader(body), ct)
	if err != nil {
		t.Fatalf("Put(%q): %v", path, err)
	}
	return info
}

func mustGet(t *testing.T, s Storage, tenant, path string, v int) (string, ObjectInfo) {
	t.Helper()
	rc, info, err := s.Get(context.Background(), tenant, path, v)
	if err != nil {
		t.Fatalf("Get(%q,%d): %v", path, v, err)
	}
	defer rc.Close()
	b, _ := io.ReadAll(rc)
	return string(b), info
}

// RunConformance test een Storage-implementatie (CE-schijf, EE-SeaweedFS). factory geeft per aanroep een LEGE opslag.
func RunConformance(t *testing.T, factory func(t *testing.T) Storage) {
	ctx := context.Background()
	t.Run("opslaan geeft versie 1 met metadata", func(t *testing.T) {
		s := factory(t)
		info := mustPut(t, s, "a", "docs/x.txt", "hallo", "text/plain")
		if info.Path != "docs/x.txt" || info.Version != 1 || info.Size != 5 || info.ContentType != "text/plain" || info.CreatedAt.IsZero() {
			t.Fatalf("info = %+v", info)
		}
		if len(info.SHA256) != 64 {
			t.Fatalf("sha256 = %q", info.SHA256)
		}
	})
	t.Run("zelfde pad geeft nieuwe versies en oude blijven", func(t *testing.T) {
		s := factory(t)
		mustPut(t, s, "a", "f", "een", "text/plain")
		if v := mustPut(t, s, "a", "f", "twee", "text/html").Version; v != 2 {
			t.Fatalf("versie = %d", v)
		}
		if v := mustPut(t, s, "a", "f", "drie", "text/plain").Version; v != 3 {
			t.Fatalf("versie = %d", v)
		}
		if b, _ := mustGet(t, s, "a", "f", 1); b != "een" {
			t.Fatalf("v1 = %q", b)
		}
		vs, err := s.Versions(ctx, "a", "f")
		if err != nil || len(vs) != 3 || vs[0].Version != 1 || vs[2].Version != 3 {
			t.Fatalf("versions = %+v, %v", vs, err)
		}
	})
	t.Run("ophalen nieuwste of specifieke versie", func(t *testing.T) {
		s := factory(t)
		mustPut(t, s, "a", "f", "een", "text/plain")
		mustPut(t, s, "a", "f", "twee", "text/html")
		b, info := mustGet(t, s, "a", "f", 0)
		if b != "twee" || info.Version != 2 || info.ContentType != "text/html" {
			t.Fatalf("latest = %q %+v", b, info)
		}
		if _, _, err := s.Get(ctx, "a", "nope", 0); !errors.Is(err, ErrNietGevonden) {
			t.Fatalf("onbekend pad: %v", err)
		}
		if _, _, err := s.Get(ctx, "a", "f", 9); !errors.Is(err, ErrNietGevonden) {
			t.Fatalf("onbekende versie: %v", err)
		}
		if _, err := s.Versions(ctx, "a", "nope"); !errors.Is(err, ErrNietGevonden) {
			t.Fatalf("versions onbekend: %v", err)
		}
	})
	t.Run("lijst met prefix limit offset", func(t *testing.T) {
		s := factory(t)
		for i := 0; i < 5; i++ {
			mustPut(t, s, "a", fmt.Sprintf("img/%d.png", i), "x", "image/png")
		}
		mustPut(t, s, "a", "img/0.png", "y", "image/png") // tweede versie telt niet als extra object
		mustPut(t, s, "a", "doc/a.txt", "x", "text/plain")
		mustPut(t, s, "b", "img/9.png", "x", "image/png")
		r, err := s.List(ctx, "a", "img/", 2, 1)
		if err != nil || r.Total != 5 || r.Limit != 2 || r.Offset != 1 || len(r.Items) != 2 {
			t.Fatalf("list = %+v, %v", r, err)
		}
		if r.Items[0].Path != "img/1.png" || r.Items[1].Path != "img/2.png" {
			t.Fatalf("items = %+v", r.Items)
		}
		e, err := s.List(ctx, "a", "leeg/", 10, 0)
		if err != nil || e.Items == nil || len(e.Items) != 0 || e.Total != 0 {
			t.Fatalf("leeg = %+v, %v", e, err)
		}
	})
	t.Run("verwijderen alles of één versie", func(t *testing.T) {
		s := factory(t)
		mustPut(t, s, "a", "f", "een", "text/plain")
		mustPut(t, s, "a", "f", "twee", "text/plain")
		if err := s.Delete(ctx, "a", "f", 1); err != nil {
			t.Fatal(err)
		}
		if _, _, err := s.Get(ctx, "a", "f", 1); !errors.Is(err, ErrNietGevonden) {
			t.Fatalf("v1 nog aanwezig: %v", err)
		}
		if b, _ := mustGet(t, s, "a", "f", 0); b != "twee" {
			t.Fatalf("latest = %q", b)
		}
		if err := s.Delete(ctx, "a", "f", 0); err != nil {
			t.Fatal(err)
		}
		if _, _, err := s.Get(ctx, "a", "f", 0); !errors.Is(err, ErrNietGevonden) {
			t.Fatalf("na delete: %v", err)
		}
		if err := s.Delete(ctx, "a", "f", 0); !errors.Is(err, ErrNietGevonden) {
			t.Fatalf("onbekend: %v", err)
		}
	})
	t.Run("ongeldige paden", func(t *testing.T) {
		s := factory(t)
		bad := []string{"", "../x", "a/../b", "/abs", "a\x00b", strings.Repeat("a", 513)}
		for _, p := range bad {
			if _, err := s.Put(ctx, "a", p, strings.NewReader("x"), "text/plain"); !errors.Is(err, ErrOngeldigPad) {
				t.Errorf("Put(%q) = %v", p, err)
			}
			if _, _, err := s.Get(ctx, "a", p, 0); !errors.Is(err, ErrOngeldigPad) {
				t.Errorf("Get(%q) = %v", p, err)
			}
			if err := s.Delete(ctx, "a", p, 0); !errors.Is(err, ErrOngeldigPad) {
				t.Errorf("Delete(%q) = %v", p, err)
			}
		}
		if r, err := s.List(ctx, "a", "", 10, 0); err != nil || r.Total != 0 {
			t.Errorf("na ongeldige puts: %+v, %v", r, err)
		}
		mustPut(t, s, "a", strings.Repeat("a", 512), "x", "text/plain") // precies 512 is toegestaan
	})
	t.Run("tenant-isolatie", func(t *testing.T) {
		s := factory(t)
		mustPut(t, s, "b", "geheim", "van-b", "text/plain")
		if _, _, err := s.Get(ctx, "a", "geheim", 0); !errors.Is(err, ErrNietGevonden) {
			t.Fatalf("lezen: %v", err)
		}
		if err := s.Delete(ctx, "a", "geheim", 0); !errors.Is(err, ErrNietGevonden) {
			t.Fatalf("verwijderen: %v", err)
		}
		if v := mustPut(t, s, "a", "geheim", "van-a", "text/plain").Version; v != 1 {
			t.Fatalf("schrijven van A raakt B: versie %d", v)
		}
		if b, _ := mustGet(t, s, "b", "geheim", 0); b != "van-b" {
			t.Fatalf("B gewijzigd: %q", b)
		}
		if r, _ := s.List(ctx, "a", "", 10, 0); r.Total != 1 || r.Items[0].Version != 1 {
			t.Fatalf("lijst A = %+v", r)
		}
	})
	t.Run("falende body laat niets achter", func(t *testing.T) {
		s := factory(t)
		if _, err := s.Put(ctx, "a", "stuk", &failingReader{n: 100}, "text/plain"); err == nil {
			t.Fatal("verwacht fout")
		}
		if _, err := s.Versions(ctx, "a", "stuk"); !errors.Is(err, ErrNietGevonden) {
			t.Fatalf("na mislukte put: %v", err)
		}
		mustPut(t, s, "a", "heel", "ok", "text/plain")
		if _, err := s.Put(ctx, "a", "heel", &failingReader{n: 10}, "text/plain"); err == nil {
			t.Fatal("verwacht fout")
		}
		if v := mustPut(t, s, "a", "heel", "ok2", "text/plain").Version; v != 2 {
			t.Fatalf("versienummer na mislukte put = %d, wil 2", v)
		}
	})
	t.Run("quotum", func(t *testing.T) { runQuotaConformance(t, factory) })
}

func wantUsage(t *testing.T, s Storage, tenant string, used, quota int64) {
	t.Helper()
	u, err := s.Usage(context.Background(), tenant)
	if err != nil || u.Used != used || u.Quota != quota {
		t.Fatalf("Usage(%s) = %+v, %v; wil {%d %d}", tenant, u, err, used, quota)
	}
}

// runQuotaConformance test quotumcontrole, vrijgave bij verwijderen, override per tenant en Usage.
func runQuotaConformance(t *testing.T, factory func(t *testing.T) Storage) {
	ctx := context.Background()
	t.Run("standaardquotum is 1 GiB", func(t *testing.T) {
		s := factory(t)
		wantUsage(t, s, "a", 0, DefaultQuota)
	})
	t.Run("boven quotum geeft ErrQuotumVol en bewaart niets", func(t *testing.T) {
		s := factory(t)
		if err := s.SetQuota("a", 10); err != nil {
			t.Fatal(err)
		}
		mustPut(t, s, "a", "f", "123456", "text/plain")
		if _, err := s.Put(ctx, "a", "f", strings.NewReader("12345"), "text/plain"); !errors.Is(err, ErrQuotumVol) {
			t.Fatalf("put 5 bytes: %v", err)
		}
		if _, err := s.Put(ctx, "a", "nieuw", strings.NewReader("12345"), "text/plain"); !errors.Is(err, ErrQuotumVol) {
			t.Fatalf("nieuw pad: %v", err)
		}
		if _, err := s.Versions(ctx, "a", "nieuw"); !errors.Is(err, ErrNietGevonden) {
			t.Fatalf("nieuw pad bewaard: %v", err)
		}
		if vs, _ := s.Versions(ctx, "a", "f"); len(vs) != 1 {
			t.Fatalf("versies = %+v", vs)
		}
		wantUsage(t, s, "a", 6, 10)
		mustPut(t, s, "a", "g", "1234", "text/plain") // precies vol mag
		wantUsage(t, s, "a", 10, 10)
	})
	t.Run("verwijderen geeft ruimte direct vrij", func(t *testing.T) {
		s := factory(t)
		s.SetQuota("a", 10)
		mustPut(t, s, "a", "f", "12345", "text/plain")
		mustPut(t, s, "a", "f", "12345", "text/plain")
		if err := s.Delete(ctx, "a", "f", 1); err != nil {
			t.Fatal(err)
		}
		wantUsage(t, s, "a", 5, 10)
		if err := s.Delete(ctx, "a", "f", 0); err != nil {
			t.Fatal(err)
		}
		wantUsage(t, s, "a", 0, 10)
		mustPut(t, s, "a", "h", "1234567890", "text/plain")
	})
	t.Run("quotum per tenant en eigen gebruik", func(t *testing.T) {
		s := factory(t)
		s.SetQuota("a", 4)
		mustPut(t, s, "b", "f", "123456789", "text/plain")
		wantUsage(t, s, "a", 0, 4)
		wantUsage(t, s, "b", 9, DefaultQuota)
		if _, err := s.Put(ctx, "a", "f", strings.NewReader("12345"), "text/plain"); !errors.Is(err, ErrQuotumVol) {
			t.Fatalf("a: %v", err)
		}
		s.SetQuota("a", 0) // override weg: standaardquotum
		wantUsage(t, s, "a", 0, DefaultQuota)
	})
}
