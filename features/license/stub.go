package license

import (
	"context"
	"errors"
	"sync"
)

// StubStore is an in‑memory implementation of a license key store.
// It is used only for tests and simple demo purposes.
type StubStore struct {
	mu   sync.RWMutex
	keys map[string]struct{}
}

// NewStubStore creates a new empty StubStore.
func NewStubStore() *StubStore {
	return &StubStore{
		keys: make(map[string]struct{}),
	}
}

// ValidateKey checks whether the supplied key exists in the store.
// It returns (false, error) if the key is missing, otherwise (true, nil).
func (s *StubStore) ValidateKey(ctx context.Context, key string) (bool, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if _, ok := s.keys[key]; !ok {
		return false, errors.New("key not found")
	}
	return true, nil
}

// CreateLicense stores a new key in the store.
// It returns an error if the key already exists.
func (s *StubStore) CreateLicense(ctx context.Context, key string, expiration int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.keys[key]; ok {
		return errors.New("key already exists")
	}
	s.keys[key] = struct{}{}
	return nil
}
