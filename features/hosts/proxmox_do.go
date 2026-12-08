package hosts

import (
	"context"
	"errors"
	"net"
	"net/http"
	"strings"
)

// clientFor geeft de gewone client, of bij c.SkipTLSVerify een client zonder certificaatcontrole.
func (p *ProxmoxAPI) clientFor(c Conn) *http.Client {
	if !c.SkipTLSVerify {
		return p.Client
	}
	if p.Insecure != nil {
		return p.Insecure
	}
	return NewProxmoxHTTPClient(true, CheckTimeout)
}

// do voert req uit met de juiste client; een transportfout wordt een precieze fout zonder de ruwe tekst (url.Error).
// De Host-header laat de standaardpoort weg (ApplyHostHeader); verbonden wordt op de poort uit de URL.
func (p *ProxmoxAPI) do(req *http.Request, c Conn) (*http.Response, error) {
	ApplyHostHeader(req)
	resp, err := p.clientFor(c).Do(req)
	if err != nil {
		return nil, dnsFirst(req.Context(), ClassifyTransportError(err, c.Address), c.Address)
	}
	return resp, nil
}

// isReservedInvalid meldt of host onder de gereserveerde TLD .invalid valt (RFC 6761: bestaat nooit in DNS).
func isReservedInvalid(host string) bool {
	h := strings.TrimSuffix(strings.ToLower(host), ".")
	return h == "invalid" || strings.HasSuffix(h, ".invalid")
}

// dnsFirst corrigeert een certificaatfout voor een hostnaam die niet in DNS bestaat: de DNS-fout gaat voor.
// Alleen een *net.DNSError telt; time-outs en andere fouten laten classified ongewijzigd.
// Herstel: een naam onder .invalid is per definitie onbekend, ook als de omgeving geen werkende DNS-resolver heeft.
func dnsFirst(ctx context.Context, classified error, address string) error {
	if !errors.Is(classified, ErrCertUntrusted) {
		return classified
	}
	host := HostnameOf(address)
	if net.ParseIP(host) != nil {
		return classified
	}
	notFound := ConnError{Kind: ErrHostNotFound, Text: "host_niet_gevonden: Hostnaam " + host + " is niet te vinden."}
	if isReservedInvalid(host) {
		return notFound
	}
	if _, err := net.DefaultResolver.LookupHost(ctx, host); err != nil {
		var dns *net.DNSError
		if errors.As(err, &dns) && dns.IsNotFound {
			return notFound
		}
	}
	return classified
}
