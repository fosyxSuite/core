package license

import (
	"crypto/ed25519"
	"crypto/x509"
	"encoding/hex"
	"encoding/pem"
	"errors"
	"flag"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"
)

// IssueInput is de ruwe invoer van `issue` (vlaggen zoals getypt).
type IssueInput struct {
	Customer string
	Expires  string // YYYY-MM-DD
	MaxNodes int
}

// MarshalPrivateKeyPEM codeert priv als PEM-blok "PRIVATE KEY" (PKCS#8, x509.MarshalPKCS8PrivateKey).
func MarshalPrivateKeyPEM(priv ed25519.PrivateKey) ([]byte, error) {
	der, err := x509.MarshalPKCS8PrivateKey(priv)
	if err != nil {
		return nil, err
	}
	block := &pem.Block{
		Type:  "PRIVATE KEY",
		Bytes: der,
	}
	return pem.EncodeToMemory(block), nil
}

// ParsePrivateKeyPEM leest een PEM-blok "PRIVATE KEY" (PKCS#8) naar een ed25519.PrivateKey.
// Fout (duidelijke tekst) bij geen PEM, een ander blok-type of een niet-ed25519-sleutel.
func ParsePrivateKeyPEM(data []byte) (ed25519.PrivateKey, error) {
	block, _ := pem.Decode(data)
	if block == nil {
		return nil, errors.New("geen PEM-blok gevonden")
	}
	if block.Type != "PRIVATE KEY" {
		return nil, fmt.Errorf("onverwacht PEM-bloktype: %s, verwacht 'PRIVATE KEY'", block.Type)
	}
	key, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		return nil, fmt.Errorf("fout bij PKCS#8-parsing: %w", err)
	}
	priv, ok := key.(ed25519.PrivateKey)
	if !ok {
		return nil, errors.New("sleutel is geen ed25519.PrivateKey")
	}
	return priv, nil
}

// MarshalPublicKeyPEM codeert pub als PEM-blok "PUBLIC KEY" (PKIX, x509.MarshalPKIXPublicKey).
func MarshalPublicKeyPEM(pub ed25519.PublicKey) ([]byte, error) {
	der, err := x509.MarshalPKIXPublicKey(pub)
	if err != nil {
		return nil, err
	}
	block := &pem.Block{
		Type:  "PUBLIC KEY",
		Bytes: der,
	}
	return pem.EncodeToMemory(block), nil
}

// ParsePublicKeyPEM leest een publieke sleutel uit data. Bevat data een PEM-blok "PUBLIC KEY" (PKIX)
// dan wordt dat gelezen; anders valt het terug op ParsePublicKey(string(data)) (kale base64).
// Fout bij een ander sleuteltype dan ed25519 of een ongeldige inhoud.
func ParsePublicKeyPEM(data []byte) (ed25519.PublicKey, error) {
	if block, _ := pem.Decode(data); block != nil && block.Type == "PUBLIC KEY" {
		pub, err := x509.ParsePKIXPublicKey(block.Bytes)
		if err != nil {
			return nil, err
		}
		switch k := pub.(type) {
		case ed25519.PublicKey:
			return k, nil
		default:
			return nil, fmt.Errorf("public key is not ed25519: %T", k)
		}
	}
	return ParsePublicKey(string(data))
}

// ParseExpires zet "YYYY-MM-DD" om naar 23:59:59 UTC van die dag.
// Fout "ongeldige vervaldatum ..." bij een ander formaat; fout "vervaldatum ... ligt in het verleden"
// als het resultaat niet na now ligt.
func ParseExpires(s string, now time.Time) (time.Time, error) {
	t, err := time.Parse("2006-01-02", s)
	if err != nil {
		return time.Time{}, fmt.Errorf("ongeldige vervaldatum %q", s)
	}
	exp := time.Date(t.Year(), t.Month(), t.Day(), 23, 59, 59, 0, time.UTC)
	if !exp.After(now) {
		return time.Time{}, fmt.Errorf("vervaldatum %q ligt in het verleden", s)
	}
	return exp, nil
}

// NewKeyID leest 8 bytes uit r en geeft ze als 16 hex-tekens. Fout als r te weinig geeft.
func NewKeyID(r io.Reader) (string, error) {
	const want = 8
	buf := make([]byte, want)
	if _, err := io.ReadFull(r, buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf), nil
}

// BuildPayload maakt de Payload voor issue. Controleert eerst of er iets ontbreekt: een lege Customer
// (na trimmen), lege Expires of MaxNodes < 1 geeft een fout die ALLE ontbrekende vlaggen noemt,
// bv. "ontbrekende of ongeldige parameter(s): --customer, --max-nodes". Daarna ParseExpires.
// IssuedAt = now (UTC), ExpiresAt = de geparste datum, KeyID = keyID, Customer getrimd.
func BuildPayload(in IssueInput, now time.Time, keyID string) (Payload, error) {
	var missing []string
	cust := strings.TrimSpace(in.Customer)
	if cust == "" {
		missing = append(missing, "--customer")
	}
	if strings.TrimSpace(in.Expires) == "" {
		missing = append(missing, "--expires")
	}
	if in.MaxNodes < 1 {
		missing = append(missing, "--max-nodes")
	}
	if len(missing) > 0 {
		return Payload{}, fmt.Errorf("ontbrekende of ongeldige parameter(s): %s", strings.Join(missing, ", "))
	}
	exp, err := ParseExpires(in.Expires, now)
	if err != nil {
		return Payload{}, err
	}
	return Payload{
		Customer:  cust,
		IssuedAt:  now,
		ExpiresAt: exp,
		MaxNodes:  in.MaxNodes,
		KeyID:     keyID,
	}, nil
}

// FormatResult maakt de tekst voor `verify`, één regel per veld, in deze volgorde:
// "customer: <x>", "max_nodes: <n>", "expires_at: <RFC3339 UTC>", "issued_at: <RFC3339 UTC>",
// "key_id: <x>", "status: <status>". Bij een Result zonder Payload (invalid_signature, malformed)
// alleen de regel "status: <status>". Elke regel eindigt met een newline.
func FormatResult(r Result) string {
	var sb strings.Builder
	if r.Status == StatusValid || r.Status == StatusExpired {
		sb.WriteString("customer: ")
		sb.WriteString(r.Payload.Customer)
		sb.WriteString("\n")
		sb.WriteString("max_nodes: ")
		sb.WriteString(strconv.Itoa(r.Payload.MaxNodes))
		sb.WriteString("\n")
		sb.WriteString("expires_at: ")
		sb.WriteString(r.Payload.ExpiresAt.UTC().Format(time.RFC3339))
		sb.WriteString("\n")
		sb.WriteString("issued_at: ")
		sb.WriteString(r.Payload.IssuedAt.UTC().Format(time.RFC3339))
		sb.WriteString("\n")
		sb.WriteString("key_id: ")
		sb.WriteString(r.Payload.KeyID)
		sb.WriteString("\n")
	}
	sb.WriteString("status: ")
	sb.WriteString(string(r.Status))
	sb.WriteString("\n")
	return sb.String()
}

// cmdKeygen: vlaggen --private-key (standaard "priv.pem") en --public-key (standaard "pub.pem").
// Schrijft het sleutelpaar via env.WriteFile (nooit overschrijven) en meldt de bestanden op stdout.
func cmdKeygen(args []string, env CLIEnv) error {
	fs := flag.NewFlagSet("keygen", flag.ContinueOnError)
	fs.SetOutput(env.Stderr)

	privPath := fs.String("private-key", "priv.pem", "bestand voor de private key")
	pubPath := fs.String("public-key", "pub.pem", "bestand voor de public key")

	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 0 {
		return fmt.Errorf("onbekende argumenten: %v", fs.Args())
	}

	pub, priv, err := ed25519.GenerateKey(env.Rand)
	if err != nil {
		return err
	}

	privData, err := MarshalPrivateKeyPEM(priv)
	if err != nil {
		return err
	}
	if err := env.WriteFile(*privPath, privData, 0600); err != nil {
		return err
	}

	pubData, err := MarshalPublicKeyPEM(pub)
	if err != nil {
		return err
	}
	if err := env.WriteFile(*pubPath, pubData, 0644); err != nil {
		return err
	}

	fmt.Fprintf(env.Stdout, "private key written to %s\n", *privPath)
	fmt.Fprintf(env.Stdout, "public key written to %s\n", *pubPath)
	return nil
}

// cmdIssue: vlaggen --customer, --expires (YYYY-MM-DD), --max-nodes (int), --private-key (verplicht).
// Schrijft alleen de sleutel + "\n" naar env.Stdout; bij een fout niets op stdout.
// Een onleesbaar sleutelbestand geeft een fout die de bestandsnaam noemt.
func cmdIssue(args []string, env CLIEnv) error {
	fs := flag.NewFlagSet("issue", flag.ContinueOnError)
	fs.SetOutput(env.Stderr)

	var (
		customer = fs.String("customer", "", "klantnaam")
		expires  = fs.String("expires", "", "vervaldatum YYYY-MM-DD")
		maxNodes = fs.Int("max-nodes", 0, "maximum nodes")
		privPath = fs.String("private-key", "", "bestand met private key (verplicht)")
	)

	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 0 {
		return fmt.Errorf("onbekende argumenten: %v", fs.Args())
	}

	if *privPath == "" {
		return fmt.Errorf("ontbrekende parameter: --private-key")
	}

	// Hersteld: leesfout noemt nu het bestandspad.
	privData, err := env.ReadFile(*privPath)
	if err != nil {
		return fmt.Errorf("kan private key %q niet lezen: %w", *privPath, err)
	}
	priv, err := ParsePrivateKeyPEM(privData)
	if err != nil {
		return err
	}

	keyID, err := NewKeyID(env.Rand)
	if err != nil {
		return err
	}

	in := IssueInput{
		Customer: *customer,
		Expires:  *expires,
		MaxNodes: *maxNodes,
	}
	payload, err := BuildPayload(in, env.Now(), keyID)
	if err != nil {
		return err
	}

	signed, err := Sign(priv, payload)
	if err != nil {
		return err
	}

	_, err = fmt.Fprintln(env.Stdout, signed)
	return err
}

// cmdVerify: vlaggen --key (verplicht) en --public-key (bestandspad, optioneel).
// Zonder --public-key: ResolvePublicKey(env.Getenv("FOSYX_LICENSE_PUBLIC_KEY"), BuiltinPublicKey).
// Schrijft FormatResult naar env.Stdout; status niet valid geeft een fout.
func cmdVerify(args []string, env CLIEnv) error {
	fs := flag.NewFlagSet("verify", flag.ContinueOnError)
	fs.SetOutput(env.Stderr)
	var keyStr string
	var pubPath string
	fs.StringVar(&keyStr, "key", "", "licentie sleutel (verplicht)")
	fs.StringVar(&pubPath, "public-key", "", "bestandspad naar publieke sleutel (optioneel)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if keyStr == "" {
		return fmt.Errorf("flag --key is verplicht")
	}
	keyStr = strings.TrimSpace(keyStr)

	var pub ed25519.PublicKey
	var err error
	if pubPath != "" {
		data, err := env.ReadFile(pubPath)
		if err != nil {
			return fmt.Errorf("kan publieke sleutelbestand %q niet lezen: %w", pubPath, err)
		}
		pub, err = ParsePublicKeyPEM(data)
		if err != nil {
			return fmt.Errorf("kan publieke sleutel uit %q niet parsen: %w", pubPath, err)
		}
	} else {
		pub, err = ResolvePublicKey(env.Getenv("FOSYX_LICENSE_PUBLIC_KEY"), BuiltinPublicKey)
		if err != nil {
			return fmt.Errorf("kan publieke sleutel niet bepalen: %w", err)
		}
	}

	res := Verify(keyStr, pub, env.Now())
	fmt.Fprint(env.Stdout, FormatResult(res))
	if res.Status != StatusValid {
		return fmt.Errorf("licentie is niet geldig: %s", res.Status)
	}
	return nil
}
