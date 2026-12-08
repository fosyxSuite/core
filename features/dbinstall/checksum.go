package dbinstall

import (
	"crypto/sha1"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"hash"
	"io"
	"os"
	"strings"
)

// ParseChecksum leest de inhoud van een checksumbestand (<url>.sha). Neem het eerste woord (strings.Fields) en
// lees dat als hex: precies 40 hex-tekens = algo "sha1", precies 64 = "sha256" (hoofdletters toegestaan; een eventuele
// bestandsnaam of witruimte/regeleinde erachter wordt genegeerd). Geef sum in kleine letters. Leeg, andere lengte of
// niet-hex: fout met de tekst "checksum klopt niet" (errors.New of fmt.Errorf; geen hash in de melding).
func ParseChecksum(text string) (algo, sum string, err error) {
	fields := strings.Fields(text)
	if len(fields) == 0 {
		return "", "", errors.New("checksum klopt niet")
	}
	s := fields[0]
	for _, r := range s {
		if !((r >= '0' && r <= '9') || (r >= 'a' && r <= 'f') || (r >= 'A' && r <= 'F')) {
			return "", "", errors.New("checksum klopt niet")
		}
	}
	switch len(s) {
	case 40:
		algo = "sha1"
	case 64:
		algo = "sha256"
	default:
		return "", "", errors.New("checksum klopt niet")
	}
	return algo, strings.ToLower(s), nil
}

// HashFile geeft de hex-hash (kleine letters) van het bestand path met algo "sha1" (crypto/sha1) of "sha256" (crypto/sha256).
// Onbekend algoritme of onleesbaar bestand: fout. Lees streamend (io.Copy), niet het hele bestand in geheugen.
func HashFile(path, algo string) (string, error) {
	var h hash.Hash
	switch algo {
	case "sha1":
		h = sha1.New()
	case "sha256":
		h = sha256.New()
	default:
		return "", fmt.Errorf("onbekend algoritme: %q", algo)
	}
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// VerifyTarball controleert het bestand path tegen de inhoud van het checksumbestand: ParseChecksum, dan HashFile met
// het gevonden algoritme en vergelijk (strings.EqualFold). Klopt het, geef dan de SHA-256 (hex, kleine letters) van het
// bestand terug (HashFile(path, "sha256"); is algo al sha256, hergebruik de som). Bij afwijking of een ongeldig
// checksumbestand: fout met de tekst "checksum klopt niet". Verwijdert het bestand NIET (dat doet de aanroeper).
func VerifyTarball(path, checksumText string) (sha256Hex string, err error) {
	algo, sum, err := ParseChecksum(checksumText)
	if err != nil {
		return "", fmt.Errorf("checksum klopt niet: %w", err)
	}
	got, err := HashFile(path, algo)
	if err != nil {
		return "", err
	}
	if !strings.EqualFold(got, sum) {
		return "", errors.New("checksum klopt niet")
	}
	if algo == "sha256" {
		return strings.ToLower(sum), nil
	}
	return HashFile(path, "sha256")
}

// VersionProblem geeft "" als version exact in supported staat; anders een Nederlandse melding die de versie en alle
// beschikbare versies noemt, bv. `versie "2025.1" bestaat niet; beschikbaar: 2025.1.2.0-b110, 2025.1.0.0-b168`
// (supported leeg: "beschikbaar: geen"). Pure functie.
func VersionProblem(version string, supported []string) string {
	for _, s := range supported {
		if s == version {
			return ""
		}
	}
	beschikbaar := "geen"
	if len(supported) > 0 {
		beschikbaar = strings.Join(supported, ", ")
	}
	return fmt.Sprintf("versie %q bestaat niet; beschikbaar: %s", version, beschikbaar)
}
