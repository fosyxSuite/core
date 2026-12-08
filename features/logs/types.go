package logs

import (
	"context"
	"time"
)

// Standaardwaarden en grenzen.
const (
	DefaultRetentionDays = 30
	DefaultMaxBytes      = int64(1) << 30 // 1 GiB voor alle .jsonl-bestanden samen
	SweepInterval        = time.Hour      // opruimronde minstens eenmaal per uur
	retentionFile        = "retention"    // per tenant: aantal dagen als tekst
	dayFileExt           = ".jsonl"
)

// LogEntry is één opgeslagen logregel. Time is UTC.
type LogEntry struct {
	Time   time.Time `json:"time"`
	Source string    `json:"source"`
	Text   string    `json:"text"`
}

// LogInput is de body van POST /api/v1/logs. Time is tekst (RFC 3339) zodat een ongeldig tijdstip een 400 geeft.
// TenantID is optioneel; als het gezet is moet het gelijk zijn aan de tenant van het request.
type LogInput struct {
	TenantID string `json:"tenant_id"`
	Time     string `json:"time"`
	Source   string `json:"source"`
	Text     string `json:"text"`
}

// LogQuery zijn de gevalideerde filters. Nul-tijd of lege tekst = geen filter.
// From is inclusief, Until exclusief, Source exact, Text een hoofdletterongevoelig deel van de tekst.
type LogQuery struct {
	From   time.Time
	Until  time.Time
	Source string
	Text   string
}

// LogList is de respons van GET /api/v1/logs: oudste regel eerst. Items is nooit nil.
type LogList struct {
	Items []LogEntry `json:"items"`
}

// FosyxLog is de leveranciersneutrale logdienst. CE: DiskLog (schijf). EE: OpenSearch met S3-archief.
// Elke fout van opslag of lezen is een fout waarvoor errors.Is(err, ErrUnavailable) geldt.
type FosyxLog interface {
	// Append bewaart de regel duurzaam voor de tenant (pas klaar na fsync). Past hij niet binnen de limiet: ErrUnavailable.
	Append(ctx context.Context, tenant string, e LogEntry) error
	// Search geeft de regels van alleen deze tenant die aan alle filters voldoen, oudste eerst. Nooit nil bij succes.
	Search(ctx context.Context, tenant string, q LogQuery) ([]LogEntry, error)
	// SetRetention stelt de bewaartermijn van de tenant in (dagen, >= 1).
	SetRetention(ctx context.Context, tenant string, days int) error
	// Sweep is één opruimronde: verwijdert regels waarvan de leeftijd op `now` >= bewaartermijn is. Geeft het aantal verwijderde regels.
	Sweep(ctx context.Context, now time.Time) (int, error)
}

// DiskConfig is de configuratie van DiskLog.
type DiskConfig struct {
	Dir         string // hoofdmap; per tenant een submap
	DefaultDays int    // bewaartermijn zonder eigen instelling
	MaxBytes    int64  // limiet op het totaal van alle .jsonl-bestanden; <= 0 = onbeperkt
}
