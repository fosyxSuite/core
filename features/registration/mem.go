package registration

import (
	"context"
	"sync"
)

// In-memory adapters voor identiteit, bus en monitoring: bruikbaar in de CE zolang er geen echte koppeling is
// (Keycloak, NATS, Prometheus) en als nep in unit-tests. FailEnsure/FailRemove laten de koppeling mislukken.

// MemIdentity is een IdentityPort in het geheugen.
type MemIdentity struct {
	mu                     sync.Mutex
	Clients                map[string]ClientSpec
	FailEnsure, FailRemove error
}

// NewMemIdentity maakt een lege MemIdentity.
func NewMemIdentity() *MemIdentity { return &MemIdentity{Clients: map[string]ClientSpec{}} }

func (m *MemIdentity) EnsureClient(_ context.Context, c ClientSpec) (bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.FailEnsure != nil {
		return false, m.FailEnsure
	}
	if _, ok := m.Clients[c.ClientID]; ok {
		return false, nil
	}
	m.Clients[c.ClientID] = c
	return true, nil
}

func (m *MemIdentity) RemoveClient(_ context.Context, id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.FailRemove != nil {
		return m.FailRemove
	}
	if _, ok := m.Clients[id]; !ok {
		return ErrNotFound
	}
	delete(m.Clients, id)
	return nil
}

// MemBus is een BusPort in het geheugen.
type MemBus struct {
	mu                     sync.Mutex
	Topics                 map[string]bool
	FailEnsure, FailRemove error
}

// NewMemBus maakt een lege MemBus.
func NewMemBus() *MemBus { return &MemBus{Topics: map[string]bool{}} }

func (m *MemBus) EnsureTopics(_ context.Context, topics []string) ([]string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.FailEnsure != nil {
		return nil, m.FailEnsure
	}
	var made []string
	for _, t := range topics {
		if !m.Topics[t] {
			m.Topics[t] = true
			made = append(made, t)
		}
	}
	return made, nil
}

func (m *MemBus) RemoveTopics(_ context.Context, topics []string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.FailRemove != nil {
		return m.FailRemove
	}
	found := false
	for _, t := range topics {
		if m.Topics[t] {
			found = true
			delete(m.Topics, t)
		}
	}
	if !found {
		return ErrNotFound
	}
	return nil
}

// MemMonitor is een MonitorPort in het geheugen.
type MemMonitor struct {
	mu                     sync.Mutex
	Targets                map[string]MonitorTarget
	FailEnsure, FailRemove error
}

// NewMemMonitor maakt een lege MemMonitor.
func NewMemMonitor() *MemMonitor { return &MemMonitor{Targets: map[string]MonitorTarget{}} }

func (m *MemMonitor) EnsureTarget(_ context.Context, t MonitorTarget) (bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.FailEnsure != nil {
		return false, m.FailEnsure
	}
	if _, ok := m.Targets[t.Name]; ok {
		return false, nil
	}
	m.Targets[t.Name] = t
	return true, nil
}

func (m *MemMonitor) RemoveTarget(_ context.Context, name string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.FailRemove != nil {
		return m.FailRemove
	}
	if _, ok := m.Targets[name]; !ok {
		return ErrNotFound
	}
	delete(m.Targets, name)
	return nil
}
