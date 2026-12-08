package hosttoken

import (
	"sort"
	"strings"
)

// FieldError is een validatiefout met uitleg per veld. errors.Is(err, ErrValidation) is true (400).
type FieldError struct {
	Fields map[string]string
}

func (e FieldError) Error() string {
	keys := make([]string, 0, len(e.Fields))
	for k := range e.Fields {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		parts = append(parts, k+": "+e.Fields[k])
	}
	return strings.Join(parts, "; ")
}

// Is laat errors.Is(e, ErrValidation) slagen.
func (e FieldError) Is(target error) bool { return target == ErrValidation }

// CertError meldt een niet-vertrouwd certificaat met zijn SHA-256-vingerafdruk (hoofdletters, dubbele punten).
// errors.Is(err, ErrCertUntrusted) is true. De tekst bevat bewust NIET de vaste spec-tekst, zodat de
// vingerafdruk in het antwoord blijft staan.
type CertError struct {
	Fingerprint string
}

func (e CertError) Error() string {
	return "certificaat_onbekend: Proxmox gebruikt een certificaat dat niet is vertrouwd (bv. zelfondertekend). SHA-256-vingerafdruk: " + e.Fingerprint
}

// Is laat errors.Is(e, ErrCertUntrusted) slagen.
func (e CertError) Is(target error) bool { return target == ErrCertUntrusted }
