package dbpct

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"fmt"
	"io/fs"
	"net"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"golang.org/x/crypto/ssh"

	"fosyx-platform/features/hosts"
)

// Tijden van de SSH-installatie: IP-wachten en verbindpogingen geven op na 120 s; elke poging na 2 s.
const (
	IPWaitMax      = 120 * time.Second
	IPPollInterval = 2 * time.Second
	SSHDialMax     = 120 * time.Second
	// SSHKeyFile is de bestandsnaam (in DATA_DIR) van de versleutelde privésleutel van Core.
	SSHKeyFile = "core_ssh_ed25519.enc"
)

// SSHIdentity is het ed25519-sleutelpaar van Core. PublicLine is één authorized_keys-regel ("ssh-ed25519 AAAA… fosyx-core").
type SSHIdentity struct {
	Signer     ssh.Signer
	PublicLine string
}

// LoadOrCreateSSHKey leest dir/SSHKeyFile; bestaat het bestand niet, dan maakt het een nieuw ed25519-paar.
// De privésleutel (PKCS#8 PEM) wordt versleuteld opgeslagen met hosts.NewNonce + hosts.EncryptSecret(key, pem, nonce) (de
// hosts-sleutel), bestand 0600, map aanmaken (0700) als nodig; schrijf via tijdelijk bestand + rename. Lezen: hosts.DecryptSecret.
// Lege key: fout. Een bestand dat niet te ontsleutelen of te lezen is geeft een fout ZONDER sleutelmateriaal of bestandsinhoud
// (bv. "SSH-sleutel van Core onleesbaar: controleer HOSTS_TOKEN_KEY"). PublicLine = string(ssh.MarshalAuthorizedKey(pub)) getrimd + " fosyx-core".
// Loggen van de privésleutel is verboden.
func LoadOrCreateSSHKey(dir string, key []byte) (SSHIdentity, error) {
	if len(key) == 0 {
		return SSHIdentity{}, errors.New("SSH-sleutel van Core: encryptiesleutel ontbreekt (HOSTS_TOKEN_KEY)")
	}
	path := filepath.Join(dir, SSHKeyFile)
	var priv ed25519.PrivateKey
	raw, err := os.ReadFile(path)
	switch {
	case err == nil:
		priv, err = sshLoadPrivateKey(key, raw)
		if err != nil {
			return SSHIdentity{}, sshUnreadableErr()
		}
	case errors.Is(err, fs.ErrNotExist):
		_, priv, err = ed25519.GenerateKey(rand.Reader)
		if err != nil {
			return SSHIdentity{}, errors.New("SSH-sleutel van Core: sleutel genereren mislukt")
		}
		if err := sshSavePrivateKey(dir, path, key, priv); err != nil {
			return SSHIdentity{}, err
		}
	default:
		return SSHIdentity{}, sshUnreadableErr()
	}
	signer, err := ssh.NewSignerFromKey(priv)
	if err != nil {
		return SSHIdentity{}, errors.New("SSH-sleutel van Core: signer maken mislukt")
	}
	pub, err := ssh.NewPublicKey(priv.Public().(ed25519.PublicKey))
	if err != nil {
		return SSHIdentity{}, errors.New("SSH-sleutel van Core: publieke sleutel ongeldig")
	}
	line := strings.TrimSpace(string(ssh.MarshalAuthorizedKey(pub))) + " fosyx-core"
	return SSHIdentity{Signer: signer, PublicLine: line}, nil
}

// sshUnreadableErr is de generieke fout voor een onleesbare sleutel (zonder inhoud).
func sshUnreadableErr() error {
	return errors.New("SSH-sleutel van Core onleesbaar: controleer HOSTS_TOKEN_KEY")
}

// sshLoadPrivateKey ontsleutelt raw (hosts-versleuteld PEM) en parseert de ed25519-privésleutel.
func sshLoadPrivateKey(key, raw []byte) (ed25519.PrivateKey, error) {
	plain, err := hosts.DecryptSecret(key, string(raw))
	if err != nil {
		return nil, err
	}
	block, _ := pem.Decode([]byte(plain))
	if block == nil {
		return nil, errors.New("geen pem")
	}
	k, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		return nil, err
	}
	priv, ok := k.(ed25519.PrivateKey)
	if !ok {
		return nil, errors.New("geen ed25519-sleutel")
	}
	return priv, nil
}

// sshSavePrivateKey versleutelt priv als PKCS#8 PEM en schrijft het atomair naar path (0600, map 0700).
func sshSavePrivateKey(dir, path string, key []byte, priv ed25519.PrivateKey) error {
	der, err := x509.MarshalPKCS8PrivateKey(priv)
	if err != nil {
		return errors.New("SSH-sleutel van Core: sleutel coderen mislukt")
	}
	pemBytes := pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der})
	nonce, err := hosts.NewNonce()
	if err != nil {
		return errors.New("SSH-sleutel van Core: nonce mislukt")
	}
	enc, err := hosts.EncryptSecret(key, string(pemBytes), nonce)
	if err != nil {
		return errors.New("SSH-sleutel van Core: versleutelen mislukt; controleer HOSTS_TOKEN_KEY")
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return errors.New("SSH-sleutel van Core: map aanmaken mislukt")
	}
	tmp, err := os.CreateTemp(dir, SSHKeyFile+".*.tmp")
	if err != nil {
		return errors.New("SSH-sleutel van Core: tijdelijk bestand mislukt")
	}
	tmpName := tmp.Name()
	fail := func() error {
		_ = tmp.Close()
		_ = os.Remove(tmpName)
		return errors.New("SSH-sleutel van Core: wegschrijven mislukt")
	}
	if err := tmp.Chmod(0o600); err != nil {
		return fail()
	}
	if _, err := tmp.WriteString(enc); err != nil {
		return fail()
	}
	if err := tmp.Close(); err != nil {
		_ = os.Remove(tmpName)
		return errors.New("SSH-sleutel van Core: wegschrijven mislukt")
	}
	if err := os.Rename(tmpName, path); err != nil {
		_ = os.Remove(tmpName)
		return errors.New("SSH-sleutel van Core: wegschrijven mislukt")
	}
	return nil
}

// SSHRunner voert pct-argv uit via SSH als root in de container (poort Port, standaard "22"). Voldoet aan Runner.
// Resolve geeft het IP van container vmid (wacht erop, zie IPResolver in dbinstall). Sleep nil = time.Sleep.
type SSHRunner struct {
	Signer  ssh.Signer
	Resolve func(ctx context.Context, c hosts.Conn, vmid int) (string, error)
	Port    string
	Sleep   func(time.Duration)

	mu  sync.Mutex
	ips map[int]string
}

// Run vertaalt argv met ParseRemote, vraagt het IP (onthoud het per vmid in ips, onder mu), verbindt met dial en voert
// uit met runRemote. Uitvoer is stdout+stderr, begrensd op maxOutput (<=0: DefaultMaxOutput; gebruik limitBuffer uit exec.go).
// Een niet-nul exitcode van het commando is GEEN fout (zoals SystemRunner); een fout van Resolve of dial wordt teruggegeven.
func (r *SSHRunner) Run(ctx context.Context, c hosts.Conn, argv []string, maxOutput int) ([]byte, int, error) {
	op, err := ParseRemote(argv)
	if err != nil {
		return nil, 0, err
	}
	if maxOutput <= 0 {
		maxOutput = DefaultMaxOutput
	}

	r.mu.Lock()
	ip, ok := r.ips[op.VMID]
	r.mu.Unlock()
	if !ok {
		ip, err = r.Resolve(ctx, c, op.VMID)
		if err != nil {
			return nil, 0, err
		}
		r.mu.Lock()
		if r.ips == nil {
			r.ips = make(map[int]string)
		}
		r.ips[op.VMID] = ip
		r.mu.Unlock()
	}

	client, err := r.dial(ctx, ip)
	if err != nil {
		return nil, 0, err
	}
	defer client.Close()

	lb := &limitBuffer{max: maxOutput + 1}
	code, err := runRemote(ctx, client, op, lb)
	if err != nil {
		return lb.buf.Bytes(), 0, err
	}
	return lb.buf.Bytes(), code, nil
}

// dial verbindt als gebruiker "root" met publickey-authenticatie op ip:Port (ssh.ClientConfig, Timeout 10 s per poging,
// HostKeyCallback ssh.InsecureIgnoreHostKey: de container is zojuist door Core gemaakt). Bij een fout wachten we r.Sleep(IPPollInterval)
// en proberen opnieuw tot in totaal SSHDialMax is gewacht (61 pogingen); stopt eerder bij ctx.Done().
// Daarna: fmt.Errorf("SSH geweigerd: %s: %s", addr, reden) met reden = de laatste fout (ssh-foutteksten bevatten geen sleutelmateriaal).
func (r *SSHRunner) dial(ctx context.Context, ip string) (*ssh.Client, error) {
	port := r.Port
	if port == "" {
		port = "22"
	}
	addr := net.JoinHostPort(ip, port)
	cfg := &ssh.ClientConfig{
		User:            "root",
		Auth:            []ssh.AuthMethod{ssh.PublicKeys(r.Signer)},
		HostKeyCallback: ssh.InsecureIgnoreHostKey(),
		Timeout:         10 * time.Second,
	}
	sleep := r.Sleep
	if sleep == nil {
		sleep = time.Sleep
	}
	attempts := int(SSHDialMax/IPPollInterval) + 1 // 61 pogingen
	var lastErr error
	for i := 0; i < attempts; i++ {
		if err := ctx.Err(); err != nil {
			lastErr = err
			break
		}
		client, err := ssh.Dial("tcp", addr, cfg)
		if err == nil {
			return client, nil
		}
		lastErr = err
		if i < attempts-1 {
			sleep(IPPollInterval)
		}
	}
	return nil, fmt.Errorf("SSH geweigerd: %s: %s", addr, lastErr)
}

// lockedWriter serialiseert schrijfacties van stdout en stderr naar dezelfde bestemming.
type lockedWriter struct {
	mu sync.Mutex
	w  interface{ Write([]byte) (int, error) }
}

func (l *lockedWriter) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.w.Write(p)
}

// runRemote voert op client één sessie uit: op.Command, stdin = bestand op.Src als dat gezet is, stdout en stderr samen naar
// out (een io.Writer). Geeft de exitcode: ssh.ExitError geeft (code, nil); andere fouten (0, err).
// Annuleer bij ctx.Done() door de sessie te sluiten.
func runRemote(ctx context.Context, client *ssh.Client, op RemoteOp, out interface{ Write([]byte) (int, error) }) (int, error) {
	sess, err := client.NewSession()
	if err != nil {
		return 0, err
	}
	defer sess.Close()

	if op.Src != "" {
		f, err := os.Open(op.Src)
		if err != nil {
			return 0, err
		}
		defer f.Close()
		sess.Stdin = f
	}

	w := &lockedWriter{w: out}
	sess.Stdout = w
	sess.Stderr = w

	done := make(chan struct{})
	defer close(done)
	go func() {
		select {
		case <-ctx.Done():
			_ = sess.Close()
		case <-done:
		}
	}()

	err = sess.Run(op.Command)
	if err == nil {
		return 0, nil
	}
	var exitErr *ssh.ExitError
	if errors.As(err, &exitErr) {
		return exitErr.ExitStatus(), nil
	}
	if cerr := ctx.Err(); cerr != nil {
		return 0, cerr
	}
	return 0, err
}
