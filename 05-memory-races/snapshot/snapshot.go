// Package snapshot demonstrates publishing immutable state to concurrent readers.
package snapshot

import (
	"maps"
	"sync"
)

// Store owns a mutable map and returns independent snapshots to callers.
type Store struct {
	mu    sync.RWMutex
	items map[string]string
}

// NewStore constructs an empty Store.
func NewStore() *Store {
	return &Store{items: make(map[string]string)}
}

// Set associates key with value.
func (s *Store) Set(key, value string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.items[key] = value
}

// Snapshot returns a copy that callers may modify safely.
func (s *Store) Snapshot() map[string]string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return maps.Clone(s.items)
}
