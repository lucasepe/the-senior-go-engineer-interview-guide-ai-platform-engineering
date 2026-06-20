package retry

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
)

// TestDoRetriesTransientError verifies that retryable failures are retried
// until the operation succeeds or the policy is exhausted.
func TestDoRetriesTransientError(t *testing.T) {
	transient := errors.New("transient")
	var attempts atomic.Int64

	err := Do(context.Background(), Policy{
		MaxAttempts: 3,
		Retryable:   func(err error) bool { return errors.Is(err, transient) },
	}, func(context.Context) error {
		// The first two attempts fail with a retryable error; the third succeeds.
		if attempts.Add(1) < 3 {
			return transient
		}
		return nil
	})

	if err != nil {
		t.Fatalf("Do() error = %v", err)
	}
	// Counting attempts proves the policy actually retried the operation.
	if got := attempts.Load(); got != 3 {
		t.Fatalf("attempts = %d, want 3", got)
	}
}

// TestDoDoesNotRetryPermanentError verifies that non-retryable errors are
// returned immediately even when MaxAttempts allows more tries.
func TestDoDoesNotRetryPermanentError(t *testing.T) {
	permanent := errors.New("permanent")
	var attempts atomic.Int64

	err := Do(context.Background(), Policy{
		MaxAttempts: 5,
		Retryable:   func(error) bool { return false },
	}, func(context.Context) error {
		attempts.Add(1)
		return permanent
	})

	// The original permanent error should remain observable to callers.
	if !errors.Is(err, permanent) {
		t.Fatalf("Do() error = %v, want permanent error", err)
	}
	// A permanent failure should consume exactly one attempt.
	if got := attempts.Load(); got != 1 {
		t.Fatalf("attempts = %d, want 1", got)
	}
}
