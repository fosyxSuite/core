package hosts

import (
	"bytes"
	"strings"
	"testing"
	"time"
)

var (
	t0      = time.Date(2026, 12, 7, 10, 0, 0, 0, time.UTC)
	testKey = bytes.Repeat([]byte{7}, 32)
	nonce12 = bytes.Repeat([]byte{3}, 12)
)

const secret = "S3CR3T-TOKEN-WAARDE"

func goodInput() HostInput {
	return HostInput{Naam: "pve1", Adres: "pve.local", TokenID: "root@pam!core", TokenSecret: secret}
}

func TestValidateHostInput(t *testing.T) {
	if got := ValidateHostInput(goodInput()); got == nil || len(got) != 0 {
		t.Fatalf("geldig: %v", got)
	}
	got := ValidateHostInput(HostInput{})
	for _, f := range []string{"naam", "adres", "token_id", "token_secret"} {
		if !strings.Contains(got[f], "verplicht") {
			t.Errorf("%s: %q", f, got[f])
		}
	}
	in := goodInput()
	in.Adres = "pve local"
	got = ValidateHostInput(in)
	if len(got) != 1 || !strings.Contains(got["adres"], "ongeldig") {
		t.Fatalf("%v", got)
	}
	in = goodInput()
	in.Adres = "ftp://pve.local"
	if got = ValidateHostInput(in); got["adres"] == "" {
		t.Fatalf("ftp moet ongeldig zijn: %v", got)
	}
	in = goodInput()
	in.Naam = strings.Repeat("a", 101)
	if got = ValidateHostInput(in); got["naam"] == "" {
		t.Fatalf("te lange naam: %v", got)
	}
	in = goodInput()
	in.TokenID = "   "
	if got = ValidateHostInput(in); got["token_id"] == "" {
		t.Fatalf("spaties: %v", got)
	}
	for _, v := range ValidateHostInput(HostInput{Naam: " ", Adres: "x y", TokenSecret: secret}) {
		if strings.Contains(v, "; ") || strings.Contains(v, secret) {
			t.Fatalf("melding %q", v)
		}
	}
}

func TestNormalizeAddress(t *testing.T) {
	cases := map[string]string{
		"pve.local":               "https://pve.local:8006",
		"  PVE.local  ":           "https://pve.local:8006",
		"http://127.0.0.1:5000/":  "http://127.0.0.1:5000",
		"https://pve.local:8007":  "https://pve.local:8007",
		"https://pve.local":       "https://pve.local:8006",
		"":                        "",
		"10.0.0.5:8006/extra/pad": "https://10.0.0.5:8006",
	}
	for in, want := range cases {
		if got := NormalizeAddress(in); got != want {
			t.Errorf("%q: %q, wil %q", in, got, want)
		}
	}
}

func TestParseKey(t *testing.T) {
	hexKey := strings.Repeat("ab", 32)
	if k, err := ParseKey(hexKey); err != nil || len(k) != 32 {
		t.Fatalf("hex: %v %d", err, len(k))
	}
	b64 := "BwcHBwcHBwcHBwcHBwcHBwcHBwcHBwcHBwcHBwcHBwc="
	if k, err := ParseKey(" " + b64 + "\n"); err != nil || !bytes.Equal(k, testKey) {
		t.Fatalf("base64: %v %v", err, k)
	}
	for _, bad := range []string{"", "kort", "QUJD"} {
		_, err := ParseKey(bad)
		if err == nil {
			t.Errorf("%q moet falen", bad)
		} else if bad != "" && strings.Contains(err.Error(), bad) {
			t.Errorf("fout bevat invoer: %v", err)
		}
	}
}

func TestEncryptDecryptRoundTrip(t *testing.T) {
	enc, err := EncryptSecret(testKey, secret, nonce12)
	if err != nil || enc == "" || strings.Contains(enc, secret) {
		t.Fatalf("%q %v", enc, err)
	}
	got, err := DecryptSecret(testKey, enc)
	if err != nil || got != secret {
		t.Fatalf("%q %v", got, err)
	}
	enc2, _ := EncryptSecret(testKey, secret, bytes.Repeat([]byte{4}, 12))
	if enc2 == enc {
		t.Fatal("andere nonce moet ander resultaat geven")
	}
}

func TestEncryptDecryptRejectBadInput(t *testing.T) {
	if _, err := EncryptSecret(testKey[:16], secret, nonce12); err == nil {
		t.Error("16-byte sleutel moet falen")
	}
	if _, err := EncryptSecret(testKey, secret, nonce12[:8]); err == nil {
		t.Error("korte nonce moet falen")
	}
	enc, _ := EncryptSecret(testKey, secret, nonce12)
	if _, err := DecryptSecret(bytes.Repeat([]byte{9}, 32), enc); err == nil {
		t.Error("verkeerde sleutel moet falen")
	}
	if _, err := DecryptSecret(testKey, "%%%"); err == nil {
		t.Error("ongeldige base64 moet falen")
	}
	if _, err := DecryptSecret(testKey, "QUJD"); err == nil {
		t.Error("te korte invoer moet falen")
	}
	tampered := enc[:len(enc)-4] + "AAAA"
	if _, err := DecryptSecret(testKey, tampered); err == nil {
		t.Error("gewijzigde data moet falen")
	}
}

func TestToHostViewHasNoSecretAndTimePointer(t *testing.T) {
	h := Host{ID: 3, Name: "pve1", Address: "https://pve:8006", TokenID: "root@pam!c", TokenSecretEnc: "GEHEIM", Status: "online", LastSeenAt: t0}
	v := ToHostView(h)
	if v.ID != 3 || v.Naam != "pve1" || v.Adres != "https://pve:8006" || v.Status != "online" || v.LaatstGezien == nil || !v.LaatstGezien.Equal(t0) {
		t.Fatalf("%+v", v)
	}
	if v2 := ToHostView(Host{ID: 1}); v2.LaatstGezien != nil {
		t.Fatal("nulltijd geeft nil")
	}
}

func TestApplyLiveAndMarkOfflineKeepLastKnown(t *testing.T) {
	h := ApplyLive(Host{ID: 1, Status: "offline"}, SampleSnapshot(), t0)
	if h.Status != "online" || !h.LastSeenAt.Equal(t0) || h.SnapshotJSON == "" {
		t.Fatalf("%+v", h)
	}
	off := MarkOffline(h)
	if off.Status != "offline" || !off.LastSeenAt.Equal(t0) || off.SnapshotJSON != h.SnapshotJSON {
		t.Fatalf("%+v", off)
	}
	d := ToDetail(off)
	if d.Status != "offline" || d.CPU.Cores != 8 || d.Memory.Total != 16<<30 || len(d.Storage) != 1 || d.Network[0].Name != "vmbr0" || d.LaatstGezien == nil {
		t.Fatalf("%+v", d)
	}
}

func TestApplyLiveNilSlicesBecomeEmptyJSONArrays(t *testing.T) {
	h := ApplyLive(Host{}, Snapshot{}, t0)
	if !strings.Contains(h.SnapshotJSON, `"storage":[]`) || !strings.Contains(h.SnapshotJSON, `"network":[]`) {
		t.Fatal(h.SnapshotJSON)
	}
}

func TestToDetailWithoutSnapshotIsEmptyNotNil(t *testing.T) {
	for _, raw := range []string{"", "{kapot"} {
		d := ToDetail(Host{SnapshotJSON: raw})
		if d.Storage == nil || d.Network == nil || d.CPU.Cores != 0 {
			t.Fatalf("%q: %+v", raw, d)
		}
	}
}

func TestNormalizeContainers(t *testing.T) {
	in := []Container{{ID: 20, Name: "b", Status: "running"}, {ID: 10, Name: "a", Status: "paused"}, {ID: 15, Status: ""}}
	got := NormalizeContainers(in)
	if len(got) != 3 || got[0].ID != 10 || got[1].ID != 15 || got[2].ID != 20 {
		t.Fatalf("%+v", got)
	}
	if got[0].Status != "stopped" || got[1].Status != "stopped" || got[2].Status != "running" {
		t.Fatalf("%+v", got)
	}
	if in[0].ID != 20 {
		t.Fatal("invoer gewijzigd")
	}
	if e := NormalizeContainers(nil); e == nil || len(e) != 0 {
		t.Fatal("nil moet lege lijst worden")
	}
}

func TestSplitError(t *testing.T) {
	code, text, f := SplitError(400, "adres: is ongeldig; naam: is verplicht")
	if code != "validatie_mislukt" || text != "Controleer de gemarkeerde velden." || f["adres"] != "is ongeldig" || f["naam"] != "is verplicht" {
		t.Fatalf("%q %q %v", code, text, f)
	}
	code, text, f = SplitError(422, ErrTokenInvalid.Error())
	if code != "token_ongeldig" || !strings.HasPrefix(text, "Het API-token") || f != nil {
		t.Fatalf("%q %q %v", code, text, f)
	}
	if code, _, _ = SplitError(502, ErrHostUnreachable.Error()); code != "host_onbereikbaar" {
		t.Fatal(code)
	}
	if code, _, _ = SplitError(409, ErrMaxOneHost.Error()); code != "max_een_host" {
		t.Fatal(code)
	}
	code, text, f = SplitError(404, "not found")
	if code != "" || text != "not found" || f != nil {
		t.Fatalf("%q %q %v", code, text, f)
	}
	if code, text, f = SplitError(400, "invalid name"); code != "" || text != "invalid name" || f != nil {
		t.Fatalf("%q %q %v", code, text, f)
	}
}
