package hosts

import (
	"crypto/aes"
	"crypto/cipher"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/url"
	"sort"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

// ValidateHostInput controleert de invoer. Sleutels van het resultaat: "naam", "adres", "token_id", "token_secret".
// Een veld is leeg (of alleen witruimte): "is verplicht". Naam langer dan 100 tekens: "is te lang (maximaal 100 tekens)".
// Adres: na NormalizeAddress moet url.Parse slagen, het schema http of https zijn, de hostnaam niet leeg zijn en geen
// spatie bevatten; anders "is ongeldig: gebruik een geldig adres, bv. 192.168.1.10:8006". Alleen lege velden
// geven "is verplicht" (niet ook "ongeldig"). Geen fouten: lege, niet-nil map. De meldingen bevatten nooit "; " en nooit
// de waarde van token_secret. De adresmelding bevat het woord "naam" niet.
//
// Herstel: verzamel veldfouten vóór de adapter wordt aangeroepen.
func ValidateHostInput(in HostInput) map[string]string {
	fields := make(map[string]string)
	name := strings.TrimSpace(in.Naam)
	switch {
	case name == "":
		fields["naam"] = "is verplicht"
	case utf8.RuneCountInString(name) > 100:
		fields["naam"] = "is te lang (maximaal 100 tekens)"
	}

	address := NormalizeAddress(in.Adres)
	if address == "" {
		fields["adres"] = "is verplicht"
	} else {
		u, err := url.Parse(address)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") ||
			u.Hostname() == "" || strings.IndexFunc(u.Hostname(), unicode.IsSpace) >= 0 {
			// Herstel: de tekst bevat geen "naam", zodat een check-fout met leeg naamveld alleen het veld adres noemt.
			fields["adres"] = "is ongeldig: gebruik een geldig adres, bv. 192.168.1.10:8006"
		}
	}
	if strings.TrimSpace(in.TokenID) == "" {
		fields["token_id"] = "is verplicht"
	}
	if strings.TrimSpace(in.TokenSecret) == "" {
		fields["token_secret"] = "is verplicht"
	}
	return fields
}

// Herstel: een lege naam bij aanmaken wordt de node; zonder node blijft het veld naam verplicht.
// NameForStore geeft de op te slaan naam. Een ingevulde naam (na trim) komt ongewijzigd terug; die is al
// gevalideerd. Een lege naam wordt de getrimde node. Is die ook leeg, dan is de fouttekst "is verplicht".
// Langer dan 100 tekens: "is te lang (maximaal 100 tekens)". Bestaat die node-naam al, hoofdletterongevoelig,
// in existing: "bestaat al". Een lege fouttekst betekent dat de naam geldig is.
func NameForStore(in HostInput, node string, existing []Host) (string, string) {
	name := strings.TrimSpace(in.Naam)
	if name != "" {
		return name, ""
	}
	name = strings.TrimSpace(node)
	switch {
	case name == "":
		return "", "is verplicht"
	case utf8.RuneCountInString(name) > 100:
		return "", "is te lang (maximaal 100 tekens)"
	}
	for _, h := range existing {
		if strings.EqualFold(h.Name, name) {
			return "", "bestaat al"
		}
	}
	return name, ""
}

// NormalizeAddress maakt van invoer een basis-URL: trim; leeg blijft leeg; zonder "://" wordt "https://" voorgezet;
// een schuine streep aan het eind (en een pad) vervalt; ontbreekt de poort, dan ":8006"; schema en host in kleine letters.
// Herstel: een expliciete standaardpoort van het schema (https:443, http:80) wordt weggelaten, zodat de Host-header klopt.
// Voorbeelden: "pve.local" -> "https://pve.local:8006"; "http://127.0.0.1:5000/" -> "http://127.0.0.1:5000";
// "https://pve.local:8007" blijft; "https://x:443" -> "https://x". Kan url.Parse niet, geef de getrimde invoer terug.
func NormalizeAddress(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}
	raw := s
	if !strings.Contains(s, "://") {
		s = "https://" + s
	}
	u, err := url.Parse(s)
	if err != nil || u.Scheme == "" || u.Hostname() == "" {
		return raw
	}
	host := strings.ToLower(u.Hostname())
	scheme := strings.ToLower(u.Scheme)
	port := u.Port()
	if strings.Contains(host, ":") {
		host = "[" + host + "]"
	}
	if port == "" {
		return scheme + "://" + host + ":8006"
	}
	if isDefaultPort(scheme, port) {
		return scheme + "://" + host
	}
	return scheme + "://" + host + ":" + port
}

// ParseKey leest de sleutel: 64 hex-tekens, of standaard-base64, beide dan precies 32 bytes. Anders een fout
// ("sleutel moet 32 bytes zijn"); de fout bevat nooit de ingevoerde tekst. Spaties/regeleinden aan de rand worden genegeerd.
func ParseKey(raw string) ([]byte, error) {
	raw = strings.TrimSpace(raw)
	if b, err := hex.DecodeString(raw); err == nil && len(b) == 32 {
		return b, nil
	}
	if b, err := base64.StdEncoding.DecodeString(raw); err == nil && len(b) == 32 {
		return b, nil
	}
	return nil, errors.New("sleutel moet 32 bytes zijn")
}

// EncryptSecret versleutelt plain met AES-256-GCM (crypto/aes + cipher.NewGCM). key moet 32 bytes zijn en nonce 12
// bytes (anders een fout). Resultaat: base64.StdEncoding van nonce || gcm.Seal(nil, nonce, plain, nil).
func EncryptSecret(key []byte, plain string, nonce []byte) (string, error) {
	if len(key) != 32 {
		return "", errors.New("sleutel moet 32 bytes zijn")
	}
	if len(nonce) != 12 {
		return "", errors.New("nonce moet 12 bytes zijn")
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	sealed := gcm.Seal(nil, nonce, []byte(plain), nil)
	out := make([]byte, len(nonce)+len(sealed))
	copy(out, nonce)
	copy(out[len(nonce):], sealed)
	return base64.StdEncoding.EncodeToString(out), nil
}

// DecryptSecret is het omgekeerde van EncryptSecret: base64 decoderen, eerste 12 bytes zijn de nonce, gcm.Open.
// Ongeldige base64, te korte invoer, verkeerde sleutel of gewijzigde data geeft een fout (zonder inhoud in de tekst).
func DecryptSecret(key []byte, enc string) (string, error) {
	raw, err := base64.StdEncoding.DecodeString(enc)
	if err != nil {
		return "", err
	}
	if len(raw) < 12+16 {
		return "", errors.New("te korte invoer")
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	plain, err := gcm.Open(nil, raw[:12], raw[12:], nil)
	if err != nil {
		return "", err
	}
	return string(plain), nil
}

// ToHostView zet een Host om naar HostView (zonder TokenSecretEnc). Naam=Name, Adres=Address. LaatstGezien is nil
// als LastSeenAt de nulwaarde is, anders een pointer naar LastSeenAt in UTC.
func ToHostView(h Host) HostView {
	v := HostView{
		ID:      h.ID,
		Naam:    h.Name,
		Adres:   h.Address,
		TokenID: h.TokenID,
		Status:  h.Status,
	}
	if !h.LastSeenAt.IsZero() {
		t := h.LastSeenAt.UTC()
		v.LaatstGezien = &t
	}
	return v
}

// ApplyLive geeft een kopie van h met Status "online", LastSeenAt = now en SnapshotJSON = json.Marshal(s).
// Nil-slices in s worden eerst lege slices (zodat de JSON [] bevat).
func ApplyLive(h Host, s Snapshot, now time.Time) Host {
	if s.Storage == nil {
		s.Storage = []StorageInfo{}
	}
	if s.Network == nil {
		s.Network = []NetIface{}
	}
	b, _ := json.Marshal(s)
	h.Status = StatusOnline
	h.LastSeenAt = now
	h.SnapshotJSON = string(b)
	return h
}

// MarkOffline geeft een kopie van h met Status "offline"; SnapshotJSON en LastSeenAt blijven (laatst bekende gegevens).
func MarkOffline(h Host) Host {
	h.Status = StatusOffline
	return h
}

// ToDetail maakt HostDetail uit h: HostView = ToHostView(h) en de capaciteit uit json.Unmarshal van h.SnapshotJSON.
// Leeg of ongeldig SnapshotJSON geeft een lege Snapshot. Storage en Network zijn nooit nil (lege slice).
func ToDetail(h Host) HostDetail {
	snap := Snapshot{Storage: []StorageInfo{}, Network: []NetIface{}}
	if h.SnapshotJSON != "" {
		var parsed Snapshot
		if err := json.Unmarshal([]byte(h.SnapshotJSON), &parsed); err == nil {
			if parsed.Storage == nil {
				parsed.Storage = []StorageInfo{}
			}
			if parsed.Network == nil {
				parsed.Network = []NetIface{}
			}
			snap = parsed
		}
	}
	return HostDetail{
		HostView: ToHostView(h),
		CPU:      snap.CPU,
		Memory:   snap.Memory,
		Storage:  snap.Storage,
		Network:  snap.Network,
	}
}

// NormalizeContainers geeft een nieuwe lijst gesorteerd op ID (oplopend), nooit nil. Status "running" blijft;
// elke andere status (stopped, paused, leeg, ...) wordt "stopped". Wijzig de invoer niet.
func NormalizeContainers(cs []Container) []Container {
	out := make([]Container, len(cs))
	copy(out, cs)
	for i := range out {
		if out[i].Status != "running" {
			out[i].Status = "stopped"
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

// SplitError zet een foutmelding uit de gegenereerde handler om naar een code, tekst en velden.
//   - status 400 en msg bestaat uit delen "veld: tekst" gescheiden door "; " (veld = kleine letters en "_"): geef
//     code "validatie_mislukt", text "Controleer de gemarkeerde velden." en fields met veld -> tekst.
//   - status >= 400 (niet 400) en msg begint met "<code>: " (code = kleine letters en "_"): geef die code en de rest
//     als text, fields nil.
//   - anders: ("", msg, nil).
func SplitError(status int, msg string) (code, text string, fields map[string]string) {
	isName := func(s string) bool {
		if s == "" {
			return false
		}
		for _, r := range s {
			if (r < 'a' || r > 'z') && r != '_' {
				return false
			}
		}
		return true
	}
	if status == 400 {
		parts := strings.Split(msg, "; ")
		parsed := make(map[string]string, len(parts))
		ok := msg != ""
		for _, p := range parts {
			name, val, found := strings.Cut(p, ": ")
			if !found || !isName(name) {
				ok = false
				break
			}
			parsed[name] = val
		}
		if ok {
			return "validatie_mislukt", "Controleer de gemarkeerde velden.", parsed
		}
		return "", msg, nil
	}
	if status > 400 {
		name, rest, found := strings.Cut(msg, ": ")
		if found && isName(name) {
			return name, rest, nil
		}
	}
	return "", msg, nil
}
