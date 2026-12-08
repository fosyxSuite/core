package storage

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"testing"

	"fosyx-platform/platform"
)

func TestStatusForError(t *testing.T) {
	cases := []struct {
		err  error
		want int
	}{
		{ErrNietGevonden, 404}, {ErrOngeldigPad, 400}, {ErrOngeldigeVersie, 400}, {ErrOngeldigeQuery, 400},
		{ErrQuotumVol, 413}, {ErrGeenTenant, 403}, {errors.New("kapot"), 500},
		{fmt.Errorf("ingepakt: %w", ErrNietGevonden), 404},
	}
	for _, c := range cases {
		if got := StatusForError(c.err); got != c.want {
			t.Errorf("%v: %d, wil %d", c.err, got, c.want)
		}
	}
}

func TestParseVersion(t *testing.T) {
	ok := map[string]int{"": 0, " ": 0, "1": 1, "12": 12}
	for in, want := range ok {
		if got, err := ParseVersion(in); err != nil || got != want {
			t.Errorf("%q: %d %v", in, got, err)
		}
	}
	for _, in := range []string{"0", "-1", "x", "1.5"} {
		if _, err := ParseVersion(in); !errors.Is(err, ErrOngeldigeVersie) {
			t.Errorf("%q: %v", in, err)
		}
	}
}

func TestParseListQuery(t *testing.T) {
	p, l, o, err := ParseListQuery(url.Values{})
	if err != nil || p != "" || l != DefaultLimit || o != 0 {
		t.Fatalf("default: %q %d %d %v", p, l, o, err)
	}
	p, l, o, err = ParseListQuery(url.Values{"prefix": {"a/"}, "limit": {"5"}, "offset": {"2"}})
	if err != nil || p != "a/" || l != 5 || o != 2 {
		t.Fatalf("waarden: %q %d %d %v", p, l, o, err)
	}
	if _, l, _, _ := ParseListQuery(url.Values{"limit": {"999999"}}); l != MaxLimit {
		t.Errorf("limit niet begrensd: %d", l)
	}
	for _, q := range []url.Values{{"limit": {"0"}}, {"limit": {"x"}}, {"offset": {"-1"}}, {"offset": {"y"}}} {
		if _, _, _, err := ParseListQuery(q); !errors.Is(err, ErrOngeldigeQuery) {
			t.Errorf("%v: %v", q, err)
		}
	}
}

func TestSplitVersionsPath(t *testing.T) {
	cases := []struct {
		in, base string
		ok       bool
	}{
		{"a/b/versies", "a/b", true}, {"x/versies", "x", true}, {"versies", "versies", false},
		{"/versies", "/versies", false}, {"a/versiesx", "a/versiesx", false},
	}
	for _, c := range cases {
		if b, ok := SplitVersionsPath(c.in); b != c.base || ok != c.ok {
			t.Errorf("%q: (%q,%v)", c.in, b, ok)
		}
	}
}

func TestTenantKey(t *testing.T) {
	ctx := platform.WithTenant(context.Background(), platform.TenantContext{ID: 7})
	if k, err := TenantKey(ctx, platform.Principal{TenantID: 3}); err != nil || k != "7" {
		t.Errorf("context gaat voor: %q %v", k, err)
	}
	if k, err := TenantKey(context.Background(), platform.Principal{TenantID: 3}); err != nil || k != "3" {
		t.Errorf("principal: %q %v", k, err)
	}
	if _, err := TenantKey(context.Background(), platform.Principal{}); !errors.Is(err, ErrGeenTenant) {
		t.Errorf("geen tenant: %v", err)
	}
}

func TestStorageFromEnv(t *testing.T) {
	dir := t.TempDir()
	env := map[string]string{"DATA_DIR": dir, QuotaEnv: "2048"}
	s := StorageFromEnv(func(k string) string { return env[k] }, nil)
	if u, err := s.Usage(context.Background(), "1"); err != nil || u.Quota != 2048 {
		t.Errorf("quotum uit env: %+v %v", u, err)
	}
	env[QuotaEnv] = "abc"
	s = StorageFromEnv(func(k string) string { return env[k] }, nil)
	if u, _ := s.Usage(context.Background(), "1"); u.Quota != DefaultQuota {
		t.Errorf("ongeldig quotum moet standaard blijven: %d", u.Quota)
	}
}
