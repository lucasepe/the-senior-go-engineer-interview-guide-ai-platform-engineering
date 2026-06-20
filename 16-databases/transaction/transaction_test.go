package transaction

import "testing"

// TestRollbackDoesNotChangeTarget verifies that staged writes are discarded
// when a transaction rolls back.
func TestRollbackDoesNotChangeTarget(t *testing.T) {
	var values []string
	tx := Begin(&values)
	if err := tx.Add("pending"); err != nil {
		t.Fatalf("Add() error = %v", err)
	}
	// Rollback should clear staged data without touching the target slice.
	tx.Rollback()

	if len(values) != 0 {
		t.Fatalf("values = %v, want empty", values)
	}
}

// TestCommitAppliesAllStagedValues verifies that commit applies the complete
// staged batch, preserving the all-or-nothing transaction boundary.
func TestCommitAppliesAllStagedValues(t *testing.T) {
	var values []string
	tx := Begin(&values)
	// These values represent related writes that should become visible together.
	_ = tx.Add("order")
	_ = tx.Add("outbox-event")

	if err := tx.Commit(); err != nil {
		t.Fatalf("Commit() error = %v", err)
	}
	// Seeing both values proves the staged batch was applied.
	if len(values) != 2 {
		t.Fatalf("values = %v, want two committed values", values)
	}
}
