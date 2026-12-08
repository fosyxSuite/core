package dbpct

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestShellQuote(t *testing.T) {
	cases := map[string]string{
		"cat": "cat", "/proc/net/fib_trie": "/proc/net/fib_trie", "": "''",
		"a b": "'a b'", "it's": `'it'\''s'`, "x;y": "'x;y'", "k=v": "k=v",
	}
	for in, want := range cases {
		if got := ShellQuote(in); got != want {
			t.Errorf("ShellQuote(%q) = %q, wil %q", in, got, want)
		}
	}
}

func TestParseRemote(t *testing.T) {
	cases := []struct {
		name string
		argv []string
		want RemoteOp
		err  error
	}{
		{"exec", []string{"exec", "101", "--", "cat", "/proc/net/fib_trie"}, RemoteOp{VMID: 101, Command: "cat /proc/net/fib_trie"}, nil},
		{"exec met spatie", []string{"exec", "101", "--", "echo", "a b"}, RemoteOp{VMID: 101, Command: "echo 'a b'"}, nil},
		{"push", []string{"push", "102", "/tmp/a", "/root/a"}, RemoteOp{VMID: 102, Command: "cat > /root/a", Src: "/tmp/a"}, nil},
		{"push perms", []string{"push", "102", "/tmp/a", "/root/a", "--perms", "640"}, RemoteOp{VMID: 102, Command: "cat > /root/a && chmod 640 /root/a", Src: "/tmp/a"}, nil},
		{"onbekend", []string{"destroy", "101"}, RemoteOp{}, ErrNotAllowed},
		{"vmid", []string{"exec", "abc", "--", "cat"}, RemoteOp{}, ErrInvalidVMID},
		{"te kort", []string{"exec"}, RemoteOp{}, ErrNotAllowed},
	}
	for _, c := range cases {
		got, err := ParseRemote(c.argv)
		if !errors.Is(err, c.err) || (c.err == nil && got != c.want) {
			t.Errorf("%s: got %+v, %v; wil %+v, %v", c.name, got, err, c.want, c.err)
		}
	}
}

func TestPickIPv4(t *testing.T) {
	cases := map[string]string{
		`[{"name":"lo","inet":"127.0.0.1/8"},{"name":"eth0","hwaddr":"aa","inet":"10.0.0.5/24","inet6":"fe80::1/64"}]`: "10.0.0.5",
		`[{"name":"lo","inet":"127.0.0.1/8"},{"name":"eth0","hwaddr":"aa"}]`:                                           "",
		`[]`:        "",
		`niet json`: "",
	}
	for in, want := range cases {
		if got := PickIPv4([]byte(in)); got != want {
			t.Errorf("PickIPv4(%s) = %q, wil %q", in, got, want)
		}
	}
}

func TestWaitForIPReturnsAsSoonAsKnown(t *testing.T) {
	n, slept := 0, time.Duration(0)
	poll := func(context.Context) (string, error) {
		n++
		if n < 4 {
			return "", errors.New("nog niet")
		}
		return "10.0.0.9", nil
	}
	ip, err := WaitForIP(context.Background(), poll, func(d time.Duration) { slept += d })
	if err != nil || ip != "10.0.0.9" || slept != 3*IPPollInterval {
		t.Fatalf("ip=%q err=%v slept=%v", ip, err, slept)
	}
}

func TestWaitForIPGivesUpAfter120s(t *testing.T) {
	slept := time.Duration(0)
	poll := func(context.Context) (string, error) { return "", nil }
	_, err := WaitForIP(context.Background(), poll, func(d time.Duration) { slept += d })
	if err == nil || err.Error() != "geen IP-adres na 120 s" || slept != 120*time.Second {
		t.Fatalf("err=%v slept=%v", err, slept)
	}
}

func TestUsePct(t *testing.T) {
	found := func(string) (string, error) { return "/usr/sbin/pct", nil }
	missing := func(string) (string, error) { return "", errors.New("niet gevonden") }
	if !UsePct(found) || UsePct(missing) {
		t.Fatal("UsePct moet pct in PATH volgen")
	}
}
