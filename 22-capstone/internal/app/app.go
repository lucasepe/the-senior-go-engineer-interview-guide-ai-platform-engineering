// Package app coordinates ingestion, retrieval, generation, and usage metrics.
package app

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"sync/atomic"

	"github.com/lucasepe/the-senior-go-engineer-interview-guide-ai-platform-engineering/22-capstone/internal/model"
	"github.com/lucasepe/the-senior-go-engineer-interview-guide-ai-platform-engineering/22-capstone/internal/quota"
	"github.com/lucasepe/the-senior-go-engineer-interview-guide-ai-platform-engineering/22-capstone/internal/store"
)

// Embedder converts text into vectors compatible with Index.
type Embedder interface {
	Embed(ctx context.Context, text string) ([]float64, error)
}

// Index stores and retrieves tenant-scoped chunks.
type Index interface {
	ReplaceDocument(tenantID, documentID string, chunks []store.Chunk) error
	Search(tenantID string, query []float64, limit int) ([]store.Match, error)
}

// Document is an ingestion request.
type Document struct {
	ID   string
	Text string
}

// Citation identifies retrieved evidence used for an answer.
type Citation struct {
	DocumentID string  `json:"document_id"`
	ChunkID    string  `json:"chunk_id"`
	Text       string  `json:"text"`
	Score      float64 `json:"score"`
}

// AnswerChunk is one streamed fragment. Err is terminal when non-nil.
type AnswerChunk struct {
	Text string
	Err  error
}

// QueryResult contains a stream and the citations selected before generation.
type QueryResult struct {
	Stream    <-chan AnswerChunk
	Citations []Citation
}

// Metrics is a snapshot of application activity.
type Metrics struct {
	DocumentsIngested uint64 `json:"documents_ingested"`
	QueriesStarted    uint64 `json:"queries_started"`
	QueriesCompleted  uint64 `json:"queries_completed"`
	QueryErrors       uint64 `json:"query_errors"`
}

// Service coordinates the capstone use cases.
type Service struct {
	embedder  Embedder
	index     Index
	model     model.Provider
	quota     *quota.Limiter
	chunkSize int
	overlap   int

	documentsIngested atomic.Uint64
	queriesStarted    atomic.Uint64
	queriesCompleted  atomic.Uint64
	queryErrors       atomic.Uint64
}

// New constructs a Service with explicit dependencies and chunking policy.
func New(
	embedder Embedder,
	index Index,
	modelProvider model.Provider,
	queryQuota *quota.Limiter,
	chunkSize int,
	overlap int,
) (*Service, error) {
	if embedder == nil || index == nil || modelProvider == nil || queryQuota == nil {
		return nil, errors.New("all dependencies are required")
	}
	if chunkSize <= 0 || overlap < 0 || overlap >= chunkSize {
		return nil, errors.New("invalid chunking policy")
	}
	return &Service{
		embedder: embedder, index: index, model: modelProvider, quota: queryQuota,
		chunkSize: chunkSize, overlap: overlap,
	}, nil
}

// Ingest replaces a tenant document with newly embedded chunks.
func (s *Service) Ingest(ctx context.Context, tenantID string, document Document) (int, error) {
	if tenantID == "" || document.ID == "" || strings.TrimSpace(document.Text) == "" {
		return 0, errors.New("tenant, document ID, and text are required")
	}

	texts := chunkWords(document.Text, s.chunkSize, s.overlap)
	chunks := make([]store.Chunk, 0, len(texts))
	for index, text := range texts {
		vector, err := s.embedder.Embed(ctx, text)
		if err != nil {
			return 0, fmt.Errorf("embed chunk %d: %w", index, err)
		}
		chunks = append(chunks, store.Chunk{
			ID:         document.ID + ":" + strconv.Itoa(index),
			DocumentID: document.ID,
			TenantID:   tenantID,
			Text:       text,
			Vector:     vector,
		})
	}
	if err := s.index.ReplaceDocument(tenantID, document.ID, chunks); err != nil {
		return 0, fmt.Errorf("replace document: %w", err)
	}
	s.documentsIngested.Add(1)
	return len(chunks), nil
}

// Query retrieves evidence and starts a bounded answer stream.
func (s *Service) Query(
	ctx context.Context,
	tenantID string,
	question string,
	limit int,
) (QueryResult, error) {
	if tenantID == "" || strings.TrimSpace(question) == "" {
		return QueryResult{}, errors.New("tenant and question are required")
	}
	release, err := s.quota.Acquire(tenantID)
	if err != nil {
		return QueryResult{}, err
	}

	queryVector, err := s.embedder.Embed(ctx, question)
	if err != nil {
		release()
		return QueryResult{}, fmt.Errorf("embed question: %w", err)
	}
	matches, err := s.index.Search(tenantID, queryVector, limit)
	if err != nil {
		release()
		return QueryResult{}, fmt.Errorf("search: %w", err)
	}

	contexts := make([]string, 0, len(matches))
	citations := make([]Citation, 0, len(matches))
	for _, match := range matches {
		contexts = append(contexts, match.Chunk.Text)
		citations = append(citations, Citation{
			DocumentID: match.Chunk.DocumentID,
			ChunkID:    match.Chunk.ID,
			Text:       match.Chunk.Text,
			Score:      match.Score,
		})
	}

	s.queriesStarted.Add(1)
	output := make(chan AnswerChunk)
	go func() {
		defer close(output)
		defer release()

		for chunk := range s.model.Stream(ctx, model.Input{
			Question: question,
			Context:  contexts,
		}) {
			if chunk.Err != nil {
				s.queryErrors.Add(1)
				select {
				case output <- AnswerChunk{Err: chunk.Err}:
				case <-ctx.Done():
				}
				return
			}
			select {
			case output <- AnswerChunk{Text: chunk.Text}:
			case <-ctx.Done():
				s.queryErrors.Add(1)
				return
			}
		}
		s.queriesCompleted.Add(1)
	}()

	return QueryResult{Stream: output, Citations: citations}, nil
}

// Metrics returns an atomic snapshot.
func (s *Service) Metrics() Metrics {
	return Metrics{
		DocumentsIngested: s.documentsIngested.Load(),
		QueriesStarted:    s.queriesStarted.Load(),
		QueriesCompleted:  s.queriesCompleted.Load(),
		QueryErrors:       s.queryErrors.Load(),
	}
}

func chunkWords(text string, size, overlap int) []string {
	words := strings.Fields(text)
	var chunks []string
	for start := 0; start < len(words); start += size - overlap {
		end := min(start+size, len(words))
		chunks = append(chunks, strings.Join(words[start:end], " "))
		if end == len(words) {
			break
		}
	}
	return chunks
}
