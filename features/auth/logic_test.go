package auth

import (
	"encoding/base64"
	"encoding/hex"
	"testing"
	"time"
)

func TestMain(m *testing.M) {
	PasswordIterations = 1000
	m.Run()
}

func TestValidateLogin(t *testing.T) {
	long := make([]byte, 201)
	for i := range long {
		long[i] = 'a'
	}
	tests := []struct {
		name string
		in   LoginInput
		want []string // velden met een fout
	}{
		{"leeg", LoginInput{}, []string{"password", "username"}},
		{"alleen spaties als naam", LoginInput{Username: "  ", Password: "x"}, []string{"username"}},
		{"wachtwoord ontbreekt", LoginInput{Username: "admin"}, []string{"password"}},
		{"wachtwoord te lang", LoginInput{Username: "admin", Password: string(long)}, []string{"password"}},
		{"geldig", LoginInput{Username: "admin", Password: "geheim"}, nil},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := ValidateLogin(tc.in)
			if got == nil {
				t.Fatal("map mag nooit nil zijn")
			}
			if len(got) != len(tc.want) {
				t.Fatalf("velden: %v, verwacht %v", got, tc.want)
			}
			for _, f := range tc.want {
				if got[f] == "" {
					t.Errorf("uitleg voor %q ontbreekt: %v", f, got)
				}
			}
		})
	}
}

func TestFormatFieldErrors(t *testing.T) {
	got := FormatFieldErrors(map[string]string{"username": "is required", "password": "is required"})
	if got != "password: is required; username: is required" {
		t.Errorf("kreeg %q", got)
	}
	if FormatFieldErrors(map[string]string{}) != "" {
		t.Error("lege map geeft lege tekst")
	}
}

func TestNormalizeUsername(t *testing.T) {
	if NormalizeUsername("  Admin ") != "Admin" {
		t.Error("spaties weg, hoofdletters blijven")
	}
}

func TestIsValidRole(t *testing.T) {
	for role, want := range map[string]bool{"admin": true, "user": true, "Admin": false, "": false, "root": false} {
		if IsValidRole(role) != want {
			t.Errorf("IsValidRole(%q) moet %v zijn", role, want)
		}
	}
}

func TestTokenTTL(t *testing.T) {
	tests := map[string]time.Duration{
		"":     time.Hour,
		"abc":  time.Hour,
		"0":    time.Hour,
		"-5":   time.Hour,
		"60":   time.Minute,
		"3600": time.Hour,
	}
	for raw, want := range tests {
		if got := TokenTTL(raw); got != want {
			t.Errorf("TokenTTL(%q) = %v, verwacht %v", raw, got, want)
		}
	}
}

func TestHashPasswordKnownVector(t *testing.T) {
	// RFC 7914 §11: PBKDF2-HMAC-SHA256("passwd", "salt", c=1); eerste 32 bytes.
	old := PasswordIterations
	PasswordIterations = 1
	defer func() { PasswordIterations = old }()
	key, _ := hex.DecodeString("55ac046e56e3089fec1691c22544b605f94185216dde0465e68b9d57c20dacbc")
	want := "pbkdf2-sha256$1$" + base64.RawStdEncoding.EncodeToString([]byte("salt")) + "$" +
		base64.RawStdEncoding.EncodeToString(key)
	if got := HashPassword("passwd", []byte("salt")); got != want {
		t.Errorf("kreeg %q, verwacht %q", got, want)
	}
}

func TestVerifyPassword(t *testing.T) {
	h := HashPassword("geheim", []byte("zout1234"))
	if h != HashPassword("geheim", []byte("zout1234")) {
		t.Error("zelfde invoer moet dezelfde hash geven")
	}
	if h == HashPassword("geheim", []byte("ander zout")) {
		t.Error("andere salt moet andere hash geven")
	}
	tests := []struct {
		name     string
		password string
		stored   string
		want     bool
	}{
		{"juist", "geheim", h, true},
		{"onjuist", "Geheim", h, false},
		{"leeg opgeslagen", "geheim", "", false},
		{"onbekend formaat", "geheim", "bcrypt$x$y", false},
		{"nul rondes", "geheim", "pbkdf2-sha256$0$c2FsdA$aGFzaA", false},
		{"geen getal", "geheim", "pbkdf2-sha256$abc$c2FsdA$aGFzaA", false},
		{"kapotte base64", "geheim", "pbkdf2-sha256$1000$!!$!!", false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if VerifyPassword(tc.password, tc.stored) != tc.want {
				t.Errorf("verwacht %v", tc.want)
			}
		})
	}
}

func TestParseTestAccounts(t *testing.T) {
	got := ParseTestAccounts(" test-admin:pw1:admin, test-user:pa:ss:user ,fout:x:root,leeg::user,kapot,")
	want := []SeedAccount{
		{"test-admin", "pw1", "admin"},
		{"test-user", "pa:ss", "user"},
	}
	if len(got) != len(want) {
		t.Fatalf("kreeg %v", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("%d: kreeg %v, verwacht %v", i, got[i], want[i])
		}
	}
	if len(ParseTestAccounts("")) != 0 {
		t.Error("leeg geeft geen accounts")
	}
}
