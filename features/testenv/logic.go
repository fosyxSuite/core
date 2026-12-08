// Package testenv leest de testvariabelen voor de Proxmox-acceptatietest.
package testenv

import (
	"errors"
	"fmt"
	"strings"
)

// AppEnvPath is de plek waar de beheerder de geheimen zet.
const AppEnvPath = "/opt/app/app.env"

// ErrNotConfigured: de testomgeving is niet ingericht (geen fout van de code).
var ErrNotConfigured = errors.New("testomgeving niet ingericht")

// Config bevat de drie testwaarden.
type Config struct {
	URL      string
	Admin    string
	Password string
}

// String toont nooit het wachtwoord.
func (c Config) String() string {
	return fmt.Sprintf("Config{URL:%s Admin:%s Password:***}", c.URL, c.Admin)
}

// ParseEnvFile leest KEY=waarde-regels letterlijk: alles na het eerste '='
// is de waarde. Lege regels en regels die met '#' beginnen worden overgeslagen.
// Alleen een afsluitende \r wordt verwijderd.
func ParseEnvFile(data string) map[string]string {
	out := map[string]string{}
	for _, line := range strings.Split(data, "\n") {
		line = strings.TrimSuffix(line, "\r")
		if strings.TrimSpace(line) == "" || strings.HasPrefix(strings.TrimSpace(line), "#") {
			continue
		}
		i := strings.Index(line, "=")
		if i <= 0 {
			continue
		}
		out[strings.TrimSpace(line[:i])] = line[i+1:]
	}
	return out
}

// Load haalt de waarden uit getenv en vult ontbrekende of lege aan uit de
// inhoud van app.env (fileData, mag leeg zijn). Mist er een waarde: ErrNotConfigured.
func Load(getenv func(string) string, fileData string) (Config, error) {
	file := ParseEnvFile(fileData)
	pick := func(key string) string {
		if v := getenv(key); v != "" {
			return v
		}
		return file[key]
	}
	c := Config{
		URL:      pick("TEST_PROXMOX_URL"),
		Admin:    pick("TEST_PROXMOX_ADMIN"),
		Password: pick("TEST_PROXMOX_PASSWORD"),
	}
	if c.URL == "" || c.Admin == "" || c.Password == "" {
		return Config{}, ErrNotConfigured
	}
	return c, nil
}
