package hosttoken

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"fosyx-platform/features/hostperms"
)

// NormalizeHostURL maakt van de invoer een volledige URL "https://host:poort" (zonder pad en slash).
//   - leeg (na trim) of alleen spaties: fout "Vul het adres van de Proxmox-host in."
//   - zonder "://": voeg "https://" toe; zonder poort: voeg ":8006" toe (DefaultPort). IPv6 "[::1]" blijft tussen haken.
//   - met protocol en poort (bv. "https://proxmoxhost:8006"): ongewijzigd, behalve een afsluitende "/" die vervalt.
//   - met protocol zonder poort: poort 8006 erbij. Protocol "http://" is toegestaan en blijft http.
//   - een expliciete standaardpoort van het schema (https:443, http:80) valt weg (isDefaultPort).
//   - ongeldig (andere schema's zoals ftp://, spaties in de naam, lege host, poort niet 1..65535, pad of query
//     achter de host): fout "Dit adres is ongeldig. Gebruik bijvoorbeeld https://proxmoxhost:8006."
//
// Hoofdletters in de hostnaam worden kleine letters. Gebruik net/url waar dat helpt.
func NormalizeHostURL(raw string) (string, error) {
	const (
		errEmpty   = "Vul het adres van de Proxmox-host in."
		errInvalid = "Dit adres is ongeldig. Gebruik bijvoorbeeld https://proxmoxhost:8006."
	)

	// allIn meldt of elk teken van s in set voorkomt.
	allIn := func(s, set string) bool {
		for _, r := range s {
			if !strings.ContainsRune(set, r) {
				return false
			}
		}
		return true
	}

	s := strings.ToLower(strings.TrimSpace(raw))
	if s == "" {
		return "", errors.New(errEmpty)
	}

	scheme := "https"
	if i := strings.Index(s, "://"); i >= 0 {
		scheme = s[:i]
		s = s[i+len("://"):]
		if scheme != "https" && scheme != "http" {
			return "", errors.New(errInvalid)
		}
	}

	s = strings.TrimSuffix(s, "/")
	if s == "" || strings.ContainsAny(s, "/?# \t\r\n") {
		return "", errors.New(errInvalid)
	}

	host, port, hasPort := s, "", false
	if strings.HasPrefix(s, "[") {
		j := strings.Index(s, "]")
		if j < 0 {
			return "", errors.New(errInvalid)
		}
		host = s[:j+1]
		if rest := s[j+1:]; rest != "" {
			if rest[0] != ':' {
				return "", errors.New(errInvalid)
			}
			port, hasPort = rest[1:], true
		}
		inner := host[1 : len(host)-1]
		if inner == "" || !allIn(inner, "0123456789abcdef:.") {
			return "", errors.New(errInvalid)
		}
	} else {
		if i := strings.LastIndex(s, ":"); i >= 0 {
			host, port, hasPort = s[:i], s[i+1:], true
		}
		if host == "" || !allIn(host, "abcdefghijklmnopqrstuvwxyz0123456789-._") {
			return "", errors.New(errInvalid)
		}
	}

	if !hasPort {
		port = DefaultPort
	} else {
		if port == "" || !allIn(port, "0123456789") {
			return "", errors.New(errInvalid)
		}
		n, err := strconv.Atoi(port)
		if err != nil || n < 1 || n > 65535 {
			return "", errors.New(errInvalid)
		}
		// Hersteld: een expliciete standaardpoort van het schema valt weg (Host-header zonder :443/:80).
		if isDefaultPort(scheme, port) {
			return scheme + "://" + host, nil
		}
	}

	return scheme + "://" + host + ":" + port, nil
}

// ValidateSetupInput geeft de invoer met standaardwaarden en genormaliseerde waarden, plus fouten per veld.
//   - alle tekstvelden getrimd (wachtwoord en admin_token NIET trimmen of wijzigen).
//   - host_url = NormalizeHostURL(in.HostURL); bij een fout: fields["host_url"] = die melding.
//   - admin_user leeg => DefaultAdminUser; user leeg => DefaultUser; role leeg => DefaultRole; token_name leeg => DefaultTokenName.
//   - user moet de vorm naam@realm hebben (één @, beide delen niet leeg, geen spaties, geen '!'): anders fields["user"].
//   - role en token_name: alleen letters, cijfers, '_', '-', '.' (1..64 tekens): anders fields["role"] / fields["token_name"].
//   - precies één van admin_password en admin_token (niet leeg): geen van beide => fields["admin_password"] =
//     "Vul het beheerderswachtwoord (of een beheer-API-token) in."; beide => fields["admin_password"] = "Kies één van beide."
//   - admin_token moet "!" en "=" bevatten (gebruiker@realm!naam=geheim): anders fields["admin_token"].
//   - trust_fingerprint (optioneel): na NormalizeFingerprint precies 64 hexcijfers, anders fields["trust_fingerprint"].
//
// De fouttekst bevat nooit de waarde van wachtwoord of token.
func ValidateSetupInput(in TokenSetupInput) (TokenSetupInput, map[string]string) {
	out := in
	out.HostURL = strings.TrimSpace(in.HostURL)
	out.AdminUser = strings.TrimSpace(in.AdminUser)
	out.User = strings.TrimSpace(in.User)
	out.Role = strings.TrimSpace(in.Role)
	out.TokenName = strings.TrimSpace(in.TokenName)
	out.TrustFingerprint = strings.TrimSpace(in.TrustFingerprint)

	fields := map[string]string{}

	if u, err := NormalizeHostURL(out.HostURL); err != nil {
		fields["host_url"] = err.Error()
	} else {
		out.HostURL = u
	}

	if out.AdminUser == "" {
		out.AdminUser = DefaultAdminUser
	}

	if out.User == "" {
		out.User = DefaultUser
	} else if !validUserName(out.User) {
		fields["user"] = "Gebruik de vorm gebruiker@realm, bijvoorbeeld fosyx@pve."
	}

	if out.Role == "" {
		out.Role = DefaultRole
	} else if !validName(out.Role) {
		fields["role"] = "Gebruik alleen letters, cijfers, _, - en . (1 tot 64 tekens)."
	}

	if out.TokenName == "" {
		out.TokenName = DefaultTokenName
	} else if !validName(out.TokenName) {
		fields["token_name"] = "Gebruik alleen letters, cijfers, _, - en . (1 tot 64 tekens)."
	}

	switch {
	case in.AdminPassword == "" && in.AdminToken == "":
		fields["admin_password"] = "Vul het beheerderswachtwoord (of een beheer-API-token) in."
	case in.AdminPassword != "" && in.AdminToken != "":
		fields["admin_password"] = "Kies één van beide."
	}

	if in.AdminToken != "" && !(strings.Contains(in.AdminToken, "!") && strings.Contains(in.AdminToken, "=")) {
		fields["admin_token"] = "Het API-token moet de vorm gebruiker@realm!naam=geheim hebben."
	}

	if out.TrustFingerprint != "" {
		n := NormalizeFingerprint(out.TrustFingerprint)
		if len(n) != 64 || !isHexString(n) {
			fields["trust_fingerprint"] = "De vingerafdruk moet uit precies 64 hexcijfers bestaan (SHA-256)."
		}
		out.TrustFingerprint = n
	}

	return out, fields
}

// validUserName controleert de vorm naam@realm: precies één @, beide delen niet leeg, geen spaties en geen '!'.
func validUserName(s string) bool {
	name, realm, ok := strings.Cut(s, "@")
	return ok && name != "" && realm != "" && !strings.Contains(realm, "@") &&
		!strings.ContainsAny(s, " \t\r\n!")
}

// validName controleert een rol- of tokennaam: 1..64 tekens, alleen ASCII-letters, cijfers, '_', '-' en '.'.
func validName(s string) bool {
	if len(s) < 1 || len(s) > 64 {
		return false
	}
	for _, r := range s {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9':
		case r == '_' || r == '-' || r == '.':
		default:
			return false
		}
	}
	return true
}

// isHexString meldt of s alleen hexadecimale cijfers (0-9, a-f, A-F) bevat.
func isHexString(s string) bool {
	for _, r := range s {
		if !strings.ContainsRune("0123456789abcdefABCDEF", r) {
			return false
		}
	}
	return true
}

// TokenIDFor geeft "<gebruiker>!<tokennaam>", bv. "fosyx@pve!core".
func TokenIDFor(user, tokenName string) string { return user + "!" + tokenName }

// RolePrivileges geeft de volledige rechtenlijst van de rol: hostperms.RequiredPrivileges() gevolgd door de rechten uit
// ExtraPrivileges die er nog niet in staan (geen dubbelen, volgorde behouden). Nieuwe kopie.
func RolePrivileges() []string {
	out := hostperms.RequiredPrivileges()
	seen := map[string]bool{}
	for _, p := range out {
		seen[p] = true
	}
	for _, p := range ExtraPrivileges {
		if !seen[p] {
			seen[p] = true
			out = append(out, p)
		}
	}
	return out
}

// RedactSecrets vervangt elk niet-lege geheim in text door "***".
func RedactSecrets(text string, secrets ...string) string {
	for _, s := range secrets {
		if s != "" {
			text = strings.ReplaceAll(text, s, "***")
		}
	}
	return text
}

// FormatFingerprint geeft de SHA-256 van der als hoofdletter-hex met dubbele punten ("AB:CD:...").
func FormatFingerprint(der []byte) string {
	sum := sha256.Sum256(der)
	parts := make([]string, len(sum))
	for i, b := range sum {
		parts[i] = fmt.Sprintf("%02X", b)
	}
	return strings.Join(parts, ":")
}

// NormalizeFingerprint haalt dubbele punten, spaties en streepjes weg en maakt kleine letters: voor vergelijken.
func NormalizeFingerprint(s string) string {
	r := strings.NewReplacer(":", "", " ", "", "-", "")
	return strings.ToLower(r.Replace(strings.TrimSpace(s)))
}
