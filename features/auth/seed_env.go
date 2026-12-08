package auth

import "strings"

// cleanEnvValue haalt witruimte en één paar omringende aanhalingstekens (" of ') van een
// omgevingsvariabele; zo werken waarden uit .env-bestanden of containerconfiguratie ook.
func cleanEnvValue(s string) string {
	s = strings.TrimSpace(s)
	if len(s) >= 2 {
		first, last := s[0], s[len(s)-1]
		if (first == '"' && last == '"') || (first == '\'' && last == '\'') {
			s = strings.TrimSpace(s[1 : len(s)-1])
		}
	}
	return s
}

// cleanPassword verwijdert alleen regeleinden (CR/LF) aan het eind van een wachtwoordvariabele.
func cleanPassword(s string) string {
	return strings.TrimRight(s, "\r\n")
}
