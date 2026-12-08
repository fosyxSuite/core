package hosts

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"
)

// isDefaultPort is VERVALLEN: het opgeslagen adres houdt altijd een expliciete poort.
// TODO(bouwer): verwijder deze functie en de aanroep ervan in NormalizeAddress (logic.go). NormalizeAddress moet bij een
// expliciete poort (ook 443 en 80) die poort ongewijzigd laten ("https://x:443" -> "https://x:443", "http://x:80" ->
// "http://x:80") en zonder poort ":8006" toevoegen; werk de doc-tekst van NormalizeAddress bij.
func isDefaultPort(scheme, port string) bool { return false }

// HostHeader geeft de waarde voor de Host-header van rawURL: host[:poort], waarbij de standaardpoort van het schema
// (https:443, http:80) wordt weggelaten. IPv6 blijft tussen haken. Onparseerbaar: "".
func HostHeader(rawURL string) string {
	u, err := url.Parse(rawURL)
	if err != nil || u.Hostname() == "" {
		return ""
	}
	h := u.Hostname()
	if strings.Contains(h, ":") {
		h = "[" + h + "]"
	}
	p := u.Port()
	if p == "" || (u.Scheme == "https" && p == "443") || (u.Scheme == "http" && p == "80") {
		return h
	}
	return h + ":" + p
}

// ApplyHostHeader zet req.Host zonder standaardpoort (de URL behoudt de poort, dus er wordt op die poort verbonden).
func ApplyHostHeader(req *http.Request) {
	if h := HostHeader(req.URL.String()); h != "" {
		req.Host = h
	}
}

// NewRequest is http.NewRequestWithContext plus ApplyHostHeader. Gebruik dit voor elk verzoek naar Proxmox.
func NewRequest(ctx context.Context, method, rawURL string, body io.Reader) (*http.Request, error) {
	req, err := http.NewRequestWithContext(ctx, method, rawURL, body)
	if err != nil {
		return nil, err
	}
	ApplyHostHeader(req)
	return req, nil
}

// LegacyFallback geeft voor een opgeslagen adres ZONDER expliciete poort (oude rij, bv. "https://pve.nl") het alternatief
// op poort 443 ("https://pve.nl:443"; http: poort 80). Heeft het adres een poort, of is het leeg/ongeldig: ("", false).
func LegacyFallback(stored string) (string, bool) {
	s := strings.TrimSpace(stored)
	if s == "" {
		return "", false
	}
	if !strings.Contains(s, "://") {
		s = "https://" + s
	}
	u, err := url.Parse(s)
	if err != nil || u.Hostname() == "" || u.Port() != "" {
		return "", false
	}
	norm := NormalizeAddress(stored)
	alt := strings.TrimSuffix(norm, ":8006")
	if alt == norm {
		return "", false
	}
	if u.Scheme == "http" {
		return alt + ":80", true
	}
	return alt + ":443", true
}

// healLegacyAddress: h heeft geen expliciete poort (LegacyFallback ok), connFor gaf :8006 en die gaf een
// verbindingsfout (errors.Is ErrNoConnection of ErrHostUnreachable; NIET bij 401/403/andere statussen).
// Probeer dan rt.Adapter.Capacity met Conn.Address = het alternatief (CheckTimeout). Lukt dat: geef
// (ApplyLive(h met Address = alternatief, snap, env.Now()), true); de aanroeper slaat hem op. Mislukt het, of is er geen
// alternatief: (h, false). Een host die op 8006 wel antwoordt komt hier nooit.
// TODO(bouwer): schrijf de functie en roep hem aan in refreshHost (actions.go) bij een verbindingsfout van Capacity,
// vóór MarkOffline; slaat hij een host op, dan blijft Status online. Geef connFor-fouten ongewijzigd door.
func healLegacyAddress(ctx context.Context, env Env, rt Runtime, h Host, cause error) (Host, bool) {
	if cause == nil || !(errors.Is(cause, ErrNoConnection) || errors.Is(cause, ErrHostUnreachable)) {
		return h, false
	}
	alt, ok := LegacyFallback(h.Address)
	if !ok {
		return h, false
	}
	conn, err := connFor(rt, h)
	if err != nil {
		return h, false
	}
	conn.Address = alt
	cctx, cancel := context.WithTimeout(ctx, CheckTimeout)
	defer cancel()
	snap, err := rt.Adapter.Capacity(cctx, conn)
	if err != nil {
		return h, false
	}
	h.Address = alt
	return ApplyLive(h, snap, env.Now()), true
}
