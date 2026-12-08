package licensecheck

// Class is de beleidsklasse van een licentie.
type Class string

const (
	ClassAllowed Class = "allowed"
	ClassBlocked Class = "blocked"
	ClassUnknown Class = "unknown"
)

// Uitkomsten in de tabel.
const (
	VerdictOK        = "OK"
	VerdictBlocked   = "GEBLOKKEERD"
	VerdictUnknown   = "ONBEKEND"
	VerdictException = "UITZONDERING"
)

// Bronnen van een afhankelijkheid.
const (
	SourceGo    = "go"
	SourceNPM   = "npm"
	SourceImage = "image"
)

// AllowedLicenses zijn de toegestane SPDX-identifiers.
var AllowedLicenses = []string{"MIT", "BSD-2-Clause", "BSD-3-Clause", "Apache-2.0", "ISC", "0BSD", "Zlib", "PostgreSQL", "Unlicense", "CC0-1.0"}

// Dependency is één module, pakket of image met zijn gevonden licentie (SPDX-tekst of expressie; leeg = niet gevonden).
type Dependency struct {
	Module  string
	Version string
	License string
	Source  string
}

// Exception is een toegestane afwijking; Reason en Date zijn verplicht.
type Exception struct {
	Module string `json:"module"`
	Reason string `json:"reason"`
	Date   string `json:"date"`
}

// Config is de inhoud van licenses.json.
type Config struct {
	Exceptions []Exception `json:"exceptions"`
}

// Result is de beoordeling van één afhankelijkheid.
type Result struct {
	Dep     Dependency
	Class   Class
	Verdict string
	Note    string // bij een uitzondering: reden en datum
}
