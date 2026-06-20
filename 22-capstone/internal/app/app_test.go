package app

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/lucasepe/the-senior-go-engineer-interview-guide-ai-platform-engineering/22-capstone/internal/embed"
	"github.com/lucasepe/the-senior-go-engineer-interview-guide-ai-platform-engineering/22-capstone/internal/model"
	"github.com/lucasepe/the-senior-go-engineer-interview-guide-ai-platform-engineering/22-capstone/internal/quota"
	"github.com/lucasepe/the-senior-go-engineer-interview-guide-ai-platform-engineering/22-capstone/internal/store"
)

func newTestService(t *testing.T) *Service {
	t.Helper()
	// Use real in-memory collaborators so app tests cover the service wiring.
	embedder, _ := embed.NewHashing(64)
	limiter, _ := quota.New(2)
	service, err := New(embedder, store.NewMemory(), model.Extractive{}, limiter, 5, 1)
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	return service
}

// TestIngestAndQuery verifies the happy path from document ingestion to a
// streamed answer with citations.
func TestIngestAndQuery(t *testing.T) {
	service := newTestService(t)
	// Ingest creates chunks and embeddings under the tenant namespace.
	_, err := service.Ingest(context.Background(), "tenant-a", Document{
		ID:   "go",
		Text: "Go uses goroutines and channels for concurrency.",
	})
	if err != nil {
		t.Fatalf("Ingest() error = %v", err)
	}

	// Query should retrieve the ingested evidence and start an answer stream.
	result, err := service.Query(context.Background(), "tenant-a", "Go concurrency", 2)
	if err != nil {
		t.Fatalf("Query() error = %v", err)
	}
	var answer strings.Builder
	// Consume the whole stream so asynchronous model errors are observed.
	for chunk := range result.Stream {
		if chunk.Err != nil {
			t.Fatalf("query stream error = %v", chunk.Err)
		}
		answer.WriteString(chunk.Text)
	}
	// A useful answer should cite evidence and include text grounded in it.
	if len(result.Citations) == 0 || !strings.Contains(answer.String(), "goroutines") {
		t.Fatalf("answer = %q, citations = %v", answer.String(), result.Citations)
	}
}

// TestQueryDoesNotReturnAnotherTenantsDocument verifies that retrieval never
// crosses tenant boundaries, even for semantically similar content.
func TestQueryDoesNotReturnAnotherTenantsDocument(t *testing.T) {
	service := newTestService(t)
	// Tenant a owns the visible document.
	_, _ = service.Ingest(context.Background(), "tenant-a", Document{
		ID: "public", Text: "Go concurrency uses goroutines.",
	})
	// Tenant b owns a document that should remain invisible to tenant a.
	_, _ = service.Ingest(context.Background(), "tenant-b", Document{
		ID: "secret", Text: "Go secret acquisition plan.",
	})

	result, err := service.Query(context.Background(), "tenant-a", "Go", 10)
	if err != nil {
		t.Fatalf("Query() error = %v", err)
	}
	// Citations are the externally visible proof of what evidence was used.
	for _, citation := range result.Citations {
		if citation.DocumentID == "secret" {
			t.Fatal("query returned another tenant's document")
		}
	}
	// Drain the stream so the model goroutine can finish before the test exits.
	for range result.Stream {
	}
}

// TestQueryRequiresEvidence verifies that the service refuses to answer when
// retrieval finds no supporting context.
func TestQueryRequiresEvidence(t *testing.T) {
	service := newTestService(t)
	result, err := service.Query(context.Background(), "tenant-a", "unknown", 2)
	if err != nil {
		t.Fatalf("Query() error = %v", err)
	}
	// No evidence is reported asynchronously because Query returns a stream.
	chunk := <-result.Stream
	if chunk.Err == nil {
		t.Fatal("query without evidence returned no error")
	}
	// The failure should be a domain error, not an accidental cancellation.
	if errors.Is(chunk.Err, context.Canceled) {
		t.Fatalf("unexpected cancellation: %v", chunk.Err)
	}
}
