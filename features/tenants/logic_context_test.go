package tenants

import (
	"errors"
	"fmt"
	"testing"
)

func TestHostName(t *testing.T) {
	cases := map[string]string{
		"":                      "",
		"acme.example.com":      "acme.example.com",
		"ACME.Example.com:8080": "acme.example.com",
		" acme.example.com. ":   "acme.example.com",
		"localhost:3000":        "localhost",
		"[::1]:80":              "::1",
	}
	for in, want := range cases {
		if got := HostName(in); got != want {
			t.Errorf("HostName(%q) = %q, wil %q", in, got, want)
		}
	}
}

func TestCheckUsable(t *testing.T) {
	if err := CheckUsable(Tenant{Status: StatusActive}); err != nil {
		t.Errorf("actief: %v", err)
	}
	if err := CheckUsable(Tenant{Status: StatusBlocked}); !errors.Is(err, ErrForbidden) {
		t.Errorf("geblokkeerd: %v", err)
	}
}

func TestMayUseTenantHeader(t *testing.T) {
	cases := []struct {
		role      string
		tenant    int64
		defaultID int64
		want      bool
	}{
		{"admin", 1, 1, true},
		{"admin", 0, 1, true},
		{"admin", 2, 1, false},
		{"user", 1, 1, false},
		{"", 0, 1, false},
	}
	for _, c := range cases {
		if got := MayUseTenantHeader(c.role, c.tenant, c.defaultID); got != c.want {
			t.Errorf("%+v: %v", c, got)
		}
	}
}

func TestBearerToken(t *testing.T) {
	cases := map[string]string{
		"Bearer abc":   "abc",
		"bearer  abc ": "abc",
		"Bearer ":      "",
		"Basic abc":    "",
		"":             "",
	}
	for in, want := range cases {
		if got := BearerToken(in); got != want {
			t.Errorf("BearerToken(%q) = %q, wil %q", in, got, want)
		}
	}
}

func TestStatusForError(t *testing.T) {
	cases := []struct {
		err  error
		want int
	}{
		{nil, 200},
		{ErrNotFound, 404},
		{fmt.Errorf("x: %w", ErrForbidden), 403},
		{errors.New("kapot"), 500},
	}
	for _, c := range cases {
		if got := StatusForError(c.err); got != c.want {
			t.Errorf("%v: %d", c.err, got)
		}
	}
}
