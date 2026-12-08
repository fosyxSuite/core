package hostperms

import (
	"bytes"
	"context"
	"errors"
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

const (
	sshPassword = "R00t-W@chtwoord-XYZ"
	sshKey      = "-----BEGIN OPENSSH PRIVATE KEY-----\nSECRETKEYLINE123456\n-----END OPENSSH PRIVATE KEY-----"
	tokenSecret = "S3CR3T-TOKEN-WAARDE"
)

type scene struct {
	ctx     context.Context
	env     Env
	rt      Runtime
	perms   *FakePerms
	ssh     *FakeSSH
	hostID  int64
	resumed []int64
	audits  []string
	logs    []string
}

func missingTemplate() PermInfo {
	var eff []string
	for _, p := range RequiredPrivileges() {
		if p != PrivTemplate {
			eff = append(eff, p)
		}
	}
	return PermInfo{Role: "FosyxCore", RolePrivs: []string{"VM.Audit", "Datastore.Audit"}, Effective: eff}
}

func completeInfo() PermInfo {
	return PermInfo{Role: "FosyxCore", RolePrivs: RequiredPrivileges(), Effective: RequiredPrivileges()}
}

func newScene(t *testing.T, infos ...PermInfo) *scene {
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
	s := &scene{perms: &FakePerms{Infos: infos}, ssh: &FakeSSH{}, hostID: h.ID, env: NewTestEnv(t0)}
	s.rt = Runtime{
		Hosts: hs, HostsRT: hosts.Runtime{Adapter: &hosts.FakeAdapter{}, Key: testKey},
		Perms: s.perms, SSH: s.ssh,
		Resume: func(_ context.Context, id int64) error { s.resumed = append(s.resumed, id); return nil },
		Audit: func(_ context.Context, _ platform.Principal, action, entity, id string) error {
			s.audits = append(s.audits, action+"|"+entity+"|"+id)
			return nil
		},
		Log: func(l string) { s.logs = append(s.logs, l) },
	}
	s.ctx = WithRuntime(context.Background(), s.rt)
	return s
}

func (s *scene) leaks(secret string) bool {
	all := strings.Join(s.logs, "\n") + strings.Join(s.audits, "\n")
	return strings.Contains(all, secret)
}

func TestGetPermissionsShowsMissingTemplateRight(t *testing.T) {
	s := newScene(t, missingTemplate())
	st, err := GetPermissions(s.ctx, s.env, admin, GetPermissionsRequest{ID: s.hostID})
	if err != nil || st.Compleet || len(st.Ontbrekend) != 1 || st.Ontbrekend[0] != PrivTemplate {
		t.Fatalf("status %+v err %v", st, err)
	}
	for _, r := range st.Rechten {
		if r.Recht == PrivTemplate && r.Aanwezig {
			t.Error("template-recht staat als aanwezig")
		}
	}
}

func TestGetPermissionsCompleteAndUnknownHost(t *testing.T) {
	s := newScene(t, completeInfo())
	st, err := GetPermissions(s.ctx, s.env, admin, GetPermissionsRequest{ID: s.hostID})
	if err != nil || !st.Compleet || st.Ontbrekend == nil || len(st.Ontbrekend) != 0 {
		t.Fatalf("status %+v err %v", st, err)
	}
	if _, err := GetPermissions(s.ctx, s.env, admin, GetPermissionsRequest{ID: 999}); !errors.Is(err, ErrNotFound) {
		t.Errorf("onbekende host: %v", err)
	}
}

func TestGetPermissionsProxmoxErrorIsUnreachable(t *testing.T) {
	s := newScene(t)
	s.perms.Err = errors.New("dial tcp: refused")
	if _, err := GetPermissions(s.ctx, s.env, admin, GetPermissionsRequest{ID: s.hostID}); !errors.Is(err, ErrHostUnreachable) {
		t.Errorf("err %v", err)
	}
}

func TestFixWithKeyAppendsPrivilegesChecksAgainAndResumes(t *testing.T) {
	s := newScene(t, missingTemplate(), completeInfo())
	st, err := FixPermissions(s.ctx, s.env, admin, FixPermissionsRequest{ID: s.hostID, Body: FixInput{Sleutel: sshKey}})
	if err != nil || !st.Compleet {
		t.Fatalf("status %+v err %v", st, err)
	}
	want := "pveum role modify FosyxCore --privs VM.Audit,Datastore.Audit,Datastore.AllocateTemplate"
	if len(s.ssh.Cmds) != 1 || s.ssh.Cmds[0] != want {
		t.Errorf("commando %v, wil %q", s.ssh.Cmds, want)
	}
	if s.ssh.Targets[0].Addr != "pve1:22" || s.ssh.Targets[0].User != "root" || s.ssh.Targets[0].Key != sshKey || s.ssh.Targets[0].Password != "" {
		t.Errorf("doel %v", s.ssh.Targets[0])
	}
	if len(s.resumed) != 1 || s.resumed[0] != s.hostID {
		t.Errorf("hervat: %v", s.resumed)
	}
	if s.perms.Calls != 2 {
		t.Errorf("rechten gelezen %d keer, wil 2 (voor en na)", s.perms.Calls)
	}
}

func TestFixWithPasswordUsesPassword(t *testing.T) {
	s := newScene(t, missingTemplate(), completeInfo())
	if _, err := FixPermissions(s.ctx, s.env, admin, FixPermissionsRequest{ID: s.hostID, Body: FixInput{Wachtwoord: sshPassword}}); err != nil {
		t.Fatal(err)
	}
	if got := s.ssh.Targets[0]; got.Password != sshPassword || got.Key != "" {
		t.Errorf("doel %v", got)
	}
}

func TestFixWritesAuditWithoutSecret(t *testing.T) {
	s := newScene(t, missingTemplate(), completeInfo())
	if _, err := FixPermissions(s.ctx, s.env, admin, FixPermissionsRequest{ID: s.hostID, Body: FixInput{Wachtwoord: sshPassword}}); err != nil {
		t.Fatal(err)
	}
	if len(s.audits) != 1 || !strings.Contains(s.audits[0], "FosyxCore") || !strings.Contains(s.audits[0], PrivTemplate) || !strings.HasSuffix(s.audits[0], "|host|1") {
		t.Errorf("audit: %v", s.audits)
	}
	if s.leaks(sshPassword) {
		t.Error("wachtwoord in audit of log")
	}
}

func TestFixInvalidInputNeverConnects(t *testing.T) {
	s := newScene(t, missingTemplate())
	for _, in := range []FixInput{{}, {Sleutel: sshKey, Wachtwoord: sshPassword}} {
		_, err := FixPermissions(s.ctx, s.env, admin, FixPermissionsRequest{ID: s.hostID, Body: in})
		if !errors.Is(err, ErrValidation) {
			t.Errorf("invoer %v: %v", in, err)
		}
	}
	if len(s.ssh.Cmds) != 0 || s.perms.Calls != 0 || len(s.resumed) != 0 {
		t.Errorf("ssh %d, perms %d, hervat %d: niets mocht gebeuren", len(s.ssh.Cmds), s.perms.Calls, len(s.resumed))
	}
}

func TestFixSSHFailureIs502WithoutLeakAndNoResume(t *testing.T) {
	s := newScene(t, missingTemplate())
	s.ssh.Err = errors.New("ssh: unable to authenticate using password " + sshPassword + " and key " + sshKey)
	_, err := FixPermissions(s.ctx, s.env, admin, FixPermissionsRequest{ID: s.hostID, Body: FixInput{Wachtwoord: sshPassword}})
	if !errors.Is(err, ErrSSHFailed) {
		t.Fatalf("err %v", err)
	}
	if strings.Contains(err.Error(), sshPassword) || strings.Contains(err.Error(), "SECRETKEYLINE") {
		t.Error("geheim in foutmelding")
	}
	if s.leaks(sshPassword) || s.leaks("SECRETKEYLINE123456") {
		t.Errorf("geheim in log: %v", s.logs)
	}
	if len(s.resumed) != 0 {
		t.Error("hervat na mislukte SSH")
	}
}

func TestFixStillMissingAfterCheckDoesNotResume(t *testing.T) {
	s := newScene(t, missingTemplate(), missingTemplate())
	st, err := FixPermissions(s.ctx, s.env, admin, FixPermissionsRequest{ID: s.hostID, Body: FixInput{Sleutel: sshKey}})
	if !errors.Is(err, ErrStillMissing) {
		t.Fatalf("err %v", err)
	}
	if st.Compleet || len(s.resumed) != 0 {
		t.Errorf("status %+v, hervat %v", st, s.resumed)
	}
}

func TestFixWhenAlreadyCompleteRunsNoSSH(t *testing.T) {
	s := newScene(t, completeInfo())
	st, err := FixPermissions(s.ctx, s.env, admin, FixPermissionsRequest{ID: s.hostID, Body: FixInput{Wachtwoord: sshPassword}})
	if err != nil || !st.Compleet || len(s.ssh.Cmds) != 0 {
		t.Errorf("status %+v err %v cmds %v", st, err, s.ssh.Cmds)
	}
}

func TestFixWithoutRoleIsNoRoleAndNoSSH(t *testing.T) {
	info := missingTemplate()
	info.Role = ""
	s := newScene(t, info)
	_, err := FixPermissions(s.ctx, s.env, admin, FixPermissionsRequest{ID: s.hostID, Body: FixInput{Wachtwoord: sshPassword}})
	if !errors.Is(err, ErrNoRole) || len(s.ssh.Cmds) != 0 {
		t.Errorf("err %v cmds %v", err, s.ssh.Cmds)
	}
}

func TestFixUnknownHostIsNotFound(t *testing.T) {
	s := newScene(t, missingTemplate())
	_, err := FixPermissions(s.ctx, s.env, admin, FixPermissionsRequest{ID: 42, Body: FixInput{Wachtwoord: sshPassword}})
	if !errors.Is(err, ErrNotFound) || len(s.ssh.Cmds) != 0 {
		t.Errorf("err %v", err)
	}
}
