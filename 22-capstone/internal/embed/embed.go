// Package embed provides a deterministic local embedder for the capstone.
package embed

import (
	"context"
	"errors"
	"hash/fnv"
	"math"
	"strings"
	"unicode"
)

// Hashing converts text into normalized feature-hashing vectors.
//
// It is deterministic and dependency-free, which makes the tutorial repeatable.
// It is not a semantic embedding model.
type Hashing struct {
	dimensions int
}

// NewHashing constructs an embedder with dimensions vector components.
func NewHashing(dimensions int) (*Hashing, error) {
	if dimensions <= 0 {
		return nil, errors.New("dimensions must be positive")
	}
	return &Hashing{dimensions: dimensions}, nil
}

// Embed returns a normalized vector for text.
func (h *Hashing) Embed(ctx context.Context, text string) ([]float64, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	vector := make([]float64, h.dimensions)
	for _, token := range tokenize(text) {
		hash := fnv.New64a()
		_, _ = hash.Write([]byte(token))
		sum := hash.Sum64()
		index := int(sum % uint64(h.dimensions))
		sign := 1.0
		if sum&(1<<63) != 0 {
			sign = -1
		}
		vector[index] += sign
	}

	var norm float64
	for _, value := range vector {
		norm += value * value
	}
	if norm == 0 {
		return nil, errors.New("text contains no searchable tokens")
	}
	norm = math.Sqrt(norm)
	for index := range vector {
		vector[index] /= norm
	}
	return vector, nil
}

func tokenize(text string) []string {
	return strings.FieldsFunc(strings.ToLower(text), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsNumber(r)
	})
}
