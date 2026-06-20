package pagination

import (
	"testing"
	"time"
)

// TestPageUsesIDToBreakTimestampTies verifies keyset pagination when multiple
// rows share the same timestamp; ID ordering keeps the cursor deterministic.
func TestPageUsesIDToBreakTimestampTies(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	items := []Item{
		// Deliberately unsorted input proves Page owns the ordering step.
		{ID: "c", CreatedAt: now},
		{ID: "a", CreatedAt: now},
		{ID: "b", CreatedAt: now},
	}

	// The first page should return the two lowest IDs for this timestamp.
	first, cursor, err := Page(items, nil, 2)
	if err != nil {
		t.Fatalf("Page() error = %v", err)
	}
	if first[0].ID != "a" || first[1].ID != "b" {
		t.Fatalf("first page = %v, want a and b", first)
	}

	// The cursor should resume strictly after the last item from page one.
	second, _, err := Page(items, cursor, 2)
	if err != nil {
		t.Fatalf("Page() second error = %v", err)
	}
	if len(second) != 1 || second[0].ID != "c" {
		t.Fatalf("second page = %v, want c", second)
	}
}
