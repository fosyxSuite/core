package installs

import (
	"fmt"
	"sort"
	"strings"
)

// FieldError is een validatiefout met een uitleg per veld ("host: is verplicht").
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

// StepError is de fout van een mislukte installatiestap; Step is een van de Step*-constanten.
type StepError struct {
	Step string
	Err  error
}

func (e *StepError) Error() string { return fmt.Sprintf("stap '%s' mislukt: %v", e.Step, e.Err) }

func (e *StepError) Unwrap() error { return e.Err }
