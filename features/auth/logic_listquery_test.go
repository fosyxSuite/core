package auth

import (
	"net/url"
	"testing"
)

func TestValidateListQuery(t *testing.T) {
	cases := []struct {
		raw  string
		want map[string]string
	}{
		{"", nil},
		{"limit=1&offset=0", nil},
		{"limit=200", nil},
		{"limit=500", map[string]string{"limit": "must be between 1 and 200"}},
		{"limit=0", map[string]string{"limit": "must be between 1 and 200"}},
		{"limit=-1", map[string]string{"limit": "must be between 1 and 200"}},
		{"limit=abc", map[string]string{"limit": "must be a whole number"}},
		{"offset=-1", map[string]string{"offset": "must be 0 or more"}},
		{"offset=abc", map[string]string{"offset": "must be a whole number"}},
		{"role=admin&offset=999", nil},
	}
	for _, c := range cases {
		q, _ := url.ParseQuery(c.raw)
		got := ValidateListQuery(q)
		if got == nil || len(got) != len(c.want) {
			t.Errorf("%q: kreeg %v, wil %v", c.raw, got, c.want)
			continue
		}
		for k, v := range c.want {
			if got[k] != v {
				t.Errorf("%q: veld %s = %q, wil %q", c.raw, k, got[k], v)
			}
		}
	}
}
