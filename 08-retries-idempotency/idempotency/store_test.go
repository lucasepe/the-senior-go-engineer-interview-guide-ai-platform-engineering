package idempotency

import (
	"sync"
	"sync/atomic"
	"testing"
)

// TestConcurrentDuplicatesExecuteOnce verifies that duplicate requests racing
// with the same idempotency key share one stored result.
func TestConcurrentDuplicatesExecuteOnce(t *testing.T) {
	store := NewStore()
	var calls atomic.Int64
	var wg sync.WaitGroup

	// Launch many identical requests to make duplicate suppression observable.
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			result, err := store.Execute("key-1", "request-a", func() (Result, error) {
				// This side effect must happen once, regardless of concurrency.
				calls.Add(1)
				return Result{ResourceID: "order-42"}, nil
			})
			if err != nil {
				t.Errorf("Execute() error = %v", err)
			}
			if result.ResourceID != "order-42" {
				t.Errorf("resource ID = %q, want order-42", result.ResourceID)
			}
		}()
	}

	wg.Wait()
	// The callback count is the business invariant protected by idempotency.
	if got := calls.Load(); got != 1 {
		t.Fatalf("operation calls = %d, want 1", got)
	}
}
