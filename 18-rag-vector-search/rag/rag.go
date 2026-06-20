// Package rag implements a deterministic teaching pipeline for retrieval.
package rag

import (
	"context"
	"errors"
	"math"
	"slices"
	"strings"
)

// Document is one searchable chunk.
type Document struct {
	ID       string
	TenantID string
	Text     string
	Vector   []float64
}

// Result is a ranked document and similarity score.
type Result struct {
	Document Document
	Score    float64
}

// Embedder converts text into a compatible vector.
type Embedder interface {
	Embed(ctx context.Context, text string) ([]float64, error)
}

// Index stores documents and performs tenant-scoped exact search.
type Index struct {
	documents []Document
}

// NewIndex copies documents into an immutable Index.
func NewIndex(documents []Document) *Index {
	return &Index{documents: slices.Clone(documents)}
}

// Search returns the most similar documents within tenantID.
func (i *Index) Search(query []float64, tenantID string, limit int) ([]Result, error) {
	if limit <= 0 {
		return nil, errors.New("limit must be positive")
	}

	results := make([]Result, 0, len(i.documents))
	for _, document := range i.documents {
		if document.TenantID != tenantID {
			continue
		}
		score, err := cosine(query, document.Vector)
		if err != nil {
			return nil, err
		}
		results = append(results, Result{Document: document, Score: score})
	}

	slices.SortFunc(results, func(a, b Result) int {
		switch {
		case a.Score > b.Score:
			return -1
		case a.Score < b.Score:
			return 1
		default:
			return strings.Compare(a.Document.ID, b.Document.ID)
		}
	})
	return slices.Clone(results[:min(limit, len(results))]), nil
}

// Retrieve embeds a question and searches the tenant-scoped index.
func Retrieve(
	ctx context.Context,
	embedder Embedder,
	index *Index,
	tenantID string,
	question string,
	limit int,
) ([]Result, error) {
	vector, err := embedder.Embed(ctx, question)
	if err != nil {
		return nil, err
	}
	return index.Search(vector, tenantID, limit)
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
