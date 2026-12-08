// Command licensecheck controleert de licenties van alle afhankelijkheden tegen de allowlist.
package main

import "os"

func main() {
	os.Exit(Run(os.Args[1:], os.Stdout, os.Stderr, os.ReadFile))
}
