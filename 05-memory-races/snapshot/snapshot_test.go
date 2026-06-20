package snapshot

import (
	"fmt"
	"sync"
	"testing"
)

// TestSnapshotDoesNotAliasStore verifies that callers receive a defensive copy
// instead of a map that can mutate the store's internal state.
func TestSnapshotDoesNotAliasStore(t *testing.T) {
	store := NewStore()
	store.Set("language", "Go")

	copy := store.Snapshot()
	// Mutating the returned map must not mutate the store.
	copy["language"] = "changed"

	got := store.Snapshot()["language"]
	if got != "Go" {
		t.Fatalf("stored value = %q, want %q", got, "Go")
	}
}

// TestStoreSupportsConcurrentReadersAndWriters exercises the store under
// concurrent access; run it with -race to make data races visible.
func TestStoreSupportsConcurrentReadersAndWriters(t *testing.T) {
	store := NewStore()
	var wg sync.WaitGroup

	for worker := 0; worker < 8; worker++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < 100; i++ {
				// Interleave writes and snapshots to stress the lock strategy.
				store.Set(fmt.Sprintf("key-%d", i), "value")
				_ = store.Snapshot()
			}
		}()
	}

	wg.Wait()
}
