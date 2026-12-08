package gateway

import "strings"

// OptionsFromEnv leest ConfigOptions uit omgevingsvariabelen (getenv is os.Getenv in productie):
// FOSYXID_ISSUER -> Issuer, FOSYXID_CLIENT_ID -> ClientID. Spaties worden weggehaald; de rest blijft nul (standaard).
func OptionsFromEnv(getenv func(string) string) ConfigOptions {
	return ConfigOptions{
		Issuer:   strings.TrimSpace(getenv("FOSYXID_ISSUER")),
		ClientID: strings.TrimSpace(getenv("FOSYXID_CLIENT_ID")),
	}
}
