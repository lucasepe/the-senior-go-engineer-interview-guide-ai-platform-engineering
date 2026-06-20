package versioned

import (
	"errors"
	"testing"
)

// TestStoreRejectsStaleUpdate verifies optimistic concurrency control: an
// update based on an old version must fail instead of overwriting newer data.
func TestStoreRejectsStaleUpdate(t *testing.T) {
	store := NewStore(100)
	// Simulate two readers that both saw the same initial version.
	firstReader := store.Load()
	secondReader := store.Load()

	if _, err := store.Update(firstReader.Version, 110); err != nil {
		t.Fatalf("first Update() error = %v", err)
	}

	// The second reader is now stale because the first update advanced the version.
	_, err := store.Update(secondReader.Version, 90)
	if !errors.Is(err, ErrConflict) {
		t.Fatalf("second Update() error = %v, want ErrConflict", err)
	}

	// The failed stale update must leave the successful value intact.
	got := store.Load()
	if got.Value != 110 {
		t.Fatalf("stored value = %d, want 110", got.Value)
	}
}
