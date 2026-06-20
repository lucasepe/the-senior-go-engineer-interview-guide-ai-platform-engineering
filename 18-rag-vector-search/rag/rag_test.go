package rag

import (
	"context"
	"strings"
	"testing"
)

type keywordEmbedder struct{}

func (keywordEmbedder) Embed(_ context.Context, text string) ([]float64, error) {
	lower := strings.ToLower(text)
	// The fake embedding maps keywords onto dimensions so ranking is predictable.
	return []float64{
		boolFloat(strings.Contains(lower, "go")),
		boolFloat(strings.Contains(lower, "kubernetes")),
		boolFloat(strings.Contains(lower, "database")),
	}, nil
}

// TestRetrieveRanksRelevantDocumentAndFiltersTenant verifies that retrieval
// ranks semantically matching documents while enforcing tenant isolation.
func TestRetrieveRanksRelevantDocumentAndFiltersTenant(t *testing.T) {
	embedder := keywordEmbedder{}
	documents := []Document{
		// Tenant a has one matching Go document and one less relevant document.
		{ID: "go", TenantID: "a", Text: "Go concurrency", Vector: []float64{1, 0, 0}},
		{ID: "k8s", TenantID: "a", Text: "Kubernetes", Vector: []float64{0, 1, 0}},
		// Tenant b has a perfect semantic match that must still be filtered out.
		{ID: "secret", TenantID: "b", Text: "Go secret", Vector: []float64{1, 0, 0}},
	}

	results, err := Retrieve(
		context.Background(), embedder, NewIndex(documents), "a", "Go", 2,
	)
	if err != nil {
		t.Fatalf("Retrieve() error = %v", err)
	}
	// The most relevant visible document should rank first.
	if results[0].Document.ID != "go" {
		t.Fatalf("first result = %q, want go", results[0].Document.ID)
	}
	// Every returned document must belong to the requested tenant.
	for _, result := range results {
		if result.Document.TenantID != "a" {
			t.Fatalf("returned document from tenant %q", result.Document.TenantID)
		}
	}
}

func boolFloat(value bool) float64 {
	if value {
		return 1
	}
	return 0.001
}
