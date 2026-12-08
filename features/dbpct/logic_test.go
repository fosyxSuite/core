package dbpct

import (
	"errors"
	"reflect"
	"strings"
	"testing"
)

func TestParseVMID(t *testing.T) {
	good := map[string]int{"101": 101, " 101 ": 101, "100": 100, "999999999": 999999999}
	for in, want := range good {
		if got, err := ParseVMID(in); err != nil || got != want {
			t.Errorf("%q: %d %v", in, got, err)
		}
	}
	for _, in := range []string{"", " ", "abc", "-5", "+101", "1.5", "1e3", "0", "99", "1000000000", "99999999999999999999", "10 1", "０１０１"} {
		if got, err := ParseVMID(in); !errors.Is(err, ErrInvalidVMID) || got != 0 {
			t.Errorf("%q: %d %v", in, got, err)
		}
	}
}

func TestValidVMID(t *testing.T) {
	for id, ok := range map[int]bool{99: false, 100: true, 12345: true, 999999999: true, 1000000000: false, 0: false, -5: false} {
		err := ValidVMID(id)
		if ok != (err == nil) || (!ok && !errors.Is(err, ErrInvalidVMID)) {
			t.Errorf("id %d: %v", id, err)
		}
	}
}

func TestValidPath(t *testing.T) {
	good := []string{"/", "/opt/yb/bin/yugabyted", "/tmp/a-b_c.d+1"}
	bad := []string{"", "rel/path", "/a/../b", "/a b", "/a;b", "/a$(x)", "/a`x`", "/a\nb", "/a\x00b", "/a*", "/" + strings.Repeat("a", 255)}
	for _, p := range good {
		if err := ValidPath(p); err != nil {
			t.Errorf("%q: %v", p, err)
		}
	}
	for _, p := range bad {
		if err := ValidPath(p); !errors.Is(err, ErrInvalidPath) {
			t.Errorf("%q: %v", p, err)
		}
	}
}

func TestCheckSubcommandAndProgram(t *testing.T) {
	for _, s := range []string{"exec", "push"} {
		if CheckSubcommand(s) != nil {
			t.Errorf("%s", s)
		}
	}
	for _, s := range []string{"", "destroy", "EXEC", "exec ", "enter", "pull", "stop"} {
		if !errors.Is(CheckSubcommand(s), ErrNotAllowed) {
			t.Errorf("%q", s)
		}
	}
	if CheckProgram("yugabyted") != nil || CheckProgram("tar") != nil {
		t.Error("allowed program refused")
	}
	for _, p := range []string{"", "sh", "bash", "/bin/tar", "tar x", "rm", "TAR"} {
		if !errors.Is(CheckProgram(p), ErrNotAllowed) {
			t.Errorf("%q", p)
		}
	}
}

func TestCheckOptionsAllowsKnownOptionsAndFreeArguments(t *testing.T) {
	ok := []struct {
		prog string
		args []string
	}{
		{"tar", []string{"-xzf", "/tmp/a.tgz", "-C", "/opt/yb", "--strip-components=1"}},
		{"apt-get", []string{"install", "-y", "python3", "libatomic1"}},
		{"mkdir", []string{"-p", "/opt/yb", "/opt/yb/data"}},
		{"ln", []string{"-sf", "/a", "/b"}},
		{"sysctl", []string{"--system"}},
		{"systemctl", []string{"enable", "--now", "chrony"}},
		{"chronyc", []string{"makestep"}},
		{"cat", []string{"/etc/hostname"}},
		{"yugabyted", []string{"start", "--advertise_address=10.0.0.1", "--base_dir=/opt/yb/data", "--master_flags=replication_factor=3", "--join=10.0.0.2"}},
		{"post_install.sh", nil},
		{"tar", nil},
	}
	for _, c := range ok {
		if err := CheckOptions(c.prog, c.args); err != nil {
			t.Errorf("%s %v: %v", c.prog, c.args, err)
		}
	}
}

func TestCheckOptionsRefusesOptionsOutsideTheAllowlist(t *testing.T) {
	bad := []struct {
		prog string
		args []string
	}{
		{"tar", []string{"--to-command=id"}},
		{"tar", []string{"-xf", "a.tar", "--checkpoint-action=exec=id"}},
		{"tar", []string{"-"}},
		{"apt-get", []string{"-o", "APT::Update::Pre-Invoke::=id"}},
		{"cat", []string{"-n", "/etc/passwd"}},
		{"mkdir", []string{"--"}},
		{"useradd", []string{"--badoption", "bob"}},
		{"yugabyted", []string{"start", "--callhome=false;x"}},
		{"post_install.sh", []string{"--help"}},
		{"nietbestaand", []string{"-x"}},
		{"tar", []string{"-XZF"}},
	}
	for _, c := range bad {
		if err := CheckOptions(c.prog, c.args); !errors.Is(err, ErrNotAllowed) {
			t.Errorf("%s %v: %v", c.prog, c.args, err)
		}
	}
}

func TestCheckArgsRefusesShellMetaCharacters(t *testing.T) {
	for _, a := range []string{"a;b", "a|b", "a&b", "x && y", "$(id)", "`id`", "a>b", "a<b", "a\nb", "a\rb", "; rm -rf /", "x$(y"} {
		if err := CheckArgs([]string{"ok", a}); !errors.Is(err, ErrShellMeta) {
			t.Errorf("%q: %v", a, err)
		}
	}
}

func TestCheckArgsAcceptsPlainText(t *testing.T) {
	plain := []string{"-p", "/opt/with space", "--master_flags=replication_factor=3", "ü", "a=b", "it's", `say "hi"`, "a$b", "~", "*", ""}
	if err := CheckArgs(plain); err != nil {
		t.Errorf("gewone tekst geweigerd: %v", err)
	}
	if CheckArgs(nil) != nil || CheckArgs([]string{}) != nil {
		t.Error("geen argumenten is geldig")
	}
}

func TestCheckArgsLimits(t *testing.T) {
	if !errors.Is(CheckArgs([]string{"a\x00b"}), ErrInvalidArg) {
		t.Error("NUL")
	}
	if !errors.Is(CheckArgs([]string{strings.Repeat("a", 4097)}), ErrInvalidArg) {
		t.Error("long")
	}
	if CheckArgs([]string{strings.Repeat("a", 4096)}) != nil {
		t.Error("4096 bytes mag")
	}
	if !errors.Is(CheckArgs(make([]string, 65)), ErrInvalidArg) {
		t.Error("count")
	}
	if CheckArgs(make([]string, 64)) != nil {
		t.Error("64 argumenten mag")
	}
}

func TestBuildArgv(t *testing.T) {
	got, err := BuildArgv(Command{Sub: "exec", VMID: 101, Program: "yugabyted", Args: []string{"start", "--join=10.0.0.1"}})
	want := []string{"exec", "101", "--", "yugabyted", "start", "--join=10.0.0.1"}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("exec: %v %v", got, err)
	}
	got, err = BuildArgv(Command{Sub: "push", VMID: 101, Src: "/tmp/a.tgz", Dst: "/opt/a.tgz"})
	if err != nil || !reflect.DeepEqual(got, []string{"push", "101", "/tmp/a.tgz", "/opt/a.tgz"}) {
		t.Errorf("push: %v %v", got, err)
	}
	got, _ = BuildArgv(Command{Sub: "push", VMID: 101, Src: "/tmp/a", Dst: "/opt/a", Perms: "0644"})
	if !reflect.DeepEqual(got, []string{"push", "101", "/tmp/a", "/opt/a", "--perms", "0644"}) {
		t.Errorf("perms: %v", got)
	}
}

func TestBuildArgvRejects(t *testing.T) {
	cases := []struct {
		c   Command
		err error
	}{
		{Command{Sub: "destroy", VMID: 101}, ErrNotAllowed},
		{Command{Sub: "exec", VMID: 5, Program: "tar"}, ErrInvalidVMID},
		{Command{Sub: "exec", VMID: 101, Program: "sh", Args: []string{"-c", "id"}}, ErrNotAllowed},
		{Command{Sub: "exec", VMID: 101, Program: "rm", Args: []string{"-rf", "/"}}, ErrNotAllowed},
		{Command{Sub: "exec", VMID: 101, Program: "onbekend"}, ErrNotAllowed},
		{Command{Sub: "exec", VMID: 101, Program: "tar", Args: []string{"--to-command=id"}}, ErrNotAllowed},
		{Command{Sub: "exec", VMID: 101, Program: "mkdir", Args: []string{"a;b"}}, ErrShellMeta},
		{Command{Sub: "exec", VMID: 101, Program: "cat", Args: []string{"$(id)"}}, ErrShellMeta},
		{Command{Sub: "exec", VMID: 101, Program: "cat", Args: []string{"a\x00b"}}, ErrInvalidArg},
		{Command{Sub: "push", VMID: 101, Src: "/tmp/a", Dst: "etc/x"}, ErrInvalidPath},
		{Command{Sub: "push", VMID: 101, Src: "/tmp/a;id", Dst: "/etc/x"}, ErrInvalidPath},
		{Command{Sub: "push", VMID: 101, Src: "/tmp/a", Dst: "/etc/x", Perms: "rwx"}, ErrInvalidArg},
	}
	for i, tc := range cases {
		if _, err := BuildArgv(tc.c); !errors.Is(err, tc.err) {
			t.Errorf("case %d: %v (wil %v)", i, err, tc.err)
		}
	}
}

func TestTruncateOutput(t *testing.T) {
	if s, cut := TruncateOutput("abc", 3); s != "abc" || cut {
		t.Errorf("%q %v", s, cut)
	}
	s, cut := TruncateOutput("abcdef", 3)
	if !cut || !strings.HasPrefix(s, "abc") || !strings.HasSuffix(s, "\n[uitvoer afgekapt]") || strings.Contains(s, "d") {
		t.Errorf("%q %v", s, cut)
	}
	s, _ = TruncateOutput("aé", 2) // é is 2 bytes: past niet half
	if strings.Contains(s, "\ufffd") || !strings.HasPrefix(s, "a") || strings.Contains(s, "é") {
		t.Errorf("%q", s)
	}
	if _, cut := TruncateOutput(strings.Repeat("x", DefaultMaxOutput+1), 0); !cut {
		t.Error("default max")
	}
}

func TestMaskSecrets(t *testing.T) {
	if got := MaskSecrets("pw=hunter2 and hunter2x", "hunter2", "", "hunter2x"); got != "pw=*** and ***" {
		t.Errorf("%q", got)
	}
	if got := MaskSecrets("plain", ""); got != "plain" {
		t.Errorf("%q", got)
	}
}

func TestMaskArgs(t *testing.T) {
	in := []string{"exec", "101", "--", "useradd", "--password", "s3cr3t", "DB_PASSWORD=abc", "--token=xyz", "name=bob", "id-s3cr3t"}
	orig := append([]string(nil), in...)
	got := MaskArgs(in, []string{"s3cr3t"})
	want := []string{"exec", "101", "--", "useradd", "--password", "***", "DB_PASSWORD=***", "--token=***", "name=bob", "id-***"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("%v", got)
	}
	if !reflect.DeepEqual(in, orig) {
		t.Error("input changed")
	}
}

func TestLogLine(t *testing.T) {
	got := LogLine([]string{"exec", "101", "--", "useradd", "--password", "pw1"}, nil)
	if got != "pct exec 101 -- useradd --password ***" {
		t.Errorf("%q", got)
	}
}
