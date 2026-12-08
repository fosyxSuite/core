package hosts

import (
	"context"
	"errors"
	"testing"
)

func TestDNSFirstOverridesCertErrorForUnknownName(t *testing.T) {
	cert := ConnError{Kind: ErrCertUntrusted, Text: "certificaat_onbetrouwbaar: x"}
	got := dnsFirst(context.Background(), cert, "https://nonexistent.invalid:8006")
	if !errors.Is(got, ErrHostNotFound) {
		t.Fatalf("verwacht host_niet_gevonden, kreeg %v", got)
	}
	if got.Error() != "host_niet_gevonden: Hostnaam nonexistent.invalid is niet te vinden." {
		t.Errorf("melding: %q", got.Error())
	}
}

func TestDNSFirstKeepsOtherErrorsAndIPs(t *testing.T) {
	cert := ConnError{Kind: ErrCertUntrusted, Text: "certificaat_onbetrouwbaar: x"}
	if got := dnsFirst(context.Background(), cert, "https://127.0.0.1:8006"); !errors.Is(got, ErrCertUntrusted) {
		t.Errorf("IP-adres: %v", got)
	}
	if got := dnsFirst(context.Background(), ErrHostUnreachable, "https://nonexistent.invalid"); got != ErrHostUnreachable {
		t.Errorf("andere fout: %v", got)
	}
}
