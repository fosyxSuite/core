package dbpct

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"

	"fosyx-platform/features/hosts"
)

// Aangepast aan Core: shell-tekens zijn geen gewone tekst meer maar worden geweigerd, en de runner wordt dan nooit aangeroepen.
func TestShellCharsAreRejectedAndNeverRun(t *testing.T) {
	f := &FakeRunner{}
	ex := &Executor{Runner: f}
	for _, evil := range []string{"a; rm -rf /", "$(id)", "`id`", "x && y", "a|b", "a>b", "a\nb"} {
		_, err := ex.Do(context.Background(), hosts.Conn{}, Command{Sub: "exec", VMID: 101, Program: "mkdir", Args: []string{evil}})
		if !errors.Is(err, ErrShellMeta) {
			t.Errorf("%q: %v", evil, err)
		}
	}
	if len(f.Calls) != 0 {
		t.Fatalf("runner aangeroepen: %v", f.Calls)
	}
}

func TestArgumentsStaySeparateElementsAndRunWithoutShell(t *testing.T) {
	f := &FakeRunner{}
	ex := &Executor{Runner: f}
	conn := hosts.Conn{Address: "https://pve:8006", TokenID: "root@pam!core", TokenSecret: "S3CR3T"}
	_, err := ex.Do(context.Background(), conn, Command{Sub: "exec", VMID: 101, Program: "mkdir", Args: []string{"-p", "/opt/met spatie", "/opt/b"}})
	if err != nil || len(f.Calls) != 1 {
		t.Fatalf("%v %v", err, f.Calls)
	}
	want := []string{"exec", "101", "--", "mkdir", "-p", "/opt/met spatie", "/opt/b"}
	if !reflect.DeepEqual(f.Calls[0].Args, want) || f.Calls[0].Conn.TokenSecret != "S3CR3T" {
		t.Errorf("%+v", f.Calls[0])
	}
}

func TestRejectedCommandsAreNeverRun(t *testing.T) {
	f := &FakeRunner{}
	ex := &Executor{Runner: f}
	for _, c := range []Command{
		{Sub: "destroy", VMID: 101},
		{Sub: "exec", VMID: 101, Program: "sh", Args: []string{"-c", "id"}},
		{Sub: "exec", VMID: 101, Program: "rm", Args: []string{"-rf", "/"}},
		{Sub: "exec", VMID: 101, Program: "tar", Args: []string{"--to-command=id"}},
		{Sub: "exec", VMID: 1, Program: "tar"},
		{Sub: "push", VMID: 101, Src: "/a;b", Dst: "/c"},
	} {
		if _, err := ex.Do(context.Background(), hosts.Conn{}, c); err == nil {
			t.Errorf("accepted %+v", c)
		}
	}
	if len(f.Calls) != 0 {
		t.Errorf("runner called: %v", f.Calls)
	}
}

func TestExecutorLogsMaskedArgs(t *testing.T) {
	f := &FakeRunner{Out: "created user with pw hunter2\n"}
	var lines []string
	ex := &Executor{Runner: f, Log: func(l string) { lines = append(lines, l) }}
	res, err := ex.Do(context.Background(), hosts.Conn{}, Command{Sub: "exec", VMID: 101, Program: "useradd",
		Args: []string{"--password", "hunter2", "bob"}, Secrets: []string{"hunter2"}})
	if err != nil {
		t.Fatal(err)
	}
	if len(lines) != 1 || strings.Contains(lines[0], "hunter2") {
		t.Errorf("log: %v", lines)
	}
	if strings.Contains(res.Output, "hunter2") {
		t.Errorf("output: %q", res.Output)
	}
}

func TestExecutorBoundsOutputAndMasksErrors(t *testing.T) {
	f := &FakeRunner{Out: strings.Repeat("x", 100), Exit: 2, Err: errors.New("failed with hunter2")}
	ex := &Executor{Runner: f, MaxOutput: 10}
	res, err := ex.Do(context.Background(), hosts.Conn{}, Command{Sub: "exec", VMID: 101, Program: "tar", Secrets: []string{"hunter2"}})
	if !res.Truncated || res.ExitCode != 2 || len(res.Output) > 10+len("\n[uitvoer afgekapt]") {
		t.Errorf("%+v", res)
	}
	if err == nil || strings.Contains(err.Error(), "hunter2") {
		t.Errorf("err: %v", err)
	}
}

func TestExecutorNeverLeaksTheApiToken(t *testing.T) {
	f := &FakeRunner{Out: "token is TOK3N-GEHEIM\n", Err: errors.New("mislukt met TOK3N-GEHEIM")}
	var lines []string
	ex := &Executor{Runner: f, Log: func(l string) { lines = append(lines, l) }}
	conn := hosts.Conn{Address: "https://pve:8006", TokenID: "root@pam!core", TokenSecret: "TOK3N-GEHEIM"}
	res, err := ex.Do(context.Background(), conn, Command{Sub: "exec", VMID: 101, Program: "cat", Args: []string{"/etc/hostname"}})
	if strings.Contains(res.Output, "TOK3N") || strings.Contains(strings.Join(lines, "\n"), "TOK3N") || err == nil || strings.Contains(err.Error(), "TOK3N") {
		t.Errorf("token zichtbaar: %q %v %v", res.Output, lines, err)
	}
}
