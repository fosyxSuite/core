package installs

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

// Statussen van een installatie.
const (
	StatusWacht   = "wacht"
	StatusBezig   = "bezig"
	StatusKlaar   = "klaar"
	StatusMislukt = "mislukt"
)

// Stappen van een installatie (de huidige stap staat in het antwoord).
const (
	StepCreate  = "container aanmaken"
	StepInstall = "installeren"
	StepStart   = "starten"
	StepHealth  = "health-check"
)

// Niveaus van een logregel.
const (
	LevelInfo  = "info"
	LevelError = "fout"
)

// Vaste instellingen.
const (
	HealthAttempts  = 10               // maximaal aantal /health-pogingen
	HealthInterval  = 3 * time.Second  // tussenpoos tussen pogingen
	PollInterval    = time.Second      // wachttijd van de werker bij een lege wachtrij
	ProbeTimeout    = 3 * time.Second  // time-out van één /health-aanroep
	RollbackTimeout = 2 * time.Minute  // maximale duur van het opruimen na een fout
	QueueKey        = "installs:queue" // Redis-lijst met installatie-id's
	ModulePort      = 8080             // poort waarop een module luistert
	DefaultCores    = 2
	DefaultMemoryMB = 1024
	DefaultDiskGB   = 8
)

// HostRef is het veld "host" van de body: een host-id (getal) of een hostnaam (tekst). Intern altijd tekst.
type HostRef string

// UnmarshalJSON accepteert een JSON-getal, een JSON-tekst of null (wordt leeg).
func (h *HostRef) UnmarshalJSON(b []byte) error {
	var v any
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.UseNumber()
	if err := dec.Decode(&v); err != nil {
		return err
	}
	switch x := v.(type) {
	case nil:
		*h = ""
	case string:
		*h = HostRef(strings.TrimSpace(x))
	case json.Number:
		*h = HostRef(x.String())
	default:
		return fmt.Errorf("host: moet een id of een naam zijn, kreeg %T", v)
	}
	return nil
}

// InstallInput is de body van POST /api/v1/modules/{naam}/install.
type InstallInput struct {
	Host   HostRef `json:"host"`
	Versie string  `json:"versie"`
}

// InstallStarted is het antwoord op POST: het installatie-id. Bestaand is true als er al een installatie wacht,
// bezig is of klaar is (dan is er geen nieuwe gemaakt).
type InstallStarted struct {
	ID       int64  `json:"id"`
	Status   string `json:"status"`
	Bestaand bool   `json:"bestaand"`
}

// LogLine is één regel van het installatielog.
type LogLine struct {
	Tijd   time.Time `json:"tijd"`
	Stap   string    `json:"stap"`
	Niveau string    `json:"niveau"` // LevelInfo of LevelError
	Tekst  string    `json:"tekst"`
}

// InstallView is het antwoord van GET /api/v1/modules/{naam}/install. Log is nooit nil.
type InstallView struct {
	ID         int64     `json:"id"`
	Module     string    `json:"module"`
	Versie     string    `json:"versie"`
	Host       int64     `json:"host"`
	Status     string    `json:"status"`
	Stap       string    `json:"stap"`
	Voortgang  int       `json:"voortgang"` // 0-100
	Log        []LogLine `json:"log"`
	Aangemaakt time.Time `json:"aangemaakt"`
	Bijgewerkt time.Time `json:"bijgewerkt"`
}

// ProvisionSpec beschrijft de container die op Proxmox gemaakt wordt.
type ProvisionSpec struct {
	Hostname    string // DNS-label, max 63 tekens, bv. fosyx-fosyxdbm
	Template    string // volledige volid, bv. local:vztmpl/fosyx-fosyxdbm-1.2.0.tar.zst
	Storage     string // opslag voor het rootfs, bv. local-lvm
	Bridge      string // netwerkbrug, bv. vmbr0
	Cores       int
	MemoryMB    int
	DiskGB      int
	Description string
}

// SpecDefaults zijn de omgevingsafhankelijke instellingen; lege velden vallen terug op local, local-lvm en vmbr0.
type SpecDefaults struct {
	TemplateStorage string
	RootfsStorage   string
	Bridge          string
}
