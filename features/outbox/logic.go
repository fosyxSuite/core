package outbox

import (
	"fmt"
	"time"
)

// NewUUIDv7 bouwt een UUIDv7 (RFC 9562) als tekst van 36 tekens, volledig deterministisch.
// ms = unix-milliseconden (48 bits, big-endian in bytes 0..5). rnd levert de willekeur:
// byte6 = 0x70 | (rnd[0] & 0x0f); byte7 = rnd[1]; byte8 = (rnd[2] & 0x3f) | 0x80; bytes 9..15 = rnd[3..9].
// Uitvoer in kleine hex met streepjes 8-4-4-4-12.
// Voorbeeld: ms=0x017F22E279B0, rnd={0x0C,0xC3,0x18,0xC4,0xDC,0x0C,0x0C,0x07,0x39,0x8F}
// geeft "017f22e2-79b0-7cc3-98c4-dc0c0c07398f".
func NewUUIDv7(ms int64, rnd [10]byte) string {
	var b [16]byte
	msUint := uint64(ms)
	for i := 0; i < 6; i++ {
		shift := uint(40 - 8*i)
		b[i] = byte(msUint >> shift)
	}
	b[6] = 0x70 | (rnd[0] & 0x0f)
	b[7] = rnd[1]
	b[8] = (rnd[2] & 0x3f) | 0x80
	b[9] = rnd[3]
	b[10] = rnd[4]
	b[11] = rnd[5]
	b[12] = rnd[6]
	b[13] = rnd[7]
	b[14] = rnd[8]
	b[15] = rnd[9]
	return fmt.Sprintf("%02x%02x%02x%02x-%02x%02x-%02x%02x-%02x%02x-%02x%02x%02x%02x%02x%02x",
		b[0], b[1], b[2], b[3],
		b[4], b[5],
		b[6], b[7],
		b[8], b[9],
		b[10], b[11], b[12], b[13], b[14], b[15])
}

// IsUUIDv7 geeft true als s precies 36 tekens is met streepjes op positie 8, 13, 18 en 23, alleen hex
// (hoofd- of kleine letters) elders, versie-teken (positie 14) '7' en variant-teken (positie 19) een van 8, 9, a, b
// (ook hoofdletters).
func IsUUIDv7(s string) bool {
	if len(s) != 36 {
		return false
	}
	if s[8] != '-' || s[13] != '-' || s[18] != '-' || s[23] != '-' {
		return false
	}
	if s[14] != '7' {
		return false
	}
	v := s[19]
	if !(v == '8' || v == '9' || v == 'a' || v == 'b' || v == 'A' || v == 'B') {
		return false
	}
	for i, c := range s {
		if i == 8 || i == 13 || i == 18 || i == 23 {
			continue
		}
		if !isHexDigit(c) {
			return false
		}
	}
	return true
}

func isHexDigit(c rune) bool {
	return (c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')
}

// QueueKey is de unieke sleutel van een item: tenant + "/" + id. Zo kunnen twee tenants nooit botsen.
func QueueKey(tenant, id string) string {
	return tenant + "/" + id
}

// Backoff is de wachttijd na mislukte poging nummer attempt (1 = eerste mislukking):
// cfg.BaseDelay * 2^(attempt-1), nooit meer dan cfg.MaxDelay. attempt <= 0 geeft 0.
// Pas op voor overloop bij grote attempt (bv. 70): geef dan cfg.MaxDelay.
func Backoff(attempt int, cfg Config) time.Duration {
	if attempt <= 0 {
		return 0
	}
	d := cfg.BaseDelay
	if d <= 0 {
		return 0
	}
	// If the base delay already exceeds or equals the maximum delay, cap it.
	if d >= cfg.MaxDelay {
		return cfg.MaxDelay
	}
	// Double the delay until we reach the attempt count or hit the maximum delay.
	for i := 1; i < attempt; i++ {
		// If doubling would exceed MaxDelay, return MaxDelay.
		if d > cfg.MaxDelay/2 {
			return cfg.MaxDelay
		}
		d *= 2
	}
	if d > cfg.MaxDelay {
		return cfg.MaxDelay
	}
	return d
}

// IsDue is true als it.Status pending is en it.NextAt niet na now ligt.
func IsDue(it Item, now time.Time) bool {
	if it.Status != StatusPending {
		return false
	}
	return !it.NextAt.After(now)
}

// NextState geeft het item na één publicatiepoging op tijdstip now.
// failed=false: Status sent, Attempts+1. failed=true: Attempts+1; is Attempts >= cfg.MaxAttempts dan Status dead,
// anders Status pending en NextAt = now + Backoff(Attempts, cfg). Andere velden blijven gelijk.
func NextState(it Item, failed bool, now time.Time, cfg Config) Item {
	it.Attempts++
	if !failed {
		it.Status = StatusSent
		return it
	}
	if it.Attempts >= cfg.MaxAttempts {
		it.Status = StatusDead
		return it
	}
	it.Status = StatusPending
	it.NextAt = now.Add(Backoff(it.Attempts, cfg))
	return it
}

// ValidateAdd controleert invoer van Writer.Add. Geeft veldnaam -> melding (leeg = geldig):
// "tenant" leeg, "topic" leeg, "payload" langer dan MaxPayload bytes.
func ValidateAdd(tenant, topic string, payload []byte) map[string]string {
	f := make(map[string]string)
	if tenant == "" {
		f["tenant"] = "tenant is required"
	}
	if topic == "" {
		f["topic"] = "topic is required"
	}
	if len(payload) > MaxPayload {
		f["payload"] = "payload too large"
	}
	return f
}
