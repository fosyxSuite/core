package hosts

import (
	"bytes"
	"errors"
	"testing"
)

func TestConnForDecryptsTokenWithoutAdapter(t *testing.T) {
	key := bytes.Repeat([]byte{3}, 32)
	enc, err := EncryptSecret(key, "geheim", bytes.Repeat([]byte{1}, 12))
	if err != nil {
		t.Fatal(err)
	}
	h := Host{Address: "https://pve:8006", TokenID: "root@pam!core", TokenSecretEnc: enc}
	c, err := ConnFor(Runtime{Key: key}, h)
	if err != nil || c.TokenSecret != "geheim" || c.Address != h.Address || c.TokenID != h.TokenID {
		t.Fatalf("%+v %v", c, err)
	}
	if _, err := ConnFor(Runtime{}, h); !errors.Is(err, ErrNoKey) {
		t.Fatalf("zonder sleutel hoort ErrNoKey: %v", err)
	}
}

func TestAuthHeaderFormat(t *testing.T) {
	got := AuthHeader(Conn{TokenID: "root@pam!core", TokenSecret: "S"})
	if got != "PVEAPIToken=root@pam!core=S" {
		t.Fatalf("%q", got)
	}
}
