package main

import (
	"net/http"

	"fosyx-platform/platform"
)

// fosyxIDConfigFromEnv leest FOSYXID_ISSUER en FOSYXID_AUDIENCE (standaard "fosyx-core").
// Zonder issuer is de FosyxID-adapter uit (ok=false).
func fosyxIDConfigFromEnv(getenv func(string) string) (platform.FosyxIDConfig, bool) {
	issuer := getenv("FOSYXID_ISSUER")
	if issuer == "" {
		return platform.FosyxIDConfig{}, false
	}
	aud := getenv("FOSYXID_AUDIENCE")
	if aud == "" {
		aud = "fosyx-core"
	}
	return platform.FosyxIDConfig{Issuer: issuer, Audience: aud, Now: nil}, true
}

// fosyxIDLayer zet de FosyxID-poort om h als FOSYXID_ISSUER gezet is; anders blijft h ongewijzigd
// (dan werken alleen lokale tokens en krijgt een JWT 401 bij Protect).
func fosyxIDLayer(getenv func(string) string, deps platform.Deps, h http.Handler) http.Handler {
	cfg, ok := fosyxIDConfigFromEnv(getenv)
	if !ok {
		return h
	}
	cfg.Now = deps.Now
	return platform.NewFosyxIDGate(h, deps.Auth, platform.NewFosyxIDVerifier(cfg))
}
