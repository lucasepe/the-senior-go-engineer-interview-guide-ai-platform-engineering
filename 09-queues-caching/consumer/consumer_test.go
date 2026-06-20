package consumer

import (
	"sync"
	"testing"
)

// TestDuplicateDeliveryHasOneEffect verifies idempotent message handling:
// repeated delivery of the same event should apply the debit once.
func TestDuplicateDeliveryHasOneEffect(t *testing.T) {
	account := NewAccount(100)
	event := Event{ID: "event-1", Amount: 30}
	var wg sync.WaitGroup

	// Simulate a queue redelivering the same event concurrently.
	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := account.ApplyDebit(event); err != nil {
				t.Errorf("ApplyDebit() error = %v", err)
			}
		}()
	}

	wg.Wait()
	// A single debit of 30 from 100 leaves 70; duplicates must not compound.
	if got := account.Balance(); got != 70 {
		t.Fatalf("balance = %d, want 70", got)
	}
}
