package sqlconsole

import (
	"sync"
	"time"

	"fosyx-platform/platform"
)

type live struct {
	info SessionInfo
	ex   Executor
	last time.Time
}

// Registry houdt de open sessies (en hun pools) bij. Een sessie is van één gebruiker binnen één tenant.
type Registry struct {
	mu sync.Mutex
	m  map[string]*live
}

// NewRegistry maakt een lege registry.
func NewRegistry() *Registry { return &Registry{m: map[string]*live{}} }

// Add registreert een sessie.
func (r *Registry) Add(info SessionInfo, ex Executor, now time.Time) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.m[info.ID] = &live{info: info, ex: ex, last: now}
}

func owns(info SessionInfo, who platform.Principal) bool {
	return info.UserID == who.ID && info.TenantID == who.TenantID
}

// Touch geeft de sessie van deze gebruiker en markeert hem als gebruikt.
func (r *Registry) Touch(id string, who platform.Principal, now time.Time) (SessionInfo, Executor, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	s, ok := r.m[id]
	if !ok || !owns(s.info, who) {
		return SessionInfo{}, nil, false
	}
	s.last = now
	return s.info, s.ex, true
}

// Close sluit de sessie van deze gebruiker; onbekend of van een ander = niets doen (false).
func (r *Registry) Close(id string, who platform.Principal) (SessionInfo, bool) {
	r.mu.Lock()
	s, ok := r.m[id]
	if !ok || !owns(s.info, who) {
		r.mu.Unlock()
		return SessionInfo{}, false
	}
	delete(r.m, id)
	r.mu.Unlock()
	_ = s.ex.Close()
	return s.info, true
}

// Sweep sluit sessies die langer dan ttl niet gebruikt zijn en geeft het aantal.
func (r *Registry) Sweep(now time.Time, ttl time.Duration) int {
	r.mu.Lock()
	var old []*live
	for id, s := range r.m {
		if now.Sub(s.last) > ttl {
			old = append(old, s)
			delete(r.m, id)
		}
	}
	r.mu.Unlock()
	for _, s := range old {
		_ = s.ex.Close()
	}
	return len(old)
}
