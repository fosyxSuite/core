package gateway

import (
	"sort"
	"strings"
)

// FieldError is een validatiefout met een uitleg per veld ("name: must contain ...").
// errors.Is(err, ErrValidation) is true (400).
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
