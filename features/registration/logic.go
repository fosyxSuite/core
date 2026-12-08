package registration

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"

	"fosyx-platform/features/events"
	"fosyx-platform/features/gateway"
	"fosyx-platform/features/modules"
	"fosyx-platform/platform"
)

// NormalizeName geeft de modulenaam zonder spaties aan de randen en in kleine letters:
// " FosyxDBM " -> "fosyxdbm".
func NormalizeName(s string) string {
	return strings.ToLower(strings.TrimSpace(s))
}

// BuildModule maakt een Module uit een catalogusregel (entry.Naam via NormalizeName) en de upstream-URL.
// Version is "v1". Controleer met gateway.ValidateAppInput(gateway.AppInput{Name, Upstream, Version}); bij fouten
// return Module{}, fmt.Errorf("%w: %s", ErrInvalidModule, FormatFieldErrors) met de veldnamen en meldingen (sorteer op veldnaam).
// De upstream wordt genormaliseerd met gateway.NormalizeApp: "http://fosyxdbm:8080/" -> "http://fosyxdbm:8080".
func BuildModule(entry modules.CatalogEntry, upstream string) (Module, error) {
	in := gateway.AppInput{
		Name:     NormalizeName(entry.Naam),
		Upstream: upstream,
		Version:  "v1",
	}
	if errs := gateway.ValidateAppInput(in); len(errs) > 0 {
		return Module{}, fmt.Errorf("%w: %s", ErrInvalidModule, formatFieldErrors(errs))
	}
	app := gateway.NormalizeApp(in)
	return Module{Name: app.Name, Upstream: app.Upstream, Version: app.Version}, nil
}

func formatFieldErrors(fields map[string]string) string {
	keys := make([]string, 0, len(fields))
	for k := range fields {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	parts := make([]string, len(keys))
	for i, k := range keys {
		parts[i] = k + ": " + fields[k]
	}
	return strings.Join(parts, "; ")
}

// ClientFor geeft ClientSpec{ClientID: m.Name, Roles: ["admin", "user"]}.
func ClientFor(m Module) ClientSpec {
	return ClientSpec{
		ClientID: m.Name,
		Roles:    []string{"admin", "user"},
	}
}

// TargetFor geeft MonitorTarget{Name: m.Name, URL: m.Upstream + "/metrics"}.
func TargetFor(m Module) MonitorTarget {
	return MonitorTarget{
		Name: m.Name,
		URL:  m.Upstream + "/metrics",
	}
}

// TopicsFor geeft alle onderwerpen van de module: voor elke tenant en elk paar in TopicKinds
// events.BuildTopic(events.Topic{Tenant, App: name, Entity, Action}). Geen tenants: DefaultTenant. Dubbele tenants tellen
// één keer. Resultaat gesorteerd (alfabetisch), zonder dubbelen. Een ongeldig deel geeft de fout van BuildTopic (omvat events.ErrInvalid).
func TopicsFor(name string, tenants []string) ([]string, error) {
	// dedupe tenants
	tenantSet := make(map[string]struct{})
	if len(tenants) == 0 {
		tenantSet[DefaultTenant] = struct{}{}
	} else {
		for _, t := range tenants {
			tenantSet[t] = struct{}{}
		}
	}

	// build topics
	topics := make([]string, 0, len(tenantSet)*len(TopicKinds))
	for t := range tenantSet {
		for _, pair := range TopicKinds {
			topic, err := events.BuildTopic(events.Topic{
				Tenant: t,
				App:    name,
				Entity: pair[0],
				Action: pair[1],
			})
			if err != nil {
				return nil, err
			}
			topics = append(topics, topic)
		}
	}

	// dedupe topics (just in case)
	topicSet := make(map[string]struct{})
	unique := make([]string, 0, len(topics))
	for _, tp := range topics {
		if _, ok := topicSet[tp]; !ok {
			topicSet[tp] = struct{}{}
			unique = append(unique, tp)
		}
	}

	sort.Strings(unique)
	return unique, nil
}

// RequireAdmin: who.Username leeg -> ErrUnauthorized; who.Role != "admin" -> ErrForbidden; anders nil.
func RequireAdmin(who platform.Principal) error {
	if who.Username == "" {
		return ErrUnauthorized
	}
	if who.Role != "admin" {
		return ErrForbidden
	}
	return nil
}

// RunSteps voert de stappen in volgorde uit. Mislukt stap i, dan roept hij de undo's van de stappen 0..i-1 aan in
// omgekeerde volgorde (nil-undo's overslaan; fouten van undo's negeren) en geeft &StepFailure{Step: naam, Err: err}.
// Alles gelukt: nil. Een stap die zelf al een *StepFailure teruggeeft wordt niet nogmaals verpakt.
func RunSteps(ctx context.Context, steps []Step) error {
	var undos []func(context.Context) error
	for _, step := range steps {
		undo, err := step.Do(ctx)
		if err != nil {
			// Rollback eerder uitgevoerde stappen in omgekeerde volgorde
			for i := len(undos) - 1; i >= 0; i-- {
				if undos[i] != nil {
					_ = undos[i](ctx)
				}
			}
			// Als de fout al een StepFailure is, retourneer die direct
			var sf *StepFailure
			if errors.As(err, &sf) {
				return err
			}
			return &StepFailure{Step: step.Name, Err: err}
		}
		if undo != nil {
			undos = append(undos, undo)
		}
	}
	return nil
}

// RunCleanup voert ALLE stappen uit, ook na een fout. Een fout die errors.Is(err, ErrNotFound) is wordt genegeerd.
// Andere fouten worden per stap verpakt als &StepFailure{Step, Err} en met errors.Join teruggegeven; geen fouten: nil.
func RunCleanup(ctx context.Context, steps []CleanupStep) error {
	var errs []error
	for _, step := range steps {
		if err := step.Do(ctx); err != nil {
			if errors.Is(err, ErrNotFound) {
				// ignore not found errors
				continue
			}
			errs = append(errs, &StepFailure{Step: step.Name, Err: err})
		}
	}
	if len(errs) == 0 {
		return nil
	}
	return errors.Join(errs...)
}
