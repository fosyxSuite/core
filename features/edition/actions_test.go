package edition

import (
	"context"
	"crypto/ed25519"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"fosyx-platform/platform"
)

// setup zet een runtime met een nieuw sleutelpaar en vaste klok; geeft de privésleutel terug.
func setup(t *testing.T, withPub bool) (Env, ed25519.PrivateKey) {
	t.Helper()
	pub, priv := testKeys(t)
	c := &clock{t0}
	rt := &Runtime{Manager: NewManager("a", NewMemMembership(c.now, NodeTTL), c.now)}
	if withPub {
		rt.Pub = pub
	}
	SetRuntime(rt)
	t.Cleanup(func() { SetRuntime(nil) })
	return NewTestEnv(t0), priv
}

var admin = platform.Principal{Username: "root", Role: "admin"}

func activate(env Env, key string) (EditionView, error) {
	return ActivateEdition(context.Background(), env, admin, ActivateEditionRequest{Body: ActivateInput{Key: key}})
}

func getView(t *testing.T, env Env) EditionView {
	t.Helper()
	v, err := GetEdition(context.Background(), env, platform.Principal{Role: "user"}, GetEditionRequest{})
	if err != nil {
		t.Fatal(err)
	}
	return v
}

func TestDefaultEditionIsCEWithExactJSON(t *testing.T) {
	env, _ := setup(t, true)
	raw, _ := json.Marshal(getView(t, env))
	if string(raw) != `{"edition":"CE","cluster_mode":false}` {
		t.Fatalf("json = %s", raw)
	}
}

func TestEditionWithoutRuntimeIsCE(t *testing.T) {
	SetRuntime(nil)
	if v := getView(t, NewTestEnv(t0)); v.Edition != "CE" || v.ClusterMode {
		t.Fatalf("view %+v", v)
	}
}

func TestActivateValidKeyGivesEE(t *testing.T) {
	env, priv := setup(t, true)
	exp := t0.Add(48 * time.Hour)
	v, err := activate(env, " "+signKey(t, priv, 3, exp)+"\n")
	if err != nil {
		t.Fatal(err)
	}
	if v.Edition != "EE" || v.Customer != "Acme" || v.MaxNodes != 3 || !v.ClusterMode || v.ExpiresAt == nil || !v.ExpiresAt.Equal(exp) {
		t.Fatalf("view %+v", v)
	}
	if got := getView(t, env); got.Edition != "EE" || !got.ClusterMode {
		t.Fatalf("GET na activeren: %+v", got)
	}
}

func TestActivateInvalidKeyKeepsCE(t *testing.T) {
	env, _ := setup(t, true)
	_, err := activate(env, "dit-is-geen-sleutel")
	if !errors.Is(err, ErrInvalidKey) || !strings.Contains(err.Error(), "malformed") {
		t.Fatalf("err = %v", err)
	}
	if v := getView(t, env); v.Edition != "CE" {
		t.Fatalf("editie moet CE blijven: %+v", v)
	}
}

func TestActivateExpiredKeyHasReasonExpired(t *testing.T) {
	env, priv := setup(t, true)
	_, err := activate(env, signKey(t, priv, 3, t0.Add(-time.Hour)))
	if !errors.Is(err, ErrInvalidKey) || !strings.Contains(err.Error(), "expired") {
		t.Fatalf("err = %v", err)
	}
	if v := getView(t, env); v.Edition != "CE" {
		t.Fatalf("editie moet CE blijven: %+v", v)
	}
}

func TestActivateEmptyKeyIsInvalid(t *testing.T) {
	env, _ := setup(t, true)
	if _, err := activate(env, "  "); !errors.Is(err, ErrInvalidKey) {
		t.Fatalf("err = %v", err)
	}
}

func TestActivateWithoutPublicKeyIsNotConfigured(t *testing.T) {
	env, priv := setup(t, false)
	if _, err := activate(env, signKey(t, priv, 3, t0.Add(time.Hour))); !errors.Is(err, ErrNotConfigured) {
		t.Fatalf("err = %v", err)
	}
	SetRuntime(nil)
	if _, err := activate(env, "x"); !errors.Is(err, ErrNotConfigured) {
		t.Fatalf("zonder runtime: %v", err)
	}
}
