package hostperms

import (
	"context"
	"errors"
	"fmt"
	"net"
	"time"

	"golang.org/x/crypto/ssh"
)

// SSHClient is de echte SSHRunner op basis van golang.org/x/crypto/ssh (BSD-3; voeg toe aan go.mod).
type SSHClient struct{}

// Run verbindt met t.Addr als t.User en voert command uit; geeft gecombineerde stdout+stderr.
//   - t.Key gevuld: ssh.ParsePrivateKey([]byte(t.Key)) en ssh.PublicKeys; t.Password gevuld: ssh.Password.
//     Een sleutel met wachtzin of onleesbare sleutel is een fout ("sleutel onleesbaar", zonder inhoud).
//   - Time-out: de verbindingstijd volgt ctx (ssh.ClientConfig.Timeout = 10 s en sluit de verbinding bij ctx.Done()).
//   - HostKeyCallback: ssh.InsecureIgnoreHostKey() is hier toegestaan (eenmalige beheeractie op een intern netwerk);
//     zet daar een commentaar bij.
//   - Een niet-nul exitcode geeft een fout met de (afgekapte tot 500 tekens) uitvoer van het commando.
//   - Sla sleutel of wachtwoord NERGENS op (geen bestand, geen globale variabele) en neem ze niet op in foutteksten.
func (SSHClient) Run(ctx context.Context, t SSHTarget, command string) (string, error) {
	cfg := &ssh.ClientConfig{
		User: t.User,
		// InsecureIgnoreHostKey is bewust gekozen: dit is een eenmalige beheeractie op een intern netwerk.
		HostKeyCallback: ssh.InsecureIgnoreHostKey(),
		Timeout:         10 * time.Second,
	}
	if t.Key != "" {
		signer, err := ssh.ParsePrivateKey([]byte(t.Key))
		if err != nil {
			// Bewust zonder inhoud van de sleutel in de foutmelding.
			return "", errors.New("sleutel onleesbaar")
		}
		cfg.Auth = append(cfg.Auth, ssh.PublicKeys(signer))
	}
	if t.Password != "" {
		cfg.Auth = append(cfg.Auth, ssh.Password(t.Password))
	}
	if len(cfg.Auth) == 0 {
		return "", errors.New("geen sleutel of wachtwoord opgegeven")
	}

	var d net.Dialer
	d.Timeout = cfg.Timeout
	conn, err := d.DialContext(ctx, "tcp", t.Addr)
	if err != nil {
		return "", fmt.Errorf("verbinden met %s mislukt: %w", t.Addr, err)
	}

	// Sluit de TCP-verbinding zodra ctx afloopt (ook tijdens handshake of commando).
	done := make(chan struct{})
	defer close(done)
	go func() {
		select {
		case <-ctx.Done():
			conn.Close()
		case <-done:
		}
	}()

	sshConn, chans, reqs, err := ssh.NewClientConn(conn, t.Addr, cfg)
	if err != nil {
		conn.Close()
		if ctx.Err() != nil {
			return "", ctx.Err()
		}
		return "", fmt.Errorf("ssh-handshake met %s mislukt: %w", t.Addr, err)
	}
	client := ssh.NewClient(sshConn, chans, reqs)
	defer client.Close()

	session, err := client.NewSession()
	if err != nil {
		if ctx.Err() != nil {
			return "", ctx.Err()
		}
		return "", fmt.Errorf("ssh-sessie openen mislukt: %w", err)
	}
	defer session.Close()

	out, err := session.CombinedOutput(command)
	text := string(out)
	if err != nil {
		if ctx.Err() != nil {
			return text, ctx.Err()
		}
		var exitErr *ssh.ExitError
		if errors.As(err, &exitErr) {
			r := []rune(text)
			if len(r) > 500 {
				text = string(r[:500])
			}
			return text, fmt.Errorf("commando eindigde met exitcode %d: %s", exitErr.ExitStatus(), text)
		}
		return text, fmt.Errorf("commando uitvoeren mislukt: %w", err)
	}
	return text, nil
}

var _ SSHRunner = SSHClient{}
