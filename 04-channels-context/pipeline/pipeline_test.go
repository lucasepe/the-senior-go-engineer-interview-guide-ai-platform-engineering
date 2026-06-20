package pipeline

import (
	"context"
	"reflect"
	"testing"
	"time"
)

// TestPipeline verifies the normal data flow through the generator and square
// stages of the channel pipeline.
func TestPipeline(t *testing.T) {
	ctx := context.Background()
	output := Square(ctx, Generate(ctx, 1, 2, 3, 4))

	var got []int
	// Ranging until close proves that upstream stages close their outputs.
	for value := range output {
		got = append(got, value)
	}

	want := []int{1, 4, 9, 16}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("pipeline output = %v, want %v", got, want)
	}
}

// TestCancellationStopsPipeline verifies that canceling the context lets the
// pipeline shut down instead of leaking a blocked goroutine.
func TestCancellationStopsPipeline(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	output := Square(ctx, Generate(ctx, 1, 2, 3))

	cancel()

	select {
	case _, ok := <-output:
		if ok {
			// Drain any value already in flight so the test observes closure.
			for range output {
			}
		}
	case <-time.After(time.Second):
		t.Fatal("pipeline did not stop after cancellation")
	}
}
