// Package store owns tenant-scoped document chunks and exact vector search.
package store

import (
	"errors"
	"math"
	"slices"
	"strings"
	"sync"
)

// Chunk is one indexed portion of a document.
type Chunk struct {
	ID         string
	DocumentID string
	TenantID   string
	Text       string
	Vector     []float64
}

// Match is a ranked search result.
type Match struct {
	Chunk Chunk
	Score float64
}

// Memory is a concurrency-safe, in-memory index.
type Memory struct {
	mu     sync.RWMutex
	chunks map[string]map[string][]Chunk
}

// NewMemory constructs an empty index.
func NewMemory() *Memory {
	return &Memory{chunks: make(map[string]map[string][]Chunk)}
}

// ReplaceDocument atomically replaces all chunks for one tenant document.
func (m *Memory) ReplaceDocument(tenantID, documentID string, chunks []Chunk) error {
	if tenantID == "" || documentID == "" {
		return errors.New("tenant and document IDs are required")
	}
	for _, chunk := range chunks {
		if chunk.TenantID != tenantID || chunk.DocumentID != documentID {
			return errors.New("chunk ownership does not match document")
		}
	}

	owned := make([]Chunk, len(chunks))
	for index, chunk := range chunks {
		owned[index] = cloneChunk(chunk)
	}

	m.mu.Lock()
	defer m.mu.Unlock()
	if m.chunks[tenantID] == nil {
		m.chunks[tenantID] = make(map[string][]Chunk)
	}
	m.chunks[tenantID][documentID] = owned
	return nil
}

// Search returns exact cosine matches scoped to tenantID.
func (m *Memory) Search(tenantID string, query []float64, limit int) ([]Match, error) {
	if tenantID == "" {
		return nil, errors.New("tenant ID is required")
	}
	if limit <= 0 {
		return nil, errors.New("limit must be positive")
	}

	m.mu.RLock()
	var candidates []Chunk
	for _, chunks := range m.chunks[tenantID] {
		for _, chunk := range chunks {
			candidates = append(candidates, cloneChunk(chunk))
		}
	}
	m.mu.RUnlock()

	matches := make([]Match, 0, len(candidates))
	for _, chunk := range candidates {
		score, err := cosine(query, chunk.Vector)
		if err != nil {
			return nil, err
		}
		matches = append(matches, Match{Chunk: chunk, Score: score})
	}
	slices.SortFunc(matches, func(a, b Match) int {
		switch {
		case a.Score > b.Score:
			return -1
		case a.Score < b.Score:
			return 1
		default:
			return strings.Compare(a.Chunk.ID, b.Chunk.ID)
		}
	})
	return slices.Clone(matches[:min(limit, len(matches))]), nil
}

func cloneChunk(chunk Chunk) Chunk {
	chunk.Vector = slices.Clone(chunk.Vector)
	return chunk
}

func cosine(a, b []float64) (float64, error) {
	if len(a) == 0 || len(a) != len(b) {
		return 0, errors.New("vectors must have equal non-zero dimensions")
	}
	var dot, normA, normB float64
	for index := range a {
		dot += a[index] * b[index]
		normA += a[index] * a[index]
		normB += b[index] * b[index]
	}
	if normA == 0 || normB == 0 {
		return 0, errors.New("zero vector has no cosine similarity")
	}
	return dot / (math.Sqrt(normA) * math.Sqrt(normB)), nil
}
