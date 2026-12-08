package monitoring

import (
	"encoding/json"
	"fosyx-platform/features/events"
	"fosyx-platform/features/hosts"
	"math"
	"strings"
)

// ContainerState zet een Proxmox-status om naar ContainerRunning, ContainerStopped of ContainerUnknown.
// Getrimd en hoofdletterongevoelig: "running" -> running; "stopped" en "paused" -> stopped; al het andere
// (ook leeg) -> unknown.
func ContainerState(status string) string {
	switch strings.ToLower(strings.TrimSpace(status)) {
	case "running":
		return ContainerRunning
	case "stopped", "paused":
		return ContainerStopped
	default:
		return ContainerUnknown
	}
}

// HealthState normaliseert een meting: getrimd en hoofdletterongevoelig "healthy" -> HealthHealthy,
// "unhealthy" -> HealthUnhealthy, al het andere (ook leeg) -> HealthUnknown.
func HealthState(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case HealthHealthy:
		return HealthHealthy
	case HealthUnhealthy:
		return HealthUnhealthy
	default:
		return HealthUnknown
	}
}

// ClampPercent begrenst p op 0..100 en rondt af op 1 decimaal; NaN geeft 0.
func ClampPercent(p float64) float64 {
	if math.IsNaN(p) || p <= 0 {
		return 0
	}
	if p >= 100 {
		return 100
	}
	return math.Round(p*10) / 10
}

// FindModule zoekt de module met naam name (hoofdletterongevoelig, getrimd) in mods.
func FindModule(mods []ModuleRef, name string) (ModuleRef, bool) {
	want := strings.TrimSpace(name)
	for _, m := range mods {
		if strings.EqualFold(m.Name, want) {
			return m, true
		}
	}
	return ModuleRef{}, false
}

// IsUnhealthy: true als health == HealthUnhealthy, of als shouldRun true is en container niet ContainerRunning is
// (ook ContainerUnknown). Anders false (bv. een gestopte container die niet hoeft te draaien, of gezondheid onbekend).
func IsUnhealthy(container, health string, shouldRun bool) bool {
	if health == HealthUnhealthy {
		return true
	}
	return shouldRun && container != ContainerRunning
}

// BuildAppStatus maakt de regel voor container c. m is de geregistreerde module of nil (niet geregistreerd);
// health is de ruwe meting en wordt genegeerd (HealthUnknown) als m nil is. Velden: Naam = c.Name,
// Containerstatus = ContainerState(c.Status), Gezondheid = HealthState(health), CPUProcent = ClampPercent(c.CPUPct),
// Geheugen*/Schijf* uit MemUsed, MemTotal, DiskUsed, DiskTotal, Versie = m.Version (leeg als m nil),
// NietGezond = IsUnhealthy(containerstatus, gezondheid, m != nil).
func BuildAppStatus(c hosts.Container, m *ModuleRef, health string) AppStatus {
	gezondheid := HealthUnknown
	versie := ""
	if m != nil {
		gezondheid = HealthState(health)
		versie = m.Version
	}
	containerstatus := ContainerState(c.Status)
	return AppStatus{
		Naam:             c.Name,
		Containerstatus:  containerstatus,
		Gezondheid:       gezondheid,
		CPUProcent:       ClampPercent(c.CPUPct),
		GeheugenGebruikt: c.MemUsed,
		GeheugenTotaal:   c.MemTotal,
		SchijfGebruikt:   c.DiskUsed,
		SchijfTotaal:     c.DiskTotal,
		Versie:           versie,
		NietGezond:       IsUnhealthy(containerstatus, gezondheid, m != nil),
	}
}

// Transition bepaalt of er een event moet komen. hadPrev: er is een vorige meting; prevHealthy: die was gezond;
// nowUnhealthy: de nieuwe meting is niet gezond. Geeft ActionUnhealthy als nowUnhealthy en (geen vorige meting of
// vorige gezond); ActionRecovered als niet nowUnhealthy en er een vorige, niet-gezonde meting was; anders "".
func Transition(hadPrev, prevHealthy, nowUnhealthy bool) string {
	if nowUnhealthy {
		if !hadPrev || prevHealthy {
			return ActionUnhealthy
		}
		return ""
	}
	if hadPrev && !prevHealthy {
		return ActionRecovered
	}
	return ""
}

// BuildChangeMessage maakt onderwerp en CloudEvent-JSON voor ch. Tenant: ch.Tenant als events.ValidToken, anders
// DefaultTenant. Topic = events.BuildTopic{Tenant, TopicApp, TopicEntity, actie} met actie ActionUnhealthy als
// ch.New == HealthUnhealthy, anders ActionRecovered. Event via events.NewEvent met Source EventSource, Type
// "com.fosyx.core.monitoring."+actie, Subject ch.App, TenantID de gekozen tenant, Data = JSON van ChangeData
// (Host, Applicatie = ch.App, Tenant, Versie, OudeStatus = ch.Old, NieuweStatus = ch.New, Tijdstip = ch.At), tijd ch.At,
// id = het meegegeven id. Daarna events.MarshalEvent. Fouten teruggeven.
func BuildChangeMessage(ch StatusChange, id string) (topic string, payload []byte, err error) {
	tenant := ch.Tenant
	if !events.ValidToken(tenant) {
		tenant = DefaultTenant
	}

	action := ActionRecovered
	if ch.New == HealthUnhealthy {
		action = ActionUnhealthy
	}

	topic, err = events.BuildTopic(events.Topic{
		Tenant: tenant,
		App:    TopicApp,
		Entity: TopicEntity,
		Action: action,
	})
	if err != nil {
		return "", nil, err
	}

	data, err := json.Marshal(ChangeData{
		Host:         ch.Host,
		Applicatie:   ch.App,
		Tenant:       tenant,
		Versie:       ch.Versie,
		OudeStatus:   ch.Old,
		NieuweStatus: ch.New,
		Tijdstip:     ch.At,
	})
	if err != nil {
		return "", nil, err
	}

	e, err := events.NewEvent(events.NewEventInput{
		Source:   EventSource,
		Type:     "com.fosyx.core.monitoring." + action,
		Subject:  ch.App,
		TenantID: tenant,
		Data:     data,
	}, ch.At, id)
	if err != nil {
		return "", nil, err
	}

	payload, err = events.MarshalEvent(e)
	if err != nil {
		return "", nil, err
	}
	return topic, payload, nil
}
