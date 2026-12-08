// Command fosyx-license geeft Fosyx-licentiesleutels uit en controleert ze (offline, Ed25519).
//
//	fosyx-license keygen [--private-key priv.pem] [--public-key pub.pem]
//	fosyx-license issue --customer X --expires YYYY-MM-DD --max-nodes N --private-key priv.pem
//	fosyx-license verify --key <sleutel> [--public-key pub.pem]
//
// Foutmeldingen gaan naar stderr met een exit-code ongelijk aan 0.
package main

import (
	"crypto/rand"
	"os"
	"time"

	"fosyx-platform/features/license"
)

// createExclusive schrijft een nieuw bestand en weigert een bestaand bestand te overschrijven.
func createExclusive(name string, data []byte, perm os.FileMode) error {
	f, err := os.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, perm)
	if err != nil {
		return err
	}
	if _, err := f.Write(data); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

func main() {
	env := license.CLIEnv{
		Stdout:    os.Stdout,
		Stderr:    os.Stderr,
		Now:       time.Now,
		Rand:      rand.Reader,
		Getenv:    os.Getenv,
		ReadFile:  os.ReadFile,
		WriteFile: createExclusive,
	}
	os.Exit(license.RunCLI(os.Args[1:], env))
}
