package edition

import (
	"time"

	"fosyx-platform/features/license"
)

// Vaste sleutels die ALLEEN in testmodus (TEST_MODE=1|true of APP_ENV=test) werken, zodat een tester de
// activatie kan proberen zonder privésleutel.
const (
	TestKeyValid   = "TEST-VALID-KEY"
	TestKeyExpired = "TEST-EXPIRED-KEY"
)

// TestKeyResult herkent een testsleutel. known=false: geen testsleutel, gebruik de gewone controle.
// TestKeyValid geeft een payload voor klant Acme, 3 nodes, een jaar geldig vanaf now; TestKeyExpired geeft
// InvalidKeyError{Reason: "expired"}.
func TestKeyResult(key string, now time.Time) (p license.Payload, known bool, err error) {
	switch key {
	case TestKeyValid:
		return license.Payload{Customer: "Acme", IssuedAt: now, ExpiresAt: now.AddDate(1, 0, 0),
			MaxNodes: 3, KeyID: "test-valid"}, true, nil
	case TestKeyExpired:
		return license.Payload{}, true, InvalidKeyError{Reason: "expired"}
	}
	return license.Payload{}, false, nil
}
