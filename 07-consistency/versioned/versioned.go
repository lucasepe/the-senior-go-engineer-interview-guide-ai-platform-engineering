// Package versioned demonstrates optimistic concurrency control.
package versioned

import (
	"errors"
	"sync"
)

// ErrConflict reports that a caller tried to update a stale version.
var ErrConflict = errors.New("version conflict")

// Record is an immutable view of a stored value.
type Record struct {
	Value   int64
	Version uint64
}

// Store serializes access and rejects stale updates.
type Store struct {
	mu     sync.Mutex
	record Record
}

// NewStore creates a Store with version one.
func NewStore(value int64) *Store {
	return &Store{record: Record{Value: value, Version: 1}}
}

// Load returns the current record.
func (s *Store) Load() Record {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.record
}

// Update stores value only when expectedVersion is current.
func (s *Store) Update(expectedVersion uint64, value int64) (Record, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.record.Version != expectedVersion {
		return Record{}, ErrConflict
	}

	s.record.Value = value
	s.record.Version++
	return s.record, nil
}
