package main

// Uitkomsten per afhankelijkheid.
const (
	StatusAllowed   = "toegestaan"
	StatusBlocked   = "geblokkeerd"
	StatusUnknown   = "onbekend"
	StatusException = "uitzondering"
)

// Allowlist is de lijst toegestane SPDX-identifiers.
var Allowlist = []string{
	"MIT", "BSD-2-Clause", "BSD-3-Clause", "Apache-2.0", "ISC",
	"0BSD", "Zlib", "PostgreSQL", "Unlicense", "CC0-1.0",
}

// Dep is één afhankelijkheid. Ecosystem: "go", "npm" of "container" (of wat de SBOM meldt).
type Dep struct {
	Name      string
	Version   string
	Ecosystem string
	License   string // SPDX-identifier of expressie; leeg = niet gevonden
}

// Exception staat een module toe ondanks zijn licentie.
type Exception struct {
	Module string
	Reason string
	Date   string // JJJJ-MM-DD
}

// Config is de inhoud van config/licenses.yaml.
type Config struct {
	Exceptions []Exception
}

// Result is de uitkomst voor één Dep.
type Result struct {
	Dep    Dep
	Status string
	Note   string // bij uitzondering: reden en datum
}
