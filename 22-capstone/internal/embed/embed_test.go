package embed

import (
	"context"
	"reflect"
	"testing"
)

// TestHashingIsDeterministic verifies that the same text always produces the
// same embedding vector, which makes tests and retrieval repeatable.
func TestHashingIsDeterministic(t *testing.T) {
	embedder, err := NewHashing(32)
	if err != nil {
		t.Fatalf("NewHashing() error = %v", err)
	}

	first, err := embedder.Embed(context.Background(), "Go on Kubernetes")
	if err != nil {
		t.Fatalf("Embed() error = %v", err)
	}
	// Repeat the exact same input to prove hashing has no hidden randomness.
	second, err := embedder.Embed(context.Background(), "Go on Kubernetes")
	if err != nil {
		t.Fatalf("Embed() second error = %v", err)
	}
	// Deterministic vectors are required for stable similarity ranking.
	if !reflect.DeepEqual(first, second) {
		t.Fatal("Embed() is not deterministic")
	}
}
