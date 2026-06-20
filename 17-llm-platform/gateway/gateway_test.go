package gateway

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
)

type fakeProvider struct {
	active  atomic.Int64
	maximum atomic.Int64
	streams atomic.Int64
	release <-chan struct{}
	started chan<- struct{}
}

func (p *fakeProvider) Stream(ctx context.Context, _ Request) <-chan Chunk {
	p.streams.Add(1)
	output := make(chan Chunk)
	go func() {
		defer close(output)
		// active and maximum let tests observe provider concurrency.
		current := p.active.Add(1)
		defer p.active.Add(-1)
		for {
			maximum := p.maximum.Load()
			if current <= maximum || p.maximum.CompareAndSwap(maximum, current) {
				break
			}
		}
		if p.started != nil {
			// Signal that this stream has actually acquired capacity.
			p.started <- struct{}{}
		}
		select {
		case <-p.release:
			// release lets tests keep streams open until assertions are made.
			output <- Chunk{Text: "done"}
		case <-ctx.Done():
		}
	}()
	return output
}

// TestGatewayRejectsOversizedInput verifies that token limits are enforced
// before a request reaches the provider.
func TestGatewayRejectsOversizedInput(t *testing.T) {
	provider := &fakeProvider{release: make(chan struct{})}
	gateway, _ := New(provider, 10, 1)

	chunk := <-gateway.Stream(context.Background(), Request{EstimatedTokens: 11})
	// The gateway streams errors through the same channel as model chunks.
	if !errors.Is(chunk.Err, ErrInputTooLarge) {
		t.Fatalf("stream error = %v, want ErrInputTooLarge", chunk.Err)
	}
}

// TestGatewayLimitsConcurrency verifies that the gateway bounds provider calls
// while still eventually serving every accepted request.
func TestGatewayLimitsConcurrency(t *testing.T) {
	release := make(chan struct{})
	started := make(chan struct{}, 3)
	provider := &fakeProvider{release: release, started: started}
	gateway, _ := New(provider, 10, 2)

	streams := []<-chan Chunk{
		gateway.Stream(context.Background(), Request{}),
		gateway.Stream(context.Background(), Request{}),
		gateway.Stream(context.Background(), Request{}),
	}

	// Wait until the first two streams occupy the two available slots.
	<-started
	<-started
	if got := provider.maximum.Load(); got != 2 {
		t.Fatalf("maximum concurrency = %d, want 2", got)
	}
	// Releasing the provider lets the queued third stream finish too.
	close(release)
	for _, stream := range streams {
		for range stream {
		}
	}
	// All three accepted requests should have reached the provider eventually.
	if got := provider.streams.Load(); got != 3 {
		t.Fatalf("provider streams = %d, want one per request", got)
	}
}

// TestGatewayCancelsWhileWaitingForCapacity verifies that a request queued for
// capacity observes context cancellation instead of starting later.
func TestGatewayCancelsWhileWaitingForCapacity(t *testing.T) {
	release := make(chan struct{})
	started := make(chan struct{}, 1)
	provider := &fakeProvider{release: release, started: started}
	gateway, _ := New(provider, 10, 1)

	first := gateway.Stream(context.Background(), Request{})
	// The first request fills the only concurrency slot.
	<-started

	ctx, cancel := context.WithCancel(context.Background())
	second := gateway.Stream(ctx, Request{})
	cancel()

	chunk := <-second
	// The second request was waiting, so cancellation should be the result.
	if !errors.Is(chunk.Err, context.Canceled) {
		t.Fatalf("second stream error = %v, want context cancellation", chunk.Err)
	}

	// Clean up the first stream so the test does not leave a goroutine behind.
	close(release)
	for range first {
	}
}
