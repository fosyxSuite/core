package auth

import (
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"
)

// ValidateLogin controleert de invoer en geeft per veld een uitleg ("username", "password").
// username: na NormalizeUsername niet leeg en hooguit 100 tekens; password: niet leeg en hooguit 200 tekens.
// Teksten (Engels): "is required" of "is too long". Geen fouten -> lege (niet-nil) map.
func ValidateLogin(in LoginInput) map[string]string {
	errs := make(map[string]string)
	username := NormalizeUsername(in.Username)
	if username == "" {
		errs["username"] = "is required"
	} else if len(username) > 100 {
		errs["username"] = "is too long"
	}
	if in.Password == "" {
		errs["password"] = "is required"
	} else if len(in.Password) > 200 {
		errs["password"] = "is too long"
	}
	return errs
}

// FormatFieldErrors maakt van de veldfouten één tekst, gesorteerd op veldnaam, gescheiden door "; ",
// bv. "password: is required; username: is required". Lege map -> "".
func FormatFieldErrors(fields map[string]string) string {
	if len(fields) == 0 {
		return ""
	}
	keys := make([]string, 0, len(fields))
	for k := range fields {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var sb strings.Builder
	for i, k := range keys {
		if i > 0 {
			sb.WriteString("; ")
		}
		sb.WriteString(k)
		sb.WriteString(": ")
		sb.WriteString(fields[k])
	}
	return sb.String()
}

// NormalizeUsername verwijdert spaties aan begin en einde. Hoofdletters blijven ongemoeid.
func NormalizeUsername(s string) string {
	return strings.TrimSpace(s)
}

// IsValidRole is true for exactly "admin" and "user".
func IsValidRole(role string) bool {
	return role == RoleAdmin || role == RoleUser
}

// TokenTTL zet raw (aantal seconden als tekst) om in een duur. Leeg, geen geheel getal of <= 0 ->
// DefaultTokenTTLSeconds seconden.
func TokenTTL(raw string) time.Duration {
	if raw == "" {
		return DefaultTokenTTLSeconds * time.Second
	}
	sec, err := strconv.Atoi(raw)
	if err != nil || sec <= 0 {
		return DefaultTokenTTLSeconds * time.Second
	}
	return time.Duration(sec) * time.Second
}

// pbkdf2SHA256 is PBKDF2-HMAC-SHA256 (RFC 8018) met een afgeleide sleutel van dkLen bytes.
func pbkdf2SHA256(password, salt []byte, iterations, dkLen int) []byte {
	var dk []byte
	for block := uint32(1); len(dk) < dkLen; block++ {
		mac := hmac.New(sha256.New, password)
		mac.Write(salt)
		mac.Write([]byte{byte(block >> 24), byte(block >> 16), byte(block >> 8), byte(block)})
		u := mac.Sum(nil)
		f := make([]byte, len(u))
		copy(f, u)
		for i := 1; i < iterations; i++ {
			mac = hmac.New(sha256.New, password)
			mac.Write(u)
			u = mac.Sum(nil)
			for j := range f {
				f[j] ^= u[j]
			}
		}
		dk = append(dk, f...)
	}
	return dk[:dkLen]
}

// HashPassword maakt "pbkdf2-sha256$<iter>$<salt>$<hash>" met PBKDF2-HMAC-SHA256 (RFC 8018, zelf te implementeren met
// crypto/hmac + crypto/sha256; golang.org/x/crypto mag niet). iter = PasswordIterations, afgeleide sleutel 32 bytes,
// salt en hash in base64.RawStdEncoding. Dezelfde invoer (wachtwoord + salt) geeft dezelfde uitvoer.
func HashPassword(password string, salt []byte) string {
	iterations := PasswordIterations
	if iterations <= 0 {
		iterations = 1
	}
	dk := pbkdf2SHA256([]byte(password), salt, iterations, 32)
	return fmt.Sprintf("pbkdf2-sha256$%d$%s$%s", iterations,
		base64.RawStdEncoding.EncodeToString(salt), base64.RawStdEncoding.EncodeToString(dk))
}

// VerifyPassword controleert password tegen stored (formaat van HashPassword, met het aantal rondes uit stored zelf).
// Vergelijk met subtle.ConstantTimeCompare. Kapotte of onbekende opmaak, iter <= 0 -> false (nooit een panic).
func VerifyPassword(password, stored string) bool {
	parts := strings.Split(stored, "$")
	if len(parts) != 4 || parts[0] != "pbkdf2-sha256" {
		return false
	}
	iter, err := strconv.Atoi(parts[1])
	if err != nil || iter <= 0 {
		return false
	}
	salt, err := base64.RawStdEncoding.DecodeString(parts[2])
	if err != nil {
		return false
	}
	want, err := base64.RawStdEncoding.DecodeString(parts[3])
	if err != nil || len(want) == 0 {
		return false
	}
	got := pbkdf2SHA256([]byte(password), salt, iter, len(want))
	return subtle.ConstantTimeCompare(got, want) == 1
}

// ParseTestAccounts leest "naam:wachtwoord:rol,naam:wachtwoord:rol". Het eerste deel is de naam, het laatste de rol,
// alles ertussen (mag ':' bevatten) het wachtwoord. Spaties rond een item worden genegeerd. Items met lege naam of
// wachtwoord, te weinig delen of een rol die niet IsValidRole is, worden overgeslagen.
func ParseTestAccounts(raw string) []SeedAccount {
	var res []SeedAccount
	if raw == "" {
		return res
	}
	for _, item := range strings.Split(raw, ",") {
		item = strings.TrimSpace(item)
		if item == "" {
			continue
		}
		parts := strings.Split(item, ":")
		if len(parts) < 3 {
			continue
		}
		name := strings.TrimSpace(parts[0])
		role := strings.TrimSpace(parts[len(parts)-1])
		if name == "" || !IsValidRole(role) {
			continue
		}
		password := strings.Join(parts[1:len(parts)-1], ":")
		if strings.TrimSpace(password) == "" {
			continue
		}
		res = append(res, SeedAccount{Username: name, Password: password, Role: role})
	}
	return res
}
