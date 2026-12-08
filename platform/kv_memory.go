package platform

import (
	"context"
	"strconv"
	"sync"
	"time"
)

type memEntry struct {
	str    string
	list   []string
	isList bool
	exp    time.Time // nul = geen vervaltijd
}

// MemoryKV is de in-memory nep-implementatie van KeyValueStore voor unit-tests.
// De klok is injecteerbaar zodat TTL deterministisch te testen is.
type MemoryKV struct {
	mu   sync.Mutex
	now  func() time.Time
	data map[string]*memEntry
}

// NewMemoryKV maakt een lege opslag; now bepaalt wanneer sleutels verlopen.
func NewMemoryKV(now func() time.Time) *MemoryKV {
	return &MemoryKV{now: now, data: map[string]*memEntry{}}
}

// live geeft de niet-verlopen entry (verlopen entries worden verwijderd). Aanroeper houdt m.mu vast.
func (m *MemoryKV) live(key string) *memEntry {
	e, ok := m.data[key]
	if !ok {
		return nil
	}
	if !e.exp.IsZero() && !m.now().Before(e.exp) {
		delete(m.data, key)
		return nil
	}
	return e
}

func (m *MemoryKV) Get(_ context.Context, key string) (string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	e := m.live(key)
	if e == nil {
		return "", ErrKeyNotFound
	}
	if e.isList {
		return "", ErrWrongType
	}
	return e.str, nil
}

func (m *MemoryKV) Set(_ context.Context, key, value string, ttl time.Duration) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	e := &memEntry{str: value}
	if ttl > 0 {
		e.exp = m.now().Add(ttl)
	}
	m.data[key] = e
	return nil
}

func (m *MemoryKV) Delete(_ context.Context, keys ...string) (int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	n := 0
	for _, k := range keys {
		if m.live(k) != nil {
			delete(m.data, k)
			n++
		}
	}
	return n, nil
}

func (m *MemoryKV) Incr(_ context.Context, key string) (int64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	e := m.live(key)
	if e == nil {
		e = &memEntry{str: "0"}
		m.data[key] = e
	}
	if e.isList {
		return 0, ErrWrongType
	}
	v, err := strconv.ParseInt(e.str, 10, 64)
	if err != nil {
		return 0, ErrNotInteger
	}
	v++
	e.str = strconv.FormatInt(v, 10)
	return v, nil
}

func (m *MemoryKV) Expire(_ context.Context, key string, ttl time.Duration) (bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	e := m.live(key)
	if e == nil {
		return false, nil
	}
	if ttl <= 0 {
		delete(m.data, key)
		return true, nil
	}
	e.exp = m.now().Add(ttl)
	return true, nil
}

// listFor geeft de lijst-entry (maakt hem aan als create). Aanroeper houdt m.mu vast.
func (m *MemoryKV) listFor(key string, create bool) (*memEntry, error) {
	e := m.live(key)
	if e == nil {
		if !create {
			return nil, nil
		}
		e = &memEntry{isList: true}
		m.data[key] = e
	}
	if !e.isList {
		return nil, ErrWrongType
	}
	return e, nil
}

func (m *MemoryKV) LPush(_ context.Context, key string, values ...string) (int64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	e, err := m.listFor(key, true)
	if err != nil {
		return 0, err
	}
	for _, v := range values {
		e.list = append([]string{v}, e.list...)
	}
	return int64(len(e.list)), nil
}

func (m *MemoryKV) RPush(_ context.Context, key string, values ...string) (int64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	e, err := m.listFor(key, true)
	if err != nil {
		return 0, err
	}
	e.list = append(e.list, values...)
	return int64(len(e.list)), nil
}

func (m *MemoryKV) pop(key string, front bool) (string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	e, err := m.listFor(key, false)
	if err != nil {
		return "", err
	}
	if e == nil || len(e.list) == 0 {
		return "", ErrKeyNotFound
	}
	var v string
	if front {
		v, e.list = e.list[0], e.list[1:]
	} else {
		v, e.list = e.list[len(e.list)-1], e.list[:len(e.list)-1]
	}
	if len(e.list) == 0 {
		delete(m.data, key)
	}
	return v, nil
}

func (m *MemoryKV) LPop(_ context.Context, key string) (string, error) { return m.pop(key, true) }
func (m *MemoryKV) RPop(_ context.Context, key string) (string, error) { return m.pop(key, false) }

func (m *MemoryKV) LRange(_ context.Context, key string, start, stop int) ([]string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	e, err := m.listFor(key, false)
	if err != nil || e == nil {
		return []string{}, err
	}
	from, to, ok := normalizeRange(start, stop, len(e.list))
	if !ok {
		return []string{}, nil
	}
	return append([]string{}, e.list[from:to]...), nil
}

func (m *MemoryKV) LLen(_ context.Context, key string) (int64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	e, err := m.listFor(key, false)
	if err != nil || e == nil {
		return 0, err
	}
	return int64(len(e.list)), nil
}

func (m *MemoryKV) Ping(context.Context) error { return nil }
func (m *MemoryKV) Close() error               { return nil }
