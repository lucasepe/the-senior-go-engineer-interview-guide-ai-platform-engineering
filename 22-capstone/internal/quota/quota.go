// Package quota limits concurrent queries independently for each tenant.
package quota

import (
	"errors"
	"sync"
)

// ErrExceeded reports that a tenant has no available query capacity.
var ErrExceeded = errors.New("tenant query quota exceeded")

// Limiter is an immediate-rejection concurrency limiter.
type Limiter struct {
	mu      sync.Mutex
	limit   int
	current map[string]int
}

// New constructs a per-tenant limiter.
func New(limit int) (*Limiter, error) {
	if limit <= 0 {
		return nil, errors.New("limit must be positive")
	}
	return &Limiter{limit: limit, current: make(map[string]int)}, nil
}

// Acquire reserves one slot and returns an idempotent release function.
func (l *Limiter) Acquire(tenantID string) (func(), error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if tenantID == "" || l.current[tenantID] >= l.limit {
		return nil, ErrExceeded
	}
	l.current[tenantID]++
	var once sync.Once
	return func() {
		once.Do(func() {
			l.mu.Lock()
			defer l.mu.Unlock()
			l.current[tenantID]--
		})
	}, nil
}
