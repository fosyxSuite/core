package hosts

import (
	"context"
	"errors"
	"testing"
)

// portAdapter is een Adapter-dubbel dat alleen antwoordt op adressen in up; elk ander adres geeft ErrNoConnection.
type portAdapter struct {
	Adapter
	up    map[string]bool
	calls []string
}

func (a *portAdapter) Capacity(_ context.Context, c Conn) (Snapshot, error) {
	a.calls = append(a.calls, c.Address)
	if a.up[c.Address] {
		return SampleSnapshot(), nil
	}
	return Snapshot{}, ErrNoConnection
}

func legacyHost(t *testing.T, addr string) (Runtime, Host) {
	t.Helper()
	enc, err := EncryptSecret(testKey, "geheim", nonce12)
	if err != nil {
		t.Fatal(err)
	}
	return Runtime{Key: testKey}, Host{ID: 1, Address: addr, TokenID: "a@pve!b", TokenSecretEnc: enc, Status: StatusOffline}
}

func TestLegacyHostWithoutPortMovesTo443WhenOnly443Answers(t *testing.T) {
	rt, h := legacyHost(t, "https://proxmox3.example.org")
	ad := &portAdapter{up: map[string]bool{"https://proxmox3.example.org:443": true}}
	rt.Adapter = ad
	env := NewTestEnv(t0)
	got, changed := refreshHost(context.Background(), env, rt, h)
	if !changed || got.Status != StatusOnline || got.Address != "https://proxmox3.example.org:443" {
		t.Fatalf("%+v", got)
	}
}

func TestLegacyHostThatAnswersOn8006StaysThere(t *testing.T) {
	rt, h := legacyHost(t, "https://pve.local")
	ad := &portAdapter{up: map[string]bool{"https://pve.local:8006": true}}
	rt.Adapter = ad
	got, _ := refreshHost(context.Background(), NewTestEnv(t0), rt, h)
	if got.Status != StatusOnline || got.Address != "https://pve.local" {
		t.Fatalf("%+v", got)
	}
}

func TestHostUnreachableOnBothPortsStaysOffline(t *testing.T) {
	rt, h := legacyHost(t, "https://weg.local")
	rt.Adapter = &portAdapter{up: map[string]bool{}}
	got, _ := refreshHost(context.Background(), NewTestEnv(t0), rt, h)
	if got.Status != StatusOffline || got.Address != "https://weg.local" {
		t.Fatalf("%+v", got)
	}
}

func TestHostWithExplicitPortDoesNotTryAnotherPort(t *testing.T) {
	rt, h := legacyHost(t, "https://x:8006")
	ad := &portAdapter{up: map[string]bool{"https://x:443": true}}
	rt.Adapter = ad
	got, _ := refreshHost(context.Background(), NewTestEnv(t0), rt, h)
	if got.Status != StatusOffline || len(ad.calls) != 1 || !errors.Is(ErrNoConnection, ErrNoConnection) {
		t.Fatalf("%+v %v", got, ad.calls)
	}
}
