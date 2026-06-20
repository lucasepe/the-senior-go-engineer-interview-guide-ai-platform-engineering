// Package idempotency demonstrates atomic idempotency-key handling.
package idempotency

import (
	"errors"
	"sync"
)

// ErrKeyReused reports that a key was reused for a different request.
var ErrKeyReused = errors.New("idempotency key reused with different request")

// Result is the stable outcome associated with a key.
type Result struct {
	ResourceID string
}

type entry struct {
	fingerprint string
	done        chan struct{}
	result      Result
	err         error
}

// Store atomically records completed operations.
//
// A production implementation also needs in-progress state, expiration, durable
// storage, and recovery for owners that stop before completion.
type Store struct {
	mu      sync.Mutex
	entries map[string]*entry
}

// NewStore creates an empty Store.
func NewStore() *Store {
	return &Store{entries: make(map[string]*entry)}
}

// Execute returns a stored result or runs operation once within this process for
// a key and fingerprint. Duplicate callers wait without holding the Store lock,
// so operations using different keys may proceed concurrently.
func (s *Store) Execute(
	key string,
	fingerprint string,
	operation func() (Result, error),
) (Result, error) {
	s.mu.Lock()
	if existing, ok := s.entries[key]; ok {
		if existing.fingerprint != fingerprint {
			s.mu.Unlock()
			return Result{}, ErrKeyReused
		}

		s.mu.Unlock()
		<-existing.done
		return existing.result, existing.err
	}

	current := &entry{
		fingerprint: fingerprint,
		done:        make(chan struct{}),
	}
	s.entries[key] = current
	s.mu.Unlock()

	result, err := operation()

	s.mu.Lock()
	if err != nil {
		current.err = err
		delete(s.entries, key)
		close(current.done)
		s.mu.Unlock()
		return Result{}, err
	}

	current.result = result
	close(current.done)
	s.mu.Unlock()
	return result, nil
}
