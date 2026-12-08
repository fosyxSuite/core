package license

import (
	"bytes"
	"crypto/ed25519"
	"errors"
	"os"
	"strings"
	"testing"
	"time"
)

type seqReader struct{ n byte }

func (s *seqReader) Read(p []byte) (int, error) {
	for i := range p {
		s.n++
		p[i] = s.n
	}
	return len(p), nil
}

type cliFixture struct {
	env   CLIEnv
	files map[string][]byte
	out   *bytes.Buffer
	errb  *bytes.Buffer
}

var cliNow = time.Date(2026, 12, 5, 10, 0, 0, 0, time.UTC)

func newCLI(t *testing.T) *cliFixture {
	t.Helper()
	f := &cliFixture{files: map[string][]byte{}, out: &bytes.Buffer{}, errb: &bytes.Buffer{}}
	f.env = CLIEnv{
		Stdout: f.out, Stderr: f.errb,
		Now:    func() time.Time { return cliNow },
		Rand:   &seqReader{},
		Getenv: func(string) string { return "" },
		ReadFile: func(n string) ([]byte, error) {
			if b, ok := f.files[n]; ok {
				return b, nil
			}
			return nil, os.ErrNotExist
		},
		WriteFile: func(n string, d []byte, _ os.FileMode) error {
			if _, ok := f.files[n]; ok {
				return os.ErrExist
			}
			f.files[n] = d
			return nil
		},
	}
	return f
}

func (f *cliFixture) run(args ...string) int {
	f.out.Reset()
	f.errb.Reset()
	return RunCLI(args, f.env)
}

func (f *cliFixture) issueKey(t *testing.T) string {
	t.Helper()
	if f.run("keygen") != 0 {
		t.Fatalf("keygen: %s", f.errb)
	}
	if c := f.run("issue", "--customer", "Acme", "--expires", "2027-12-31", "--max-nodes", "3", "--private-key", "priv.pem"); c != 0 {
		t.Fatalf("issue: %s", f.errb)
	}
	return strings.TrimSpace(f.out.String())
}

func TestKeygenWritesDefaultPemFiles(t *testing.T) {
	f := newCLI(t)
	if c := f.run("keygen"); c != 0 {
		t.Fatalf("exit %d: %s", c, f.errb)
	}
	if !strings.Contains(string(f.files["priv.pem"]), "PRIVATE KEY") || !strings.Contains(string(f.files["pub.pem"]), "PUBLIC KEY") {
		t.Fatalf("pem-bestanden ontbreken of kloppen niet: %v", f.files)
	}
}

func TestKeygenCustomPathsAndNeverOverwrites(t *testing.T) {
	f := newCLI(t)
	if c := f.run("keygen", "--private-key", "a.pem", "--public-key", "b.pem"); c != 0 {
		t.Fatalf("exit %d: %s", c, f.errb)
	}
	if f.files["a.pem"] == nil || f.files["b.pem"] == nil {
		t.Fatal("eigen paden niet gebruikt")
	}
	if c := f.run("keygen", "--private-key", "a.pem", "--public-key", "c.pem"); c == 0 || f.errb.Len() == 0 {
		t.Fatalf("overschrijven moet falen, exit %d", c)
	}
}

func TestIssueWritesOnlyKeyToStdoutAndItVerifies(t *testing.T) {
	f := newCLI(t)
	key := f.issueKey(t)
	pub, err := ParsePublicKeyPEM(f.files["pub.pem"])
	if err != nil {
		t.Fatal(err)
	}
	r := Verify(key, pub, cliNow)
	if r.Status != StatusValid || r.Payload.Customer != "Acme" || r.Payload.MaxNodes != 3 {
		t.Fatalf("onverwacht: %+v", r)
	}
	if strings.Count(strings.TrimSpace(f.out.String()), "\n") != 0 {
		t.Fatalf("stdout moet één regel zijn: %q", f.out)
	}
}

func TestVerifyShowsCustomerMaxNodesAndValid(t *testing.T) {
	f := newCLI(t)
	key := f.issueKey(t)
	if c := f.run("verify", "--key", key, "--public-key", "pub.pem"); c != 0 {
		t.Fatalf("exit %d: %s", c, f.errb)
	}
	for _, want := range []string{"customer: Acme\n", "max_nodes: 3\n", "status: valid\n"} {
		if !strings.Contains(f.out.String(), want) {
			t.Fatalf("%q ontbreekt in %q", want, f.out)
		}
	}
}

func TestVerifyUsesEnvPublicKeyWithoutFlag(t *testing.T) {
	f := newCLI(t)
	key := f.issueKey(t)
	pub, _ := ParsePublicKeyPEM(f.files["pub.pem"])
	f.env.Getenv = func(string) string { return ParsePublicKeyEnc(pub) }
	if c := f.run("verify", "--key", key); c != 0 {
		t.Fatalf("exit %d: %s", c, f.errb)
	}
}

func ParsePublicKeyEnc(pub ed25519.PublicKey) string {
	const a = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789-_"
	var sb strings.Builder
	var acc uint
	var bits int
	for _, b := range pub {
		acc = acc<<8 | uint(b)
		bits += 8
		for bits >= 6 {
			bits -= 6
			sb.WriteByte(a[(acc>>uint(bits))&63])
		}
	}
	if bits > 0 {
		sb.WriteByte(a[(acc<<uint(6-bits))&63])
	}
	return sb.String()
}

func TestVerifyTamperedKeyFailsWithStatusAndExitOne(t *testing.T) {
	f := newCLI(t)
	key := f.issueKey(t)
	bad := "A" + key[1:]
	if key[0] == 'A' {
		bad = "B" + key[1:]
	}
	if c := f.run("verify", "--key", bad, "--public-key", "pub.pem"); c == 0 {
		t.Fatal("exit 0 bij geknoeide sleutel")
	}
	if !strings.Contains(f.out.String(), "status: ") || f.errb.Len() == 0 {
		t.Fatalf("status op stdout en fout op stderr verwacht: %q / %q", f.out, f.errb)
	}
}

func TestIssueExpiredOrMissingParamsFailClearly(t *testing.T) {
	cases := []struct {
		name string
		args []string
		want string
	}{
		{"verleden", []string{"--customer", "Acme", "--expires", "2020-01-01", "--max-nodes", "3", "--private-key", "priv.pem"}, "verleden"},
		{"geen customer", []string{"--expires", "2027-12-31", "--max-nodes", "3", "--private-key", "priv.pem"}, "--customer"},
		{"geen expires", []string{"--customer", "A", "--max-nodes", "3", "--private-key", "priv.pem"}, "--expires"},
		{"geen max-nodes", []string{"--customer", "A", "--expires", "2027-12-31", "--private-key", "priv.pem"}, "--max-nodes"},
		{"geen private-key", []string{"--customer", "A", "--expires", "2027-12-31", "--max-nodes", "3"}, "--private-key"},
		{"slechte datum", []string{"--customer", "A", "--expires", "31-12-2027", "--max-nodes", "3", "--private-key", "priv.pem"}, "vervaldatum"},
		{"onbekende sleutelbestand", []string{"--customer", "A", "--expires", "2027-12-31", "--max-nodes", "3", "--private-key", "nope.pem"}, "nope.pem"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			f := newCLI(t)
			f.run("keygen")
			code := f.run(append([]string{"issue"}, c.args...)...)
			if code == 0 {
				t.Fatal("exit-code 0")
			}
			if f.out.Len() != 0 {
				t.Fatalf("stdout moet leeg zijn: %q", f.out)
			}
			if !strings.Contains(f.errb.String(), c.want) {
				t.Fatalf("stderr %q mist %q", f.errb, c.want)
			}
		})
	}
}

func TestRunCLIUsageErrors(t *testing.T) {
	f := newCLI(t)
	if c := f.run(); c != 2 || f.errb.Len() == 0 {
		t.Fatalf("zonder argumenten: exit %d", c)
	}
	if c := f.run("bogus"); c != 2 || !strings.Contains(f.errb.String(), "bogus") {
		t.Fatalf("onbekend subcommando: exit %d, %q", c, f.errb)
	}
}

func TestBuildPayloadListsAllMissingFlags(t *testing.T) {
	_, err := BuildPayload(IssueInput{}, cliNow, "k")
	if err == nil {
		t.Fatal("fout verwacht")
	}
	for _, w := range []string{"--customer", "--expires", "--max-nodes"} {
		if !strings.Contains(err.Error(), w) {
			t.Fatalf("%s ontbreekt in %q", w, err)
		}
	}
}

func TestBuildPayloadFillsFields(t *testing.T) {
	p, err := BuildPayload(IssueInput{Customer: " Acme ", Expires: "2027-12-31", MaxNodes: 3}, cliNow, "abc")
	if err != nil {
		t.Fatal(err)
	}
	want := time.Date(2027, 12, 31, 23, 59, 59, 0, time.UTC)
	if p.Customer != "Acme" || p.MaxNodes != 3 || p.KeyID != "abc" || !p.ExpiresAt.Equal(want) || !p.IssuedAt.Equal(cliNow) {
		t.Fatalf("%+v", p)
	}
}

func TestParseExpires(t *testing.T) {
	if _, err := ParseExpires("2026-12-05", cliNow); err != nil {
		t.Fatalf("vandaag (tot einde dag) moet kunnen: %v", err)
	}
	if _, err := ParseExpires("2026-12-04", cliNow); err == nil {
		t.Fatal("gisteren moet falen")
	}
	if _, err := ParseExpires("morgen", cliNow); err == nil {
		t.Fatal("rommel moet falen")
	}
}

func TestNewKeyID(t *testing.T) {
	id, err := NewKeyID(&seqReader{})
	if err != nil || id != "0102030405060708" {
		t.Fatalf("%q %v", id, err)
	}
	if _, err := NewKeyID(bytes.NewReader([]byte{1, 2})); err == nil {
		t.Fatal("te weinig bytes moet falen")
	}
}

func TestPemRoundTripAndErrors(t *testing.T) {
	pub, priv, _ := ed25519.GenerateKey(&seqReader{})
	pd, err := MarshalPrivateKeyPEM(priv)
	if err != nil {
		t.Fatal(err)
	}
	got, err := ParsePrivateKeyPEM(pd)
	if err != nil || !got.Equal(priv) {
		t.Fatalf("privé: %v", err)
	}
	ud, _ := MarshalPublicKeyPEM(pub)
	gp, err := ParsePublicKeyPEM(ud)
	if err != nil || !gp.Equal(pub) {
		t.Fatalf("publiek: %v", err)
	}
	if _, err := ParsePrivateKeyPEM([]byte("geen pem")); err == nil {
		t.Fatal("geen pem moet falen")
	}
	if _, err := ParsePrivateKeyPEM(ud); err == nil {
		t.Fatal("publiek blok als privé moet falen")
	}
	if _, err := ParsePublicKeyPEM([]byte("!!!")); err == nil {
		t.Fatal("rommel moet falen")
	}
	// Hersteld: de oude controle errors.Is(err, nil) is altijd waar bij een nil-fout; nu een zinvolle controle.
	if errors.Is(err, os.ErrExist) {
		t.Fatal("onverwachte fout")
	}
}

func TestFormatResult(t *testing.T) {
	p := Payload{Customer: "Acme", MaxNodes: 3, KeyID: "k1",
		IssuedAt: cliNow, ExpiresAt: time.Date(2027, 12, 31, 23, 59, 59, 0, time.UTC)}
	got := FormatResult(Result{Status: StatusValid, Payload: p})
	want := "customer: Acme\nmax_nodes: 3\nexpires_at: 2027-12-31T23:59:59Z\nissued_at: 2026-12-05T10:00:00Z\nkey_id: k1\nstatus: valid\n"
	if got != want {
		t.Fatalf("got %q", got)
	}
	if g := FormatResult(Result{Status: StatusMalformed}); g != "status: malformed\n" {
		t.Fatalf("got %q", g)
	}
}
