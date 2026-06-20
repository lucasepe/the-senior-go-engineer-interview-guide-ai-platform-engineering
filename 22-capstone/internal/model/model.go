// Package model provides a deterministic streaming generator for the capstone.
package model

import (
	"context"
	"errors"
	"strings"
)

// Input contains the question and retrieved evidence.
type Input struct {
	Question string
	Context  []string
}

// Chunk is one streamed answer fragment.
type Chunk struct {
	Text string
	Err  error
}

// Provider streams an answer and closes the returned channel.
type Provider interface {
	Stream(ctx context.Context, input Input) <-chan Chunk
}

// Extractive produces a transparent answer from retrieved text.
//
// It is intentionally not an LLM. Replacing it with a real provider should not
// change retrieval, tenant isolation, or HTTP stream ownership.
type Extractive struct{}

// Stream emits an answer one word at a time.
func (Extractive) Stream(ctx context.Context, input Input) <-chan Chunk {
	output := make(chan Chunk)
	go func() {
		defer close(output)
		if len(input.Context) == 0 {
			output <- Chunk{Err: errors.New("no supporting context")}
			return
		}

		answer := "Based on the retrieved documents: " + strings.Join(input.Context, " ")
		for _, word := range strings.Fields(answer) {
			select {
			case output <- Chunk{Text: word + " "}:
			case <-ctx.Done():
				return
			}
		}
	}()
	return output
}
