package store

import "testing"

// TestSearchNeverCrossesTenantBoundary verifies that vector search only returns
// chunks owned by the requested tenant.
func TestSearchNeverCrossesTenantBoundary(t *testing.T) {
	index := NewMemory()
	// Both tenants use the same document ID and vector to make leakage obvious.
	_ = index.ReplaceDocument("a", "doc", []Chunk{{
		ID: "a-1", DocumentID: "doc", TenantID: "a", Text: "visible",
		Vector: []float64{1, 0},
	}})
	_ = index.ReplaceDocument("b", "doc", []Chunk{{
		ID: "b-1", DocumentID: "doc", TenantID: "b", Text: "secret",
		Vector: []float64{1, 0},
	}})

	matches, err := index.Search("a", []float64{1, 0}, 10)
	if err != nil {
		t.Fatalf("Search() error = %v", err)
	}
	// Tenant filtering should happen before results are returned to callers.
	if len(matches) != 1 || matches[0].Chunk.TenantID != "a" {
		t.Fatalf("Search() = %v, want only tenant a", matches)
	}
}

// TestReplaceDocumentRemovesOldChunks verifies that replacing a document
// deletes stale chunks before adding the new version.
func TestReplaceDocumentRemovesOldChunks(t *testing.T) {
	index := NewMemory()
	// Seed an old chunk for the document.
	_ = index.ReplaceDocument("a", "doc", []Chunk{{
		ID: "old", DocumentID: "doc", TenantID: "a", Vector: []float64{1, 0},
	}})
	// Replace the same document with a new chunk.
	_ = index.ReplaceDocument("a", "doc", []Chunk{{
		ID: "new", DocumentID: "doc", TenantID: "a", Vector: []float64{1, 0},
	}})

	matches, _ := index.Search("a", []float64{1, 0}, 10)
	// Search should see only the current chunk, not old and new together.
	if len(matches) != 1 || matches[0].Chunk.ID != "new" {
		t.Fatalf("Search() = %v, want replacement chunk", matches)
	}
}
