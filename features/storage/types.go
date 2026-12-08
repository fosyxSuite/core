package storage

import (
	"context"
	"errors"
	"io"
	"time"
)

var (
	// ErrNietGevonden: onbekend pad, onbekende versie, of object van een andere tenant.
	ErrNietGevonden = errors.New("storage: niet gevonden")
	// ErrOngeldigPad: leeg, '..', absoluut, > MaxPathLen tekens of NUL-teken (ook voor een ongeldige tenant-id).
	ErrOngeldigPad = errors.New("storage: ongeldig pad")
)

const (
	MaxPathLen   = 512
	DefaultLimit = 50
	MaxLimit     = 1000
)

// ObjectInfo is de metadata van één versie van een object.
type ObjectInfo struct {
	Path        string    `json:"pad"`
	Version     int       `json:"versie"`
	Size        int64     `json:"grootte"`
	SHA256      string    `json:"sha256"`
	ContentType string    `json:"content_type"`
	CreatedAt   time.Time `json:"created_at"`
}

// ListResult is een pagina objecten (de nieuwste versie van elk object).
type ListResult struct {
	Items  []ObjectInfo `json:"items"`
	Total  int          `json:"total"`
	Limit  int          `json:"limit"`
	Offset int          `json:"offset"`
}

// Storage is de leveranciersneutrale objectopslag. Alle bewerkingen zijn per tenant.
type Storage interface {
	// Put slaat body op als nieuwe versie (1, 2, …) van path. Boven het quotum van de tenant: ErrQuotumVol, niets bewaard.
	Put(ctx context.Context, tenant, path string, body io.Reader, contentType string) (ObjectInfo, error)
	// Get geeft de inhoud; version 0 = nieuwste. Onbekend: ErrNietGevonden.
	Get(ctx context.Context, tenant, path string, version int) (io.ReadCloser, ObjectInfo, error)
	// Delete verwijdert alle versies (version 0) of alleen die versie. Onbekend: ErrNietGevonden.
	Delete(ctx context.Context, tenant, path string, version int) error
	// List geeft objecten van de tenant met prefix, gesorteerd op pad.
	List(ctx context.Context, tenant, prefix string, limit, offset int) (ListResult, error)
	// Versions geeft alle versies van één object, oplopend op versie. Onbekend: ErrNietGevonden.
	Versions(ctx context.Context, tenant, path string) ([]ObjectInfo, error)
	// Usage geeft de bytes van alle versies van alleen deze tenant en het geldende quotum.
	Usage(ctx context.Context, tenant string) (Usage, error)
	// SetQuota stelt het quotum (bytes) van één tenant in; bytes <= 0 verwijdert de override (standaardquotum geldt).
	SetQuota(tenant string, bytes int64) error
}
