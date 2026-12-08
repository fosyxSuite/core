package main

import (
	"context"
	"crypto/tls"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"
)

// main koppelt de echte omgeving aan Run. CORE_URL (standaard http://127.0.0.1:$PORT) is het adres van Core.
// Bij SIGINT/SIGTERM wordt de run onderbroken; Run ruimt daarna zelf nog op.
func main() {
	base := os.Getenv("CORE_URL")
	if base == "" {
		port := os.Getenv("PORT")
		if port == "" {
			port = "8080"
		}
		base = "http://127.0.0.1:" + port
	}
	client := &http.Client{
		Timeout:   90 * time.Second,
		Transport: &http.Transport{TLSClientConfig: &tls.Config{MinVersion: tls.VersionTLS12}},
	}
	// De Proxmox-testserver die de beheerder heeft aangewezen heeft een zelfondertekend certificaat; alleen voor het opruimen.
	pve := &http.Client{
		Timeout:   90 * time.Second,
		Transport: &http.Transport{TLSClientConfig: &tls.Config{MinVersion: tls.VersionTLS12, InsecureSkipVerify: true}}, //nolint:gosec
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	d := Deps{Getenv: os.Getenv, ReadFile: os.ReadFile, Client: client, PVE: pve, BaseURL: base,
		RunID: strconv.FormatInt(time.Now().UnixNano(), 36)}
	code := Run(ctx, d, os.Stdout)
	stop()
	os.Exit(code)
}
