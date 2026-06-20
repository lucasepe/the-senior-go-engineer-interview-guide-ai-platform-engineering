package httpapi

import (
	"bytes"
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/lucasepe/the-senior-go-engineer-interview-guide-ai-platform-engineering/22-capstone/internal/app"
	"github.com/lucasepe/the-senior-go-engineer-interview-guide-ai-platform-engineering/22-capstone/internal/embed"
	"github.com/lucasepe/the-senior-go-engineer-interview-guide-ai-platform-engineering/22-capstone/internal/model"
	"github.com/lucasepe/the-senior-go-engineer-interview-guide-ai-platform-engineering/22-capstone/internal/quota"
	"github.com/lucasepe/the-senior-go-engineer-interview-guide-ai-platform-engineering/22-capstone/internal/store"
)

func testHandler(t *testing.T) http.Handler {
	t.Helper()
	// Build the real HTTP stack with in-memory dependencies for integration tests.
	embedder, _ := embed.NewHashing(64)
	limiter, _ := quota.New(2)
	service, _ := app.New(embedder, store.NewMemory(), model.Extractive{}, limiter, 20, 5)
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	return New(service, logger).Handler()
}

// TestIngestThenStreamQuery verifies the public HTTP workflow: a tenant ingests
// a document, then queries it through the server-sent-events response.
func TestIngestThenStreamQuery(t *testing.T) {
	handler := testHandler(t)

	// First create tenant-scoped content through the HTTP API.
	ingest := httptest.NewRequest(
		http.MethodPost,
		"/v1/documents",
		bytes.NewBufferString(`{"id":"go","text":"Go uses goroutines for concurrency."}`),
	)
	ingest.Header.Set("X-Tenant-ID", "tenant-a")
	ingestRecorder := httptest.NewRecorder()
	handler.ServeHTTP(ingestRecorder, ingest)
	if ingestRecorder.Code != http.StatusCreated {
		t.Fatalf("ingest status = %d, body = %s", ingestRecorder.Code, ingestRecorder.Body)
	}

	// Then ask a question that should retrieve the ingested document.
	query := httptest.NewRequest(
		http.MethodPost,
		"/v1/query",
		bytes.NewBufferString(`{"question":"Go concurrency"}`),
	).WithContext(context.Background())
	query.Header.Set("X-Tenant-ID", "tenant-a")
	queryRecorder := httptest.NewRecorder()
	handler.ServeHTTP(queryRecorder, query)

	if queryRecorder.Code != http.StatusOK {
		t.Fatalf("query status = %d, body = %s", queryRecorder.Code, queryRecorder.Body)
	}
	body := queryRecorder.Body.String()
	// The streaming protocol should include token, citation, and terminal events.
	for _, event := range []string{"event: token", "event: citations", "event: done"} {
		if !strings.Contains(body, event) {
			t.Fatalf("stream body missing %q: %s", event, body)
		}
	}
}

// TestTenantHeaderIsRequired verifies that tenant identity is mandatory before
// document APIs perform any work.
func TestTenantHeaderIsRequired(t *testing.T) {
	handler := testHandler(t)
	// Intentionally omit X-Tenant-ID to exercise authentication/tenant middleware.
	request := httptest.NewRequest(
		http.MethodPost, "/v1/documents", strings.NewReader(`{"id":"x","text":"text"}`),
	)
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusUnauthorized)
	}
}

// TestReadinessCanBeDisabled verifies that readiness can be flipped off so
// orchestration stops routing traffic during shutdown or maintenance.
func TestReadinessCanBeDisabled(t *testing.T) {
	embedder, _ := embed.NewHashing(64)
	limiter, _ := quota.New(1)
	service, _ := app.New(embedder, store.NewMemory(), model.Extractive{}, limiter, 20, 5)
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	api := New(service, logger)
	// Mark the API unready before serving the readiness probe.
	api.SetReady(false)

	request := httptest.NewRequest(http.MethodGet, "/readyz", nil)
	recorder := httptest.NewRecorder()
	api.Handler().ServeHTTP(recorder, request)

	if recorder.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusServiceUnavailable)
	}
}
