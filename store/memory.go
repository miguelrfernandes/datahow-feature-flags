package store

import (
	"sync"

	"github.com/miguelrfernandes/datahow-feature-flags/model"
)

// MemoryStore is a thread-safe in-memory implementation of Store.
type MemoryStore struct {
	mu    sync.RWMutex
	flags map[string]model.FeatureFlag
}

// NewMemoryStore creates a new empty in-memory store.
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		flags: make(map[string]model.FeatureFlag),
	}
}

// Create persists a new feature flag. Returns ErrAlreadyExists if the key is taken.
func (s *MemoryStore) Create(flag model.FeatureFlag) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.flags[flag.Key]; exists {
		return ErrAlreadyExists
	}
	s.flags[flag.Key] = flag
	return nil
}

// Get retrieves a feature flag by key. Returns ErrNotFound if it doesn't exist.
func (s *MemoryStore) Get(key string) (model.FeatureFlag, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	flag, exists := s.flags[key]
	if !exists {
		return model.FeatureFlag{}, ErrNotFound
	}
	return flag, nil
}

// List returns all stored feature flags.
func (s *MemoryStore) List() []model.FeatureFlag {
	s.mu.RLock()
	defer s.mu.RUnlock()

	flags := make([]model.FeatureFlag, 0, len(s.flags))
	for _, f := range s.flags {
		flags = append(flags, f)
	}
	return flags
}

// Update replaces an existing feature flag. Returns ErrNotFound if the key doesn't exist.
func (s *MemoryStore) Update(flag model.FeatureFlag) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.flags[flag.Key]; !exists {
		return ErrNotFound
	}
	s.flags[flag.Key] = flag
	return nil
}

// Delete removes a feature flag by key. Returns ErrNotFound if the key doesn't exist.
func (s *MemoryStore) Delete(key string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.flags[key]; !exists {
		return ErrNotFound
	}
	delete(s.flags, key)
	return nil
}
