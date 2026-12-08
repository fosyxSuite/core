package hosttoken

import (
	"context"
	"errors"
	"strings"
	"testing"
)

func fakeIn(host, pw string) TokenSetupInput {
	return TokenSetupInput{HostURL: host, AdminUser: "root@pam", AdminPassword: pw,
		User: DefaultUser, Role: DefaultRole, TokenName: DefaultTokenName}
}

func fakeRun(st *fakeState, in TokenSetupInput) (TokenSetupResult, error) {
	return runSetup(context.Background(), &fakeClient{st: st, sp: ClientSpec{BaseURL: in.HostURL, AdminPassword: in.AdminPassword, TrustFingerprint: in.TrustFingerprint}}, in)
}

func TestFakeClientCreateThenExistsThenReplace(t *testing.T) {
	st := newFakeState()
	in := fakeIn("https://proxmoxhost:8006", "adminpass")
	res, err := fakeRun(st, in)
	if err != nil || res.TokenID != "fosyx@pve!core" || res.TokenSecret == "" || !res.ConnectionOK {
		t.Fatalf("eerste: %+v %v", res, err)
	}
	if _, err := fakeRun(st, in); !errors.Is(err, ErrTokenExists) {
		t.Fatalf("verwacht token_exists: %v", err)
	}
	in.Replace = true
	res2, err := fakeRun(st, in)
	if err != nil || res2.TokenSecret == res.TokenSecret || !res2.ConnectionOK {
		t.Fatalf("replace: %+v %v", res2, err)
	}
}

func TestFakeClientWrongPasswordCreatesNothing(t *testing.T) {
	st := newFakeState()
	_, err := fakeRun(st, fakeIn("https://pve:8006", "verkeerd"))
	if !errors.Is(err, ErrAdminLogin) || len(st.tokens) != 0 || len(st.users) != 0 {
		t.Fatalf("err=%v", err)
	}
	if err != nil && strings.Contains(err.Error(), "verkeerd") {
		t.Fatal("wachtwoord in fout")
	}
}

func TestFakeClientUnreachableAndCertificate(t *testing.T) {
	st := newFakeState()
	if _, err := fakeRun(st, fakeIn("https://onbereikbaar:8006", "x")); !errors.Is(err, ErrHostUnreachable) {
		t.Fatalf("onbereikbaar: %v", err)
	}
	in := fakeIn("https://selfsigned:8006", "x")
	_, err := fakeRun(st, in)
	var ce CertError
	if !errors.Is(err, ErrCertUntrusted) || !errors.As(err, &ce) || ce.Fingerprint != fakeFingerprint() {
		t.Fatalf("cert: %v", err)
	}
	in.TrustFingerprint = strings.ToLower(fakeFingerprint())
	if _, err := fakeRun(st, in); err != nil {
		t.Fatalf("vertrouwd: %v", err)
	}
	in.TrustFingerprint = "AA:BB"
	if _, err := fakeRun(newFakeState(), in); !errors.Is(err, ErrCertUntrusted) {
		t.Fatalf("ander certificaat: %v", err)
	}
}
