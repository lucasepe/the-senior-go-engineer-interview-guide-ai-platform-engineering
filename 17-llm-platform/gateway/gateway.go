// Package gateway implements a small, policy-enforcing model gateway.
package gateway

import (
	"context"
	"errors"
)

// ErrInputTooLarge reports that a request exceeds its configured budget.
var ErrInputTooLarge = errors.New("input token budget exceeded")

// Request is a provider-independent generation request.
type Request struct {
	Prompt          string
	EstimatedTokens int
}

// Chunk is one streamed fragment. Err is terminal when non-nil.
type Chunk struct {
	Text string
	Err  error
}

// Provider starts a cancellable stream and closes it when generation terminates.
type Provider interface {
	Stream(ctx context.Context, request Request) <-chan Chunk
}

// Gateway enforces input and concurrency budgets.
type Gateway struct {
	provider       Provider
	maxInputTokens int
	slots          chan struct{}
}

// New constructs a Gateway.
func New(provider Provider, maxInputTokens, maxConcurrency int) (*Gateway, error) {
	if provider == nil {
		return nil, errors.New("provider is required")
	}
	if maxInputTokens <= 0 || maxConcurrency <= 0 {
		return nil, errors.New("budgets must be positive")
	}
	return &Gateway{
		provider:       provider,
		maxInputTokens: maxInputTokens,
		slots:          make(chan struct{}, maxConcurrency),
	}, nil
}

// Stream validates request, waits for capacity, and forwards provider chunks.
func (g *Gateway) Stream(ctx context.Context, request Request) <-chan Chunk {
	output := make(chan Chunk)
	go func() {
		defer close(output)

		if request.EstimatedTokens > g.maxInputTokens {
			output <- Chunk{Err: ErrInputTooLarge}
			return
		}

		select {
		case g.slots <- struct{}{}:
			defer func() { <-g.slots }()
		case <-ctx.Done():
			output <- Chunk{Err: ctx.Err()}
			return
		}

		stream := g.provider.Stream(ctx, request)
		for {
			select {
			case chunk, ok := <-stream:
				if !ok {
					return
				}
				select {
				case output <- chunk:
				case <-ctx.Done():
					return
				}
				if chunk.Err != nil {
					return
				}
			case <-ctx.Done():
				return
			}
		}
	}()
	return output
}
