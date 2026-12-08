package hosts

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"net"
	"net/url"
	"strings"
	"syscall"
)

// ConnError is een verbindingsfout met een dynamische Nederlandse melding ("code: tekst"). errors.Is(e, Kind) is waar,
// zodat de HTTP-laag de status van de spec-fout (Kind) gebruikt en Text als melding. Text bevat nooit het token_secret
// en nooit de tekst van een onderliggende url.Error.
type ConnError struct {
	Kind error
	Text string
}

// Error geeft de melding.
func (e ConnError) Error() string { return e.Text }

// Is laat errors.Is(e, e.Kind) slagen.
func (e ConnError) Is(target error) bool { return target == e.Kind }

// HostnameOf geeft de hostnaam uit een adres, zonder schema, poort en pad.
// zonder schema werkt het ook (voeg intern "https://" toe voor url.Parse); onparseerbaar of leeg: geef het adres ongewijzigd terug.
func HostnameOf(address string) string {
	s := address
	if !strings.Contains(s, "://") {
		s = "https://" + s
	}
	u, err := url.Parse(s)
	if err != nil {
		return address
	}
	h := u.Hostname()
	if h == "" {
		return address
	}
	return h
}

// ClassifyTransportError zet een fout van http.Client.Do om naar een precieze fout. address is Conn.Address.
// TODO: zoek met errors.As/errors.Is door de keten (url.Error, net.OpError, ...) en geef terug:
//   - *net.DNSError => ConnError{Kind: ErrHostNotFound, Text: "host_niet_gevonden: Hostnaam " + HostnameOf(address) + " is niet te vinden."}
//   - certificaatfout (x509.UnknownAuthorityError, x509.CertificateInvalidError, x509.HostnameError, *tls.CertificateVerificationError)
//     => ConnError{Kind: ErrCertUntrusted, Text: "certificaat_onbetrouwbaar: Het certificaat van " + address + " wordt niet vertrouwd"}
//   - verbinding geweigerd (syscall.ECONNREFUSED), time-out (context.DeadlineExceeded of net.Error met Timeout()), of een andere
//     *net.OpError bij dial => ConnError{Kind: ErrNoConnection, Text: "geen_verbinding: Geen verbinding met " + address + " (poort dicht of host uit)."}
//   - al het andere (ook nil-achtige of onbekende fouten) => ErrHostUnreachable (de bestaande foutwaarde).
//
// De teruggegeven fout bevat NOOIT de tekst van err (een url.Error bevat de volledige URL), dus ook nooit het geheim.
// Volgorde: DNS, certificaat, dan verbinding/time-out.
// Herstel: de stub is uitgewerkt; DNS, certificaat en verbinding/time-out worden herkend zonder de ruwe fouttekst.
func ClassifyTransportError(err error, address string) error {
	if err == nil {
		return ErrHostUnreachable
	}
	var dns *net.DNSError
	if errors.As(err, &dns) {
		return ConnError{Kind: ErrHostNotFound, Text: "host_niet_gevonden: Hostnaam " + HostnameOf(address) + " is niet te vinden."}
	}
	if certError(err) {
		return ConnError{Kind: ErrCertUntrusted, Text: "certificaat_onbetrouwbaar: Het certificaat van " + address + " wordt niet vertrouwd"}
	}
	if noConnection(err) {
		return ConnError{Kind: ErrNoConnection, Text: "geen_verbinding: Geen verbinding met " + address + " (poort dicht of host uit)."}
	}
	return ErrHostUnreachable
}

// certError herkent een onvertrouwd, ongeldig of hostnaam-verkeerd certificaat in de foutketen.
func certError(err error) bool {
	var unknown x509.UnknownAuthorityError
	var invalid x509.CertificateInvalidError
	var host x509.HostnameError
	var verify *tls.CertificateVerificationError
	return errors.As(err, &unknown) || errors.As(err, &invalid) || errors.As(err, &host) || errors.As(err, &verify)
}

// noConnection herkent een geweigerde verbinding, een time-out of een andere kiesfout (dial).
func noConnection(err error) bool {
	if errors.Is(err, syscall.ECONNREFUSED) || errors.Is(err, context.DeadlineExceeded) {
		return true
	}
	var ne net.Error
	if errors.As(err, &ne) && ne.Timeout() {
		return true
	}
	var op *net.OpError
	return errors.As(err, &op) && op != nil && op.Op == "dial"
}

// MapProbeError zet een adapterfout om naar wat de acties teruggeven: een ConnError blijft ongewijzigd, ErrTokenInvalid
// (ook ErrTokenForbidden-afgeleid) wordt ErrTokenInvalid, al het andere ErrHostUnreachable.
func MapProbeError(err error) error {
	var ce ConnError
	switch {
	case err == nil:
		return nil
	case errors.As(err, &ce):
		return ce
	case errors.Is(err, ErrTokenInvalid):
		return ErrTokenInvalid
	}
	return ErrHostUnreachable
}
