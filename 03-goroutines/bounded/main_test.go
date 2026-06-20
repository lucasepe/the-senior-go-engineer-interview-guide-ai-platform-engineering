package main

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// TestProcessAllRespectsLimit verifies that the worker pool never runs more
// operations concurrently than the configured limit.
func TestProcessAllRespectsLimit(t *testing.T) {
	var active atomic.Int64
	var maximum atomic.Int64

	operation := func(context.Context, job) error {
		// active tracks the current concurrency level inside the operation.
		current := active.Add(1)
		defer active.Add(-1)

		// Record the highest observed concurrency without taking a lock.
		for {
			observed := maximum.Load()
			if current <= observed || maximum.CompareAndSwap(observed, current) {
				break
			}
		}

		time.Sleep(5 * time.Millisecond)
		return nil
	}

	// Twenty jobs give the scheduler enough work to expose an over-limit bug.
	jobs := make([]job, 20)
	if err := processAll(context.Background(), jobs, 3, operation); err != nil {
		t.Fatalf("processAll() error = %v", err)
	}
	if got := maximum.Load(); got > 3 {
		t.Fatalf("maximum concurrency = %d, want at most 3", got)
	}
}

// TestProcessAllCancelsSiblings verifies that one failing job cancels the
// context observed by the other in-flight jobs.
func TestProcessAllCancelsSiblings(t *testing.T) {
	failure := errors.New("operation failed")
	var once sync.Once

	operation := func(ctx context.Context, _ job) error {
		var err error
		// Only the first worker returns the real failure; the rest should stop
		// because processAll cancels their shared context.
		once.Do(func() {
			err = failure
		})
		if err != nil {
			return err
		}

		<-ctx.Done()
		return ctx.Err()
	}

	err := processAll(context.Background(), make([]job, 5), 2, operation)
	// The root failure should win over context.Canceled from sibling workers.
	if !errors.Is(err, failure) {
		t.Fatalf("processAll() error = %v, want operation failure", err)
	}
}
