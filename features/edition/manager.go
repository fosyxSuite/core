package edition

import (
	"context"
	"sync"
	"time"

	"fosyx-platform/features/license"
)

// Manager houdt de editie van één node in het geheugen bij. Veilig voor gelijktijdig gebruik.
type Manager struct {
	mu      sync.Mutex
	nodeID  string
	members ClusterMembership
	now     func() time.Time
	payload *license.Payload
	cluster bool
}

// NewManager maakt een manager in CE-toestand.
func NewManager(nodeID string, members ClusterMembership, now func() time.Time) *Manager {
	return &Manager{nodeID: nodeID, members: members, now: now}
}

// State geeft een kopie van de huidige toestand.
func (m *Manager) State() State {
	m.mu.Lock()
	defer m.mu.Unlock()
	st := State{ClusterMode: m.cluster}
	if m.payload != nil {
		cp := *m.payload
		st.Payload = &cp
	}
	return st
}

// Activate zet de editie op EE met een al gecontroleerde payload en probeert direct aan het cluster mee te doen.
// Wordt de node niet toegelaten (max_nodes bereikt), dan blijft het EE met ClusterMode false (standalone).
func (m *Manager) Activate(ctx context.Context, p license.Payload) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	cp := p
	m.payload = &cp
	return m.joinLocked(ctx)
}

// Tick is de heartbeat: bij een verlopen sleutel terug naar CE (en de node verlaat het cluster), anders opnieuw
// aanmelden (een standalone node probeert zo opnieuw een plek te krijgen). Zonder sleutel gebeurt niets.
func (m *Manager) Tick(ctx context.Context) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.payload == nil {
		return nil
	}
	if !m.now().Before(m.payload.ExpiresAt) {
		m.payload = nil
		m.cluster = false
		return m.members.Leave(ctx, m.nodeID)
	}
	return m.joinLocked(ctx)
}

// joinLocked telt de actieve nodes en meldt deze node aan als AdmitNode het toestaat. Bij een fout draait de node
// standalone. De aanroeper houdt m.mu vast.
func (m *Manager) joinLocked(ctx context.Context) error {
	m.cluster = false
	active, err := m.members.Active(ctx)
	if err != nil {
		return err
	}
	if !AdmitNode(active, m.nodeID, m.payload.MaxNodes) {
		return nil
	}
	if err := m.members.Register(ctx, m.nodeID); err != nil {
		return err
	}
	m.cluster = true
	return nil
}
