// Package breaker implements a compact circuit breaker state machine.
package breaker

import (
	"errors"
	"sync"
	"time"
)

// ErrOpen reports that a call was rejected while the circuit was open.
var ErrOpen = errors.New("circuit breaker is open")

// Breaker rejects calls after repeated failures and later permits one recovery
// probe.
type Breaker struct {
	mu               sync.Mutex
	failureThreshold int
	openFor          time.Duration
	now              func() time.Time

	failures  int
	openedAt  time.Time
	probeOpen bool
}

// New creates a Breaker.
func New(failureThreshold int, openFor time.Duration) *Breaker {
	return &Breaker{
		failureThreshold: failureThreshold,
		openFor:          openFor,
		now:              time.Now,
	}
}

// Execute runs operation when the circuit permits it.
func (b *Breaker) Execute(operation func() error) error {
	if !b.allow() {
		return ErrOpen
	}

	err := operation()
	b.record(err)
	return err
}

func (b *Breaker) allow() bool {
	b.mu.Lock()
	defer b.mu.Unlock()

	if b.openedAt.IsZero() {
		return true
	}
	if b.now().Sub(b.openedAt) < b.openFor || b.probeOpen {
		return false
	}

	b.probeOpen = true
	return true
}

func (b *Breaker) record(err error) {
	b.mu.Lock()
	defer b.mu.Unlock()

	if err == nil {
		b.failures = 0
		b.openedAt = time.Time{}
		b.probeOpen = false
		return
	}

	if b.probeOpen {
		b.openedAt = b.now()
		b.probeOpen = false
		return
	}

	b.failures++
	if b.failures >= b.failureThreshold {
		b.openedAt = b.now()
	}
}
