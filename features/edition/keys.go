package edition

import (
	"crypto/ed25519"
	"io"
	"os"
	"strings"

	"fosyx-platform/features/license"
)

// isTestMode meldt of de omgeving de testmodus vraagt (TEST_MODE=1|true of APP_ENV=test).
func isTestMode(getenv func(string) string) bool {
	v := strings.ToLower(strings.TrimSpace(getenv("TEST_MODE")))
	a := strings.ToLower(strings.TrimSpace(getenv("APP_ENV")))
	return v == "1" || v == "true" || a == "test"
}

// resolveKeys bepaalt de publieke sleutel waarmee sleutels gecontroleerd worden. Volgorde:
// (1) pubEnv gezet: alleen die (PEM of base64, ongeldig = fout zonder terugval). (2) builtin gezet: die.
// (3) privEnv gezet: de publieke sleutel die bij die privésleutel hoort (pad of PEM, via license.LoadPrivateKey).
// (4) testMode: een tijdelijk sleutelpaar uit rnd; genPEM is dan de privésleutel in PEM (de aanroeper zet hem in
// LICENSE_PRIVATE_KEY, zodat uitgeven en activeren samenwerken). (5) anders een fout (editie blijft CE, 503 bij activeren).
func resolveKeys(pubEnv, builtin, privEnv string, testMode bool, rnd io.Reader,
	readFile func(string) ([]byte, error)) (pub ed25519.PublicKey, genPEM string, err error) {
	if value := strings.TrimSpace(pubEnv); value != "" {
		// Lees ook de publieke PEM-sleutel die het licentiepakket schrijft, met behoud van base64-invoer.
		pub, err = license.ParsePublicKeyPEM([]byte(value))
		return pub, "", err
	}
	pub, err = license.ResolvePublicKey("", builtin)
	if err == nil {
		return pub, "", nil
	}
	if strings.TrimSpace(privEnv) != "" {
		priv, perr := license.LoadPrivateKey(privEnv, readFile)
		if perr != nil {
			return nil, "", perr
		}
		return priv.Public().(ed25519.PublicKey), "", nil
	}
	if !testMode {
		return nil, "", err
	}
	pub2, priv, gerr := ed25519.GenerateKey(rnd)
	if gerr != nil {
		return nil, "", gerr
	}
	pem, merr := license.MarshalPrivateKeyPEM(priv)
	if merr != nil {
		return nil, "", merr
	}
	return pub2, string(pem), nil
}

// osReadFile is de bestandslezer voor resolveKeys in de echte app.
var osReadFile = os.ReadFile
