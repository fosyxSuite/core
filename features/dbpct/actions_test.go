package dbpct

import (
	"bytes"
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	"fosyx-platform/features/hosts"
	"fosyx-platform/platform"
)

var (
	t0      = time.Date(2026, 12, 8, 10, 0, 0, 0, time.UTC)
	admin   = platform.Principal{ID: 1, Username: "root", Role: "admin"}
	testKey = bytes.Repeat([]byte{7}, 32)
)

const tokenSecret = "S3CR3T-TOKEN-WAARDE"

// scene is een Core-host met een nep-Proxmox (hosts.FakeAdapter) en een nep-uitvoerder.
type scene struct {
	ctx    context.Context
	env    Env
	rt     Runtime
	runner *FakeRunner
	pve    *hosts.FakeAdapter
	hostID int64
}

func newScene(t *testing.T) *scene {
	t.Helper()
	enc, err := hosts.EncryptSecret(testKey, tokenSecret, bytes.Repeat([]byte{1}, 12))
	if err != nil {
		t.Fatal(err)
	}
	hs := hosts.NewMemStore()
	h := hosts.Host{Name: "pve1", Address: "https://pve1:8006", TokenID: "root@pam!core", TokenSecretEnc: enc,
		Status: hosts.StatusOnline, LastSeenAt: t0, CreatedAt: t0}
	if err := hs.CreateHost(context.Background(), &h); err != nil {
		t.Fatal(err)
	}
	s := &scene{runner: &FakeRunner{Out: "ok\n"}, pve: &hosts.FakeAdapter{}, hostID: h.ID, env: NewTestEnv(t0)}
	s.rt = Runtime{Hosts: hs, HostsRT: hosts.Runtime{Adapter: s.pve, Key: testKey}, Exec: &Executor{Runner: s.runner, MaxOutput: 1024}}
	s.ctx = WithRuntime(context.Background(), s.rt)
	return s
}

func (s *scene) run(vmid string, in ExecInput) (ExecResult, error) {
	return ExecCommand(s.ctx, s.env, admin, ExecCommandRequest{ID: s.hostID, Vmid: vmid, Body: in})
}

func TestExecAllowedCommandRunsViaTheHostConnection(t *testing.T) {
	s := newScene(t)
	res, err := s.run("101", ExecInput{Program: "mkdir", Args: []string{"-p", "/opt/yb"}})
	if err != nil || res.ExitCode != 0 || res.Output != "ok\n" || res.Truncated {
		t.Fatalf("%+v %v", res, err)
	}
	if len(s.runner.Calls) != 1 {
		t.Fatalf("%+v", s.runner.Calls)
	}
	c := s.runner.Calls[0]
	if !reflect.DeepEqual(c.Args, []string{"exec", "101", "--", "mkdir", "-p", "/opt/yb"}) {
		t.Errorf("argv: %v", c.Args)
	}
	if c.Conn.Address != "https://pve1:8006" || c.Conn.TokenID != "root@pam!core" || c.Conn.TokenSecret != tokenSecret {
		t.Errorf("de runner kreeg niet de verbinding van de host: %v", c.Conn)
	}
	if s.pve.Calls == 0 {
		t.Error("de Proxmox-koppeling van de host is niet gecontroleerd")
	}
}

func TestExecReturnsExitCodeAndOutputOfFailingCommand(t *testing.T) {
	s := newScene(t)
	s.runner.Exit, s.runner.Out = 3, "boem\n"
	res, err := s.run("101", ExecInput{Program: "cat", Args: []string{"/nope"}})
	if err != nil || res.ExitCode != 3 || res.Output != "boem\n" {
		t.Fatalf("%+v %v", res, err)
	}
}

func TestExecRefusesDisallowedCommandsWithoutTouchingProxmox(t *testing.T) {
	cases := []struct {
		name string
		in   ExecInput
		want error
	}{
		{"rm -rf /", ExecInput{Program: "rm", Args: []string{"-rf", "/"}}, ErrNotAllowed},
		{"shell", ExecInput{Program: "sh", Args: []string{"-c", "id"}}, ErrNotAllowed},
		{"pad", ExecInput{Program: "/bin/tar"}, ErrNotAllowed},
		{"leeg programma", ExecInput{}, ErrNotAllowed},
		{"onbekende optie", ExecInput{Program: "tar", Args: []string{"--to-command=id"}}, ErrNotAllowed},
		{"puntkomma", ExecInput{Program: "mkdir", Args: []string{"a;b"}}, ErrShellMeta},
		{"pipe", ExecInput{Program: "cat", Args: []string{"a|b"}}, ErrShellMeta},
		{"ampersand", ExecInput{Program: "cat", Args: []string{"a&b"}}, ErrShellMeta},
		{"substitutie", ExecInput{Program: "cat", Args: []string{"$(id)"}}, ErrShellMeta},
		{"backticks", ExecInput{Program: "cat", Args: []string{"`id`"}}, ErrShellMeta},
		{"omleiding", ExecInput{Program: "cat", Args: []string{"a>b"}}, ErrShellMeta},
		{"nieuwe regel", ExecInput{Program: "cat", Args: []string{"a\nb"}}, ErrShellMeta},
		{"NUL", ExecInput{Program: "cat", Args: []string{"a\x00b"}}, ErrInvalidArg},
	}
	for _, c := range cases {
		s := newScene(t)
		if _, err := s.run("101", c.in); !errors.Is(err, c.want) {
			t.Errorf("%s: %v (wil %v)", c.name, err, c.want)
		}
		if len(s.runner.Calls) != 0 || s.pve.Calls != 0 {
			t.Errorf("%s: er is toch iets uitgevoerd of naar Proxmox gestuurd", c.name)
		}
	}
}

func TestExecInvalidVMIDIsRefusedWithoutAnyCall(t *testing.T) {
	for _, vmid := range []string{"", "abc", "0", "-1", "1.5", "99", "1e3", "10 1"} {
		s := newScene(t)
		if _, err := s.run(vmid, ExecInput{Program: "cat"}); !errors.Is(err, ErrInvalidVMID) {
			t.Errorf("%q: %v", vmid, err)
		}
		if len(s.runner.Calls) != 0 || s.pve.Calls != 0 {
			t.Errorf("%q: toch aanroepen", vmid)
		}
	}
}

func TestExecUnknownHostIsNotFoundAndRunsNothing(t *testing.T) {
	s := newScene(t)
	_, err := ExecCommand(s.ctx, s.env, admin, ExecCommandRequest{ID: 99, Vmid: "101", Body: ExecInput{Program: "cat"}})
	if !errors.Is(err, ErrNotFound) || len(s.runner.Calls) != 0 {
		t.Fatalf("%v %v", err, s.runner.Calls)
	}
}

func TestExecUnreachableHostOrBadTokenIsBadGatewayAndRunsNothing(t *testing.T) {
	for _, e := range []error{hosts.ErrHostUnreachable, hosts.ErrTokenInvalid, context.DeadlineExceeded, errors.New("connection refused")} {
		s := newScene(t)
		s.pve.CheckE = e
		_, err := s.run("101", ExecInput{Program: "cat"})
		if !errors.Is(err, ErrHostUnreachable) || len(s.runner.Calls) != 0 {
			t.Errorf("%v: %v %v", e, err, s.runner.Calls)
		}
	}
}

func TestExecWithoutTokenKeyIsErrNoKey(t *testing.T) {
	s := newScene(t)
	s.rt.HostsRT.Key = nil
	ctx := WithRuntime(context.Background(), s.rt)
	_, err := ExecCommand(ctx, s.env, admin, ExecCommandRequest{ID: s.hostID, Vmid: "101", Body: ExecInput{Program: "cat"}})
	if !errors.Is(err, ErrNoKey) || len(s.runner.Calls) != 0 {
		t.Fatalf("%v", err)
	}
}

func TestExecRunnerFailureIsErrExecFailedWithoutTokenInMessage(t *testing.T) {
	s := newScene(t)
	s.runner.Err = errors.New("pct kapot " + tokenSecret)
	_, err := s.run("101", ExecInput{Program: "cat"})
	if !errors.Is(err, ErrExecFailed) || strings.Contains(err.Error(), tokenSecret) {
		t.Fatalf("%v", err)
	}
}

func TestExecMasksTheTokenInOutput(t *testing.T) {
	s := newScene(t)
	s.runner.Out = "geheim: " + tokenSecret + "\n"
	res, err := s.run("101", ExecInput{Program: "cat"})
	if err != nil || strings.Contains(res.Output, tokenSecret) || !strings.Contains(res.Output, Mask) {
		t.Fatalf("%+v %v", res, err)
	}
}
