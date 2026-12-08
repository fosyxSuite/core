package dbpct

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"errors"
	"io"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"golang.org/x/crypto/ssh"

	"fosyx-platform/features/hosts"
)

func newSigner(t *testing.T) ssh.Signer {
	t.Helper()
	_, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	s, err := ssh.NewSignerFromKey(priv)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// startSSH is een nep-SSH-server: alleen publickey van `authorized`, gebruiker root; h krijgt commando en stdin.
func startSSH(t *testing.T, authorized ssh.PublicKey, h func(cmd string, stdin []byte) (string, int)) string {
	t.Helper()
	cfg := &ssh.ServerConfig{PublicKeyCallback: func(c ssh.ConnMetadata, k ssh.PublicKey) (*ssh.Permissions, error) {
		if c.User() == "root" && bytes.Equal(k.Marshal(), authorized.Marshal()) {
			return nil, nil
		}
		return nil, errors.New("denied")
	}}
	cfg.AddHostKey(newSigner(t))
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ln.Close() })
	go func() {
		for {
			nc, err := ln.Accept()
			if err != nil {
				return
			}
			go serveConn(nc, cfg, h)
		}
	}()
	return strconv.Itoa(ln.Addr().(*net.TCPAddr).Port)
}

func serveConn(nc net.Conn, cfg *ssh.ServerConfig, h func(string, []byte) (string, int)) {
	_, chans, reqs, err := ssh.NewServerConn(nc, cfg)
	if err != nil {
		return
	}
	go ssh.DiscardRequests(reqs)
	for nch := range chans {
		if nch.ChannelType() != "session" {
			_ = nch.Reject(ssh.UnknownChannelType, "no")
			continue
		}
		ch, creqs, _ := nch.Accept()
		go func() {
			for req := range creqs {
				if req.Type != "exec" {
					_ = req.Reply(false, nil)
					continue
				}
				var p struct{ Command string }
				_ = ssh.Unmarshal(req.Payload, &p)
				_ = req.Reply(true, nil)
				in, _ := io.ReadAll(ch)
				out, code := h(p.Command, in)
				_, _ = io.WriteString(ch, out)
				_, _ = ch.SendRequest("exit-status", false, ssh.Marshal(struct{ Status uint32 }{uint32(code)}))
				_ = ch.Close()
				return
			}
		}()
	}
}

func runnerFor(signer ssh.Signer, port string, slept *time.Duration) *SSHRunner {
	return &SSHRunner{
		Signer: signer, Port: port,
		Resolve: func(context.Context, hosts.Conn, int) (string, error) { return "127.0.0.1", nil },
		Sleep:   func(d time.Duration) { *slept += d },
	}
}

func TestSSHRunnerExecReturnsOutputAndExitCodeIsNoError(t *testing.T) {
	signer := newSigner(t)
	port := startSSH(t, signer.PublicKey(), func(cmd string, _ []byte) (string, int) { return "ran: " + cmd, 3 })
	var slept time.Duration
	out, code, err := runnerFor(signer, port, &slept).Run(context.Background(), hosts.Conn{}, []string{"exec", "101", "--", "cat", "/etc/hostname"}, 1024)
	if err != nil || code != 3 || string(out) != "ran: cat /etc/hostname" {
		t.Fatalf("out=%q code=%d err=%v", out, code, err)
	}
}

func TestSSHRunnerOutputIsLimited(t *testing.T) {
	signer := newSigner(t)
	port := startSSH(t, signer.PublicKey(), func(string, []byte) (string, int) { return strings.Repeat("x", 500), 0 })
	var slept time.Duration
	out, _, err := runnerFor(signer, port, &slept).Run(context.Background(), hosts.Conn{}, []string{"exec", "101", "--", "cat"}, 10)
	if err != nil || len(out) > 11 {
		t.Fatalf("len=%d err=%v", len(out), err)
	}
}

func TestSSHRunnerPushSendsFileAsStdin(t *testing.T) {
	signer := newSigner(t)
	var gotCmd string
	var gotIn []byte
	port := startSSH(t, signer.PublicKey(), func(cmd string, in []byte) (string, int) { gotCmd, gotIn = cmd, in; return "", 0 })
	src := filepath.Join(t.TempDir(), "a.txt")
	if err := os.WriteFile(src, []byte("inhoud"), 0o600); err != nil {
		t.Fatal(err)
	}
	var slept time.Duration
	_, code, err := runnerFor(signer, port, &slept).Run(context.Background(), hosts.Conn{}, []string{"push", "101", src, "/root/a.txt", "--perms", "600"}, 0)
	if err != nil || code != 0 || gotCmd != "cat > /root/a.txt && chmod 600 /root/a.txt" || string(gotIn) != "inhoud" {
		t.Fatalf("cmd=%q in=%q code=%d err=%v", gotCmd, gotIn, code, err)
	}
}

func TestSSHRunnerRefusedGivesUpAfter120sWithAddressAndReason(t *testing.T) {
	ln, _ := net.Listen("tcp", "127.0.0.1:0")
	port := strconv.Itoa(ln.Addr().(*net.TCPAddr).Port)
	ln.Close()
	var slept time.Duration
	_, _, err := runnerFor(newSigner(t), port, &slept).Run(context.Background(), hosts.Conn{}, []string{"exec", "101", "--", "cat"}, 0)
	if err == nil || !strings.Contains(err.Error(), "SSH geweigerd") || !strings.Contains(err.Error(), "127.0.0.1:"+port) {
		t.Fatalf("err=%v", err)
	}
	if slept != SSHDialMax {
		t.Fatalf("slept=%v", slept)
	}
}

func TestSSHRunnerWrongKeyIsRefusedWithoutKeyMaterial(t *testing.T) {
	port := startSSH(t, newSigner(t).PublicKey(), func(string, []byte) (string, int) { return "", 0 })
	var slept time.Duration
	_, _, err := runnerFor(newSigner(t), port, &slept).Run(context.Background(), hosts.Conn{}, []string{"exec", "101", "--", "cat"}, 0)
	if err == nil || !strings.Contains(err.Error(), "SSH geweigerd") || strings.Contains(err.Error(), "PRIVATE") {
		t.Fatalf("err=%v", err)
	}
}

func TestSSHRunnerNoIPFailsWithResolveMessage(t *testing.T) {
	r := &SSHRunner{Signer: newSigner(t), Resolve: func(context.Context, hosts.Conn, int) (string, error) {
		return "", errors.New("geen IP-adres na 120 s")
	}}
	_, _, err := r.Run(context.Background(), hosts.Conn{}, []string{"exec", "101", "--", "cat"}, 0)
	if err == nil || !strings.Contains(err.Error(), "geen IP-adres na 120 s") {
		t.Fatalf("err=%v", err)
	}
}

func TestSSHKeyIsStoredEncryptedAndReloads(t *testing.T) {
	dir := t.TempDir()
	key := bytes.Repeat([]byte{7}, 32)
	a, err := LoadOrCreateSSHKey(dir, key)
	if err != nil || !strings.HasPrefix(a.PublicLine, "ssh-ed25519 ") {
		t.Fatalf("%+v %v", a, err)
	}
	raw, err := os.ReadFile(filepath.Join(dir, SSHKeyFile))
	if err != nil || strings.Contains(string(raw), "PRIVATE") || len(raw) == 0 {
		t.Fatalf("bestand niet versleuteld: %v", err)
	}
	if st, _ := os.Stat(filepath.Join(dir, SSHKeyFile)); st.Mode().Perm() != 0o600 {
		t.Fatalf("rechten %v", st.Mode())
	}
	b, err := LoadOrCreateSSHKey(dir, key)
	if err != nil || b.PublicLine != a.PublicLine {
		t.Fatalf("andere sleutel na herladen: %v", err)
	}
}

func TestSSHKeyWrongHostsKeyFailsWithoutMaterial(t *testing.T) {
	dir := t.TempDir()
	if _, err := LoadOrCreateSSHKey(dir, bytes.Repeat([]byte{7}, 32)); err != nil {
		t.Fatal(err)
	}
	_, err := LoadOrCreateSSHKey(dir, bytes.Repeat([]byte{8}, 32))
	raw, _ := os.ReadFile(filepath.Join(dir, SSHKeyFile))
	if err == nil || strings.Contains(err.Error(), string(raw)) || strings.Contains(err.Error(), "PRIVATE") {
		t.Fatalf("err=%v", err)
	}
	if _, err := LoadOrCreateSSHKey(t.TempDir(), nil); err == nil {
		t.Fatal("lege sleutel moet falen")
	}
}
