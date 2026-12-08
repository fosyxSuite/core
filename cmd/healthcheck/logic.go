// Package main: kleine healthcheck-binary voor de container (er is geen curl in de image).
package main

import (
	"fmt"
	"net/http"
	"strings"
)

// HealthURL bouwt de URL van /healthz uit PORT (standaard 8080); getenv is bv. os.Getenv.
func HealthURL(getenv func(string) string) string {
	port := strings.TrimSpace(getenv("PORT"))
	if port == "" {
		port = "8080"
	}
	return "http://127.0.0.1:" + port + "/healthz"
}

// Check doet een GET op url en geeft nil bij status 200, anders een fout met de status of de oorzaak.
func Check(client *http.Client, url string) error {
	resp, err := client.Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("healthz gaf status %d", resp.StatusCode)
	}
	return nil
}
