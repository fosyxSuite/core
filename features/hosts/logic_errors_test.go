package hosts

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"net"
	"net/url"
	"os"
	"strings"
	"syscall"
	"testing"
)

func TestHostnameOf(t *testing.T) {
	cases := map[string]string{
		"https://proxmox2.example.org:443": "proxmox2.example.org",
		"pve.local:8006":                 "pve.local",
		"https://[::1]:8006":             "::1",
		"https://pve.local":              "pve.local",
		"":                               "",
	}
	for in, want := range cases {
		if got := HostnameOf(in); got != want {
			t.Errorf("HostnameOf(%q) = %q, wil %q", in, got, want)
		}
	}
}

func TestClassifyTransportError(t *testing.T) {
	addr := "https://pve.local:8006"
	wrap := func(e error) error {
		return &url.Error{Op: "Get", URL: addr + "/api2/json/nodes?token=GEHEIM-ABC", Err: e}
	}
	refused := &net.OpError{Op: "dial", Net: "tcp", Err: &os.SyscallError{Syscall: "connect", Err: syscall.ECONNREFUSED}}
	cases := []struct {
		name string
		err  error
		kind error
		msg  string
	}{
		{"dns", wrap(&net.OpError{Op: "dial", Err: &net.DNSError{Err: "no such host", Name: "pve.local", IsNotFound: true}}),
			ErrHostNotFound, "host_niet_gevonden: Hostnaam pve.local is niet te vinden."},
		{"geweigerd", wrap(refused), ErrNoConnection,
			"geen_verbinding: Geen verbinding met https://pve.local:8006 (poort dicht of host uit)."},
		{"timeout", wrap(context.DeadlineExceeded), ErrNoConnection,
			"geen_verbinding: Geen verbinding met https://pve.local:8006 (poort dicht of host uit)."},
		{"onbekend certificaat", wrap(&tls.CertificateVerificationError{Err: x509.UnknownAuthorityError{}}), ErrCertUntrusted,
			"certificaat_onbetrouwbaar: Het certificaat van https://pve.local:8006 wordt niet vertrouwd"},
		{"verlopen", wrap(x509.CertificateInvalidError{Reason: x509.Expired}), ErrCertUntrusted,
			"certificaat_onbetrouwbaar: Het certificaat van https://pve.local:8006 wordt niet vertrouwd"},
	}
	for _, c := range cases {
		got := ClassifyTransportError(c.err, addr)
		if !errors.Is(got, c.kind) || got.Error() != c.msg {
			t.Errorf("%s: %v (wil %q)", c.name, got, c.msg)
		}
		if strings.Contains(got.Error(), "GEHEIM-ABC") {
			t.Errorf("%s: geheim in melding", c.name)
		}
	}
}

func TestClassifyUnknownErrorStaysUnreachable(t *testing.T) {
	got := ClassifyTransportError(errors.New("boem GEHEIM-ABC"), "https://x:8006")
	if !errors.Is(got, ErrHostUnreachable) || strings.Contains(got.Error(), "GEHEIM-ABC") {
		t.Fatalf("%v", got)
	}
}

func TestStatusError(t *testing.T) {
	if StatusError(200) != nil || StatusError(204) != nil {
		t.Fatal("2xx hoort nil te zijn")
	}
	if !errors.Is(StatusError(401), ErrTokenInvalid) || errors.Is(StatusError(401), ErrTokenForbidden) {
		t.Fatal("401")
	}
	if !errors.Is(StatusError(403), ErrTokenForbidden) {
		t.Fatal("403")
	}
	e := StatusError(500)
	if !errors.Is(e, ErrProxmoxStatus) || e.Error() != "proxmox_status: Op dit adres antwoordt geen Proxmox (HTTP 500). Controleer het adres en de poort." {
		t.Fatalf("500: %v", e)
	}
	if e := StatusError(404); e == nil || !strings.Contains(e.Error(), "(HTTP 404)") {
		t.Fatalf("404: %v", e)
	}
}

func TestMapProbeError(t *testing.T) {
	ce := ConnError{Kind: ErrNoConnection, Text: "geen_verbinding: x"}
	if got := MapProbeError(ce); !errors.Is(got, ErrNoConnection) {
		t.Fatalf("%v", got)
	}
	if got := MapProbeError(ErrTokenForbidden); got != ErrTokenInvalid {
		t.Fatalf("%v", got)
	}
	if got := MapProbeError(errors.New("iets")); got != ErrHostUnreachable {
		t.Fatalf("%v", got)
	}
}
