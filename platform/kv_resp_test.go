package platform

import (
	"bufio"
	"errors"
	"reflect"
	"strings"
	"testing"
)

func TestNormalizeRange(t *testing.T) {
	cases := []struct {
		name        string
		start, stop int
		n           int
		from, to    int
		ok          bool
	}{
		{"alles", 0, -1, 5, 0, 5, true},
		{"midden", 1, 2, 5, 1, 3, true},
		{"negatief", -2, -1, 5, 3, 5, true},
		{"stop voorbij einde", 3, 100, 5, 3, 5, true},
		{"start ver negatief", -100, 1, 5, 0, 2, true},
		{"omgekeerd", 3, 1, 5, 0, 0, false},
		{"start voorbij einde", 5, 6, 5, 0, 0, false},
		{"lege lijst", 0, -1, 0, 0, 0, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			from, to, ok := normalizeRange(c.start, c.stop, c.n)
			if ok != c.ok || (ok && (from != c.from || to != c.to)) {
				t.Fatalf("got (%d,%d,%v)", from, to, ok)
			}
		})
	}
}

func TestParseRedisURL(t *testing.T) {
	ok := []struct {
		in   string
		want redisOpts
	}{
		{"redis://127.0.0.1:6379/2", redisOpts{Addr: "127.0.0.1:6379", DB: 2}},
		{"redis://:geheim@cache/0", redisOpts{Addr: "cache:6379", Password: "geheim"}},
		{"redis://gebruiker:pw@h:7000", redisOpts{Addr: "h:7000", Password: "pw"}},
		{"rediss://h", redisOpts{Addr: "h:6379", TLS: true}},
	}
	for _, c := range ok {
		got, err := parseRedisURL(c.in)
		if err != nil || got != c.want {
			t.Errorf("%s: got %+v err %v", c.in, got, err)
		}
	}
	for _, bad := range []string{"", "http://h", "redis://", "redis://h/abc", "redis://h/-1", "geen url"} {
		if _, err := parseRedisURL(bad); err == nil {
			t.Errorf("%q moet falen", bad)
		}
	}
	if _, err := parseRedisURL("http://:topgeheim@h"); err == nil || strings.Contains(err.Error(), "topgeheim") {
		t.Errorf("foutmelding mag wachtwoord niet noemen: %v", err)
	}
}

func TestEncodeCommand(t *testing.T) {
	got := string(encodeCommand("SET", "k", "v"))
	if got != "*3\r\n$3\r\nSET\r\n$1\r\nk\r\n$1\r\nv\r\n" {
		t.Fatalf("got %q", got)
	}
	if got := string(encodeCommand("SET", "k", "é")); !strings.Contains(got, "$2\r\né\r\n") {
		t.Fatalf("lengte in bytes: %q", got)
	}
}

func TestReadReply(t *testing.T) {
	cases := []struct {
		in   string
		want any
	}{
		{"+OK\r\n", "OK"},
		{":42\r\n", int64(42)},
		{"$3\r\nfoo\r\n", "foo"},
		{"$0\r\n\r\n", ""},
		{"$-1\r\n", nil},
		{"*-1\r\n", nil},
		{"*2\r\n$1\r\na\r\n:7\r\n", []any{"a", int64(7)}},
		{"*0\r\n", []any{}},
	}
	for _, c := range cases {
		got, err := readReply(bufio.NewReader(strings.NewReader(c.in)))
		if err != nil || !reflect.DeepEqual(got, c.want) {
			t.Errorf("%q: got %#v err %v", c.in, got, err)
		}
	}
	_, err := readReply(bufio.NewReader(strings.NewReader("-ERR boem\r\n")))
	var re redisError
	if !errors.As(err, &re) || string(re) != "ERR boem" {
		t.Errorf("foutantwoord: %v", err)
	}
	if _, err := readReply(bufio.NewReader(strings.NewReader("?x\r\n"))); err == nil {
		t.Error("ongeldig voorvoegsel moet falen")
	}
}
