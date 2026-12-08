package edition

import (
	"bytes"
	"crypto/ed25519"
	"encoding/base64"
	"errors"
	"testing"

	"fosyx-platform/features/license"
)

func seedReader() *bytes.Reader { return bytes.NewReader(bytes.Repeat([]byte{7}, 64)) }

func noFile(string) ([]byte, error) { return nil, errors.New("geen bestand") }

func testPair() (ed25519.PublicKey, string) {
	pub, priv, _ := ed25519.GenerateKey(bytes.NewReader(bytes.Repeat([]byte{3}, 64)))
	pem, _ := license.MarshalPrivateKeyPEM(priv)
	return pub, string(pem)
}

func TestResolveKeysEnvPublicKeyWins(t *testing.T) {
	pub, pem := testPair()
	enc := base64.StdEncoding.EncodeToString(pub)
	got, gen, err := resolveKeys(enc, "", pem, true, seedReader(), noFile)
	if err != nil || gen != "" || !bytes.Equal(got, pub) {
		t.Fatalf("got %v %q %v", got, gen, err)
	}
}

func TestResolveKeysInvalidEnvDoesNotFallBack(t *testing.T) {
	_, pem := testPair()
	if _, _, err := resolveKeys("rommel", "", pem, true, seedReader(), noFile); err == nil {
		t.Fatal("ongeldige LICENSE_PUBLIC_KEY moet een fout geven")
	}
}

func TestResolveKeysDerivesPublicFromPrivate(t *testing.T) {
	pub, pem := testPair()
	got, gen, err := resolveKeys("", "", pem, false, seedReader(), noFile)
	if err != nil || gen != "" || !bytes.Equal(got, pub) {
		t.Fatalf("got %v %q %v", got, gen, err)
	}
}

func TestResolveKeysTestModeGeneratesPairThatVerifies(t *testing.T) {
	pub, gen, err := resolveKeys("", "", "", true, seedReader(), noFile)
	if err != nil || gen == "" || len(pub) != ed25519.PublicKeySize {
		t.Fatalf("got %v %q %v", pub, gen, err)
	}
	priv, err := license.LoadPrivateKey(gen, noFile)
	if err != nil || !bytes.Equal(priv.Public().(ed25519.PublicKey), pub) {
		t.Fatalf("gegenereerde privésleutel hoort niet bij pub: %v", err)
	}
}

func TestResolveKeysOutsideTestModeWithoutKeysIsError(t *testing.T) {
	pub, gen, err := resolveKeys("", "", "", false, seedReader(), noFile)
	if err == nil || pub != nil || gen != "" {
		t.Fatalf("verwacht fout, kreeg %v %q %v", pub, gen, err)
	}
}

func TestIsTestMode(t *testing.T) {
	env := func(m map[string]string) func(string) string { return func(k string) string { return m[k] } }
	cases := []struct {
		m    map[string]string
		want bool
	}{
		{map[string]string{}, false},
		{map[string]string{"TEST_MODE": "1"}, true},
		{map[string]string{"TEST_MODE": " TRUE "}, true},
		{map[string]string{"APP_ENV": "test"}, true},
		{map[string]string{"APP_ENV": "prod"}, false},
	}
	for _, c := range cases {
		if got := isTestMode(env(c.m)); got != c.want {
			t.Errorf("%v: got %v", c.m, got)
		}
	}
}
