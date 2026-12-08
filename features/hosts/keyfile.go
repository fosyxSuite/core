package hosts

import (
	"crypto/rand"
	"encoding/hex"
	"log"
	"os"
	"path/filepath"
	"strings"
)

// KeyFileName is de naam van het bewaarde sleutelbestand in DATA_DIR.
const KeyFileName = "hosts_token.key"

// ResolveKey bepaalt de AES-256-sleutel voor host-tokens. Volgorde:
// (1) getenv(KeyEnv) niet leeg (na trim): ParseKey; geldig => die sleutel (geen bestand lezen of maken); ongeldig =>
// log een waarschuwing en return nil (ook dan geen bestand).
// (2) Anders: dataDir leeg => log een waarschuwing en return nil.
// (3) Bestaat dataDir/KeyFileName en is de inhoud (hex, getrimd) 32 bytes: die sleutel hergebruiken.
// (4) Anders: maak met crypto/rand 32 bytes, maak dataDir aan (os.MkdirAll 0700), schrijf ze hex-gecodeerd naar
// dataDir/KeyFileName met rechten 0600 (os.WriteFile; daarna os.Chmod 0600) en return de sleutel. Lukt schrijven niet:
// waarschuwing loggen en nil teruggeven. De sleutel zelf wordt nooit gelogd.
func ResolveKey(getenv func(string) string, dataDir string) []byte {
	if raw := strings.TrimSpace(getenv(KeyEnv)); raw != "" {
		key, err := ParseKey(raw)
		if err != nil {
			log.Printf("waarschuwing: %s is ongeldig; geen sleutel beschikbaar", KeyEnv)
			return nil
		}
		return key
	}
	if dataDir == "" {
		log.Printf("waarschuwing: DATA_DIR ontbreekt; geen sleutel beschikbaar voor hosts")
		return nil
	}
	path := filepath.Join(dataDir, KeyFileName)
	if b, err := os.ReadFile(path); err == nil {
		if k, err := hex.DecodeString(strings.TrimSpace(string(b))); err == nil && len(k) == 32 {
			return k
		}
	}
	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		log.Printf("waarschuwing: sleutel maken mislukt: %v", err)
		return nil
	}
	if err := os.MkdirAll(dataDir, 0o700); err != nil {
		log.Printf("waarschuwing: map voor sleutel aanmaken mislukt: %v", err)
		return nil
	}
	if err := os.WriteFile(path, []byte(hex.EncodeToString(key)), 0o600); err != nil {
		log.Printf("waarschuwing: sleutelbestand schrijven mislukt: %v", err)
		return nil
	}
	if err := os.Chmod(path, 0o600); err != nil {
		log.Printf("waarschuwing: rechten sleutelbestand zetten mislukt: %v", err)
		return nil
	}
	return key
}
