package main

import (
	"testing"
)

func TestFindAdminAccountByRole(t *testing.T) {
	u, p, ok := FindAdminAccount("test-user:pw1:user,test-admin:pw2:admin")
	if !ok || u != "test-admin" || p != "pw2" {
		t.Fatalf("got %q %q %v", u, p, ok)
	}
	if _, _, ok := FindAdminAccount("a:b:user"); ok {
		t.Fatal("geen admin verwacht")
	}
}

const testFP = "AA:BB:CC:DD:EE:FF:00:11:22:33:44:55:66:77:88:99:AA:BB:CC:DD:EE:FF:00:11:22:33:44:55:66:77:88:99"

func TestExtractFingerprint(t *testing.T) {
	if got := ExtractFingerprint("certificaat_onbekend: vingerafdruk " + testFP + "."); got != testFP {
		t.Fatalf("got %q", got)
	}
	if ExtractFingerprint("niets") != "" {
		t.Fatal("verwacht leeg")
	}
}
