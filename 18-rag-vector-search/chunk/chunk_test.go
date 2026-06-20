package chunk

import (
	"reflect"
	"testing"
)

// TestWordsPreservesOverlap verifies that adjacent chunks keep the requested
// overlap so retrieval can match context that spans chunk boundaries.
func TestWordsPreservesOverlap(t *testing.T) {
	got, err := Words("one two three four five", 3, 1)
	if err != nil {
		t.Fatalf("Words() error = %v", err)
	}
	// The word "three" appears in both chunks because overlap is one word.
	want := []string{"one two three", "three four five"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Words() = %v, want %v", got, want)
	}
}
