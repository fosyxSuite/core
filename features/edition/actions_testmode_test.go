package edition

import (
	"errors"
	"strings"
	"testing"
)

func testModeEnv(t *testing.T, testMode bool) Env {
	t.Helper()
	env, _ := setup(t, true)
	currentRuntime().TestMode = testMode
	return env
}

func TestTestModeValidKeyGivesEEAcme3NodesCluster(t *testing.T) {
	env := testModeEnv(t, true)
	v, err := activate(env, TestKeyValid)
	if err != nil {
		t.Fatal(err)
	}
	if v.Edition != "EE" || v.Customer != "Acme" || v.MaxNodes != 3 || !v.ClusterMode || v.ExpiresAt == nil {
		t.Fatalf("view = %+v", v)
	}
	if !v.ExpiresAt.After(t0) {
		t.Fatalf("expires_at = %v", v.ExpiresAt)
	}
}

func TestTestModeExpiredKeyHasReasonAndKeepsCE(t *testing.T) {
	env := testModeEnv(t, true)
	_, err := activate(env, TestKeyExpired)
	if !errors.Is(err, ErrInvalidKey) || !strings.Contains(err.Error(), "expired") {
		t.Fatalf("err = %v", err)
	}
	if getView(t, env).Edition != "CE" {
		t.Fatal("editie moet CE blijven")
	}
}

func TestTestModeGarbageKeyIs400AndKeepsCE(t *testing.T) {
	env := testModeEnv(t, true)
	_, err := activate(env, "rommel")
	if !errors.Is(err, ErrInvalidKey) {
		t.Fatalf("err = %v", err)
	}
	if getView(t, env).Edition != "CE" {
		t.Fatal("editie moet CE blijven")
	}
}

func TestTestModeWorksEvenWithoutPublicKey(t *testing.T) {
	env, _ := setup(t, false)
	currentRuntime().TestMode = true
	if _, err := activate(env, TestKeyValid); err != nil {
		t.Fatal(err)
	}
}

func TestTestKeysDoNotWorkOutsideTestMode(t *testing.T) {
	env := testModeEnv(t, false)
	_, err := activate(env, TestKeyValid)
	if !errors.Is(err, ErrInvalidKey) {
		t.Fatalf("err = %v", err)
	}
	if getView(t, env).Edition != "CE" {
		t.Fatal("editie moet CE blijven")
	}
}
