package model

import (
	"context"
	"testing"
	"time"
)

// TestExtractiveStopsAfterCancellation verifies that the model stream observes
// context cancellation and closes promptly.
func TestExtractiveStopsAfterCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	stream := (Extractive{}).Stream(ctx, Input{
		Question: "question",
		Context:  []string{"one two three four five"},
	})

	// Wait for the stream to start so cancellation races with active work.
	<-stream
	cancel()

	select {
	case _, ok := <-stream:
		if ok {
			// Drain any buffered chunks while checking that the stream closes.
			for range stream {
			}
		}
	case <-time.After(time.Second):
		t.Fatal("stream did not stop after cancellation")
	}
}
