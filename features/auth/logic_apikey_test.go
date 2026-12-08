package auth

import (
	"strings"
	"testing"
)

func TestValidateKeyName(t *testing.T) {
	cases := []struct {
		name string
		want bool // true = geldig
	}{
		{"ci", true}, {"  ", false}, {"", false},
		{strings.Repeat("a", 64), true}, {strings.Repeat("a", 65), false},
		{strings.Repeat("é", 64), true},
	}
	for _, c := range cases {
		if got := ValidateKeyName(c.name) == ""; got != c.want {
			t.Errorf("%q: geldig=%v, wilde %v", c.name, got, c.want)
		}
	}
}

func TestNewAPIKeyAndHash(t *testing.T) {
	s, p := NewAPIKey([]byte{1, 2, 3, 4})
	if s != "fxk_01020304" || p != "fxk_01020304"[:12] {
		t.Errorf("kreeg %q %q", s, p)
	}
	s2, _ := NewAPIKey([]byte{1, 2, 3, 4})
	if s != s2 {
		t.Error("niet deterministisch")
	}
	h := HashAPIKey(s)
	if len(h) != 64 || h == s || h != strings.ToLower(h) || h != HashAPIKey(s) {
		t.Errorf("hash: %q", h)
	}
}

func TestToKeyViewHasStatusAndNoHash(t *testing.T) {
	v := ToKeyView(ApiKey{ID: 3, UserID: 2, Name: "ci", Prefix: "fxk_abcdefgh", KeyHash: "geheim"})
	if v.Status != "active" || v.Revoked || v.ID != 3 || v.Prefix != "fxk_abcdefgh" {
		t.Errorf("%+v", v)
	}
	if r := ToKeyView(ApiKey{Revoked: true}); r.Status != "revoked" || !r.Revoked {
		t.Errorf("%+v", r)
	}
}

func TestFilterUsersByQuery(t *testing.T) {
	us := []User{
		{ID: 1, Username: "Anna", Email: "a@x.nl"},
		{ID: 2, Username: "bram", Email: "BRAM@Firma.nl"},
		{ID: 3, Username: "cor", Email: "c@x.nl"},
	}
	ids := func(l []User) []int64 {
		out := []int64{}
		for _, u := range l {
			out = append(out, u.ID)
		}
		return out
	}
	cases := []struct {
		q    string
		want []int64
	}{
		{"", []int64{1, 2, 3}}, {"  ", []int64{1, 2, 3}}, {"ANN", []int64{1}},
		{"firma", []int64{2}}, {"@x.nl", []int64{1, 3}}, {"zzz", []int64{}},
	}
	for _, c := range cases {
		got := ids(FilterUsersByQuery(us, c.q))
		if len(got) != len(c.want) {
			t.Errorf("q=%q: %v, wilde %v", c.q, got, c.want)
			continue
		}
		for i := range got {
			if got[i] != c.want[i] {
				t.Errorf("q=%q: %v, wilde %v", c.q, got, c.want)
			}
		}
	}
	if FilterUsersByQuery(nil, "x") == nil {
		t.Error("moet niet-nil zijn")
	}
}
