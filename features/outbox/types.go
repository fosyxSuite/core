package outbox

import (
	"context"
	"errors"
	"time"
)

// Status van een outbox-item.
type Status string

const (
	StatusPending Status = "pending"
	StatusSent    Status = "sent"
	StatusDead    Status = "dead"
)

// MaxPayload is de maximale grootte van een payload in bytes.
const MaxPayload = 1 << 20

var (
	// ErrDuplicate: er bestaat al een item met dit id in deze tenant.
	ErrDuplicate = errors.New("outbox: duplicate item id")
	// ErrInvalid: ongeldige invoer bij Writer.Add.
	ErrInvalid = errors.New("outbox: invalid input")
)

// Item is één te publiceren event. ID is een UUIDv7 als tekst en wordt ook het event-id op de bus.
type Item struct {
	ID        string    `json:"id"`
	TenantID  string    `json:"tenant_id"`
	Topic     string    `json:"topic"`
	Payload   []byte    `json:"payload"`
	Status    Status    `json:"status"`
	Attempts  int       `json:"attempts"`
	NextAt    time.Time `json:"next_at"`
	CreatedAt time.Time `json:"created_at"`
}

// Counts zijn de tellers van één tenant.
type Counts struct {
	Pending int64 `json:"pending"`
	Sent    int64 `json:"sent"`
	Dead    int64 `json:"dead"`
}

// StatsView is het antwoord van GET /api/v1/outbox/stats.
type StatsView struct {
	TenantID string `json:"tenant_id"`
	Pending  int64  `json:"pending"`
	Sent     int64  `json:"sent"`
	Dead     int64  `json:"dead"`
}

// Config stuurt de Dispatcher.
type Config struct {
	MaxAttempts int           // na zoveel mislukte pogingen wordt een item dead
	BaseDelay   time.Duration // wachttijd na de eerste mislukking
	MaxDelay    time.Duration // bovengrens van de wachttijd
	BatchSize   int           // maximaal aantal items per tenant per RunOnce
}

// Bus publiceert een event. eventID is het Item.ID (bij herhaling ongewijzigd).
type Bus interface {
	Publish(ctx context.Context, topic, eventID string, payload []byte) error
}

// Outbox is de opslag van items. Elke methode werkt binnen één tenant.
type Outbox interface {
	// Enqueue bewaart een nieuw pending item; ErrDuplicate bij een bestaand id in die tenant.
	Enqueue(ctx context.Context, it Item) error
	// Due geeft maximaal limit pending items die aan de beurt zijn, oudste NextAt eerst, dan id.
	Due(ctx context.Context, tenant string, now time.Time, limit int) ([]Item, error)
	// Update vervangt een bestaand item en past de tellers aan; ErrNotFound als het niet bestaat.
	Update(ctx context.Context, it Item) error
	// Counts geeft de tellers van de tenant (nullen als er niets is).
	Counts(ctx context.Context, tenant string) (Counts, error)
	// Tenants geeft de tenants die items hebben, gesorteerd.
	Tenants(ctx context.Context) ([]string, error)
}
