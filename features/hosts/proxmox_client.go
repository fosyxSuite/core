package hosts

import (
	"crypto/tls"
	"crypto/x509"
	"errors"
	"net/http"
	"time"
)

// ErrCertInvalid meldt dat het certificaat van de Proxmox-host niet geldig of niet vertrouwd is en de host niet op
// zelfondertekend staat. Gebruikt door dbinstall, installs en hostperms (code certificaat_ongeldig).
var ErrCertInvalid = errors.New("certificaat_ongeldig: Het certificaat van de Proxmox-host is niet geldig of niet vertrouwd. Accepteer het zelfondertekende certificaat bij deze host of installeer een geldig certificaat.")

// Twee gedeelde transports: met en zonder certificaatcontrole. De keuze volgt per verbinding Conn.SkipTLSVerify.
var (
	verifyTransport = &http.Transport{TLSClientConfig: &tls.Config{MinVersion: tls.VersionTLS12}}
	skipTransport   = &http.Transport{TLSClientConfig: &tls.Config{InsecureSkipVerify: true, MinVersion: tls.VersionTLS12}} //nolint:gosec // alleen voor hosts met zelfondertekend certificaat
)

// NewProxmoxHTTPClient is dé constructor voor Proxmox-aanroepen: skipVerify=true slaat alleen de certificaatcontrole over.
func NewProxmoxHTTPClient(skipVerify bool, timeout time.Duration) *http.Client {
	if skipVerify {
		return &http.Client{Timeout: timeout, Transport: skipTransport}
	}
	return &http.Client{Timeout: timeout, Transport: verifyTransport}
}

// NewPinnedHTTPClient bouwt een client die zelf het certificaat controleert (verify), voor het vastleggen van een
// vingerafdruk bij het aanmaken van een token.
func NewPinnedHTTPClient(timeout time.Duration, verify func(raw [][]byte, chains [][]*x509.Certificate) error) *http.Client {
	tr := &http.Transport{TLSClientConfig: &tls.Config{InsecureSkipVerify: true, VerifyPeerCertificate: verify, MinVersion: tls.VersionTLS12}} //nolint:gosec // eigen controle in verify
	return &http.Client{Timeout: timeout, Transport: tr}
}

// ClientFor geeft override als die gezet is (tests), anders de gedeelde client die c.SkipTLSVerify volgt.
func ClientFor(override *http.Client, c Conn, timeout time.Duration) *http.Client {
	if override != nil {
		return override
	}
	return NewProxmoxHTTPClient(c.SkipTLSVerify, timeout)
}

// ProxmoxTransportError: een certificaatfout wordt ErrCertInvalid, al het andere (geweigerd, time-out, DNS) ErrHostUnreachable.
// De ruwe fout (url.Error met URL) wordt nooit teruggegeven.
func ProxmoxTransportError(err error) error {
	if err != nil && certError(err) {
		return ErrCertInvalid
	}
	return ErrHostUnreachable
}

// DoProxmox voert req uit met client (zet de Host-header via ApplyHostHeader) en vertaalt transportfouten met ProxmoxTransportError.
func DoProxmox(client *http.Client, req *http.Request) (*http.Response, error) {
	ApplyHostHeader(req)
	resp, err := client.Do(req)
	if err != nil {
		return nil, ProxmoxTransportError(err)
	}
	return resp, nil
}
