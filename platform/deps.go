package platform

import (
	"os"
	"sync"
	"time"

	"github.com/jmoiron/sqlx"
)

// Config komt uit omgevingsvariabelen.
type Config struct {
	Port      string
	DBDSN     string
	JWTSecret string
	DataDir   string
	RedisURL  string
}

// LoadConfig leest PORT, DB_DSN, JWT_SECRET, DATA_DIR en REDIS_URL (PORT standaard 8080).
func LoadConfig() Config {
	c := Config{
		Port:      os.Getenv("PORT"),
		DBDSN:     os.Getenv("DB_DSN"),
		JWTSecret: os.Getenv("JWT_SECRET"),
		DataDir:   os.Getenv("DATA_DIR"),
		RedisURL:  os.Getenv("REDIS_URL"),
	}
	if c.Port == "" {
		c.Port = "8080"
	}
	return c
}

// Deps zijn de gedeelde afhankelijkheden van alle features.
// KV is de sleutel-waardeopslag (Redis in productie, MemoryKV in tests).
type Deps struct {
	DB     *sqlx.DB
	Now    func() time.Time
	Events *Broker
	Auth   *Auth
	KV     KeyValueStore
}

// Broker is een eenvoudige in-memory berichtenbus.
type Broker struct {
	mu     sync.Mutex
	buffer int
	subs   []chan any
}

// NewBroker maakt een broker; buffer is de kanaalgrootte per abonnee.
func NewBroker(buffer int) *Broker { return &Broker{buffer: buffer} }

// Subscribe geeft een kanaal met alle volgende events.
func (b *Broker) Subscribe() <-chan any {
	ch := make(chan any, b.buffer)
	b.mu.Lock()
	b.subs = append(b.subs, ch)
	b.mu.Unlock()
	return ch
}

// Publish stuurt v naar alle abonnees; een vol kanaal wordt overgeslagen.
func (b *Broker) Publish(v any) {
	b.mu.Lock()
	defer b.mu.Unlock()
	for _, ch := range b.subs {
		select {
		case ch <- v:
		default:
		}
	}
}
