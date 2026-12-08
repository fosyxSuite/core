package registration

import (
	"context"
	"errors"
	"fmt"

	"fosyx-platform/features/audit"
	"fosyx-platform/features/gateway"
)

// Fouten van het component. De aanroeper (installatiestory) zet ze om naar HTTP: 401, 403, 400.
var (
	ErrUnauthorized  = errors.New("registration: not logged in")
	ErrForbidden     = errors.New("registration: admin role required")
	ErrInvalidModule = errors.New("registration: invalid module")
	// ErrNotFound: een onderdeel bestaat niet (meer); bij opruimen wordt dit genegeerd.
	ErrNotFound = errors.New("registration: not found")
)

// Namen van de koppelingen, zoals ze in foutmeldingen staan.
const (
	StepGateway    = "gateway"
	StepIdentity   = "identity"
	StepBus        = "bus"
	StepMonitoring = "monitoring"
	StepAudit      = "audit"
)

// Auditacties.
const (
	ActionRegister   = "module.register"
	ActionDeregister = "module.deregister"
	AuditEntity      = "module"
)

// DefaultTenant is de tenant voor de onderwerpen als er geen tenantlijst is.
const DefaultTenant = "default"

// TopicKinds zijn de (entiteit, actie)-paren per module en tenant: fosyx.<tenant>.<module>.<entiteit>.<actie>.
var TopicKinds = [][2]string{{"module", "started"}, {"module", "stopped"}, {"module", "health"}}

// Module is wat geregistreerd wordt. Name is klein geschreven (zie BuildModule).
type Module struct {
	Name     string
	Upstream string // bv. http://fosyxdbm:8080
	Version  string // gatewayversie, bv. v1
}

// ClientSpec is de OIDC-client met rechtenmodel in de identiteit.
type ClientSpec struct {
	ClientID string   // = modulenaam
	Roles    []string // minstens admin en user
}

// MonitorTarget is een scrape-doel voor monitoring.
type MonitorTarget struct {
	Name string
	URL  string
}

// GatewayPort beheert de route /<module>/v1. Ensure meldt of er iets nieuws is gemaakt.
type GatewayPort interface {
	Ensure(ctx context.Context, app gateway.App) (created bool, err error)
	Remove(ctx context.Context, name string) error // ErrNotFound als de route ontbreekt
}

// IdentityPort beheert de OIDC-client met rechtenmodel.
type IdentityPort interface {
	EnsureClient(ctx context.Context, c ClientSpec) (created bool, err error)
	RemoveClient(ctx context.Context, clientID string) error // ErrNotFound als hij ontbreekt
}

// BusPort beheert onderwerpen op de berichtenbus.
type BusPort interface {
	EnsureTopics(ctx context.Context, topics []string) (created []string, err error)
	RemoveTopics(ctx context.Context, topics []string) error // ErrNotFound als geen enkel onderwerp bestond
}

// MonitorPort beheert het monitoringdoel.
type MonitorPort interface {
	EnsureTarget(ctx context.Context, t MonitorTarget) (created bool, err error)
	RemoveTarget(ctx context.Context, name string) error // ErrNotFound als het doel ontbreekt
}

// Step is één registratiestap. Do geeft een undo terug als de stap iets nieuws maakte (anders nil).
type Step struct {
	Name string
	Do   func(ctx context.Context) (undo func(ctx context.Context) error, err error)
}

// CleanupStep is één opruimstap.
type CleanupStep struct {
	Name string
	Do   func(ctx context.Context) error
}

// StepFailure is de fout van een mislukte koppeling; Step is de naam (gateway, identity, bus, monitoring, audit).
type StepFailure struct {
	Step string
	Err  error
}

func (e *StepFailure) Error() string {
	return fmt.Sprintf("koppeling %s mislukt: %v", e.Step, e.Err)
}

func (e *StepFailure) Unwrap() error { return e.Err }

// Registrar voert Register en Deregister uit met de vier koppelingen en de audit-dienst.
type Registrar struct {
	Gateway  GatewayPort
	Identity IdentityPort
	Bus      BusPort
	Monitor  MonitorPort
	Audit    audit.AuditLogger // mag nil zijn (dan geen auditregel)
	Tenants  func(ctx context.Context) ([]string, error)
}
