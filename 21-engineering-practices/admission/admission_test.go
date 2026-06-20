package admission

import (
	"context"
	"errors"
	"testing"
)

// TestControllerRejectsWhenCapacityIsBusy verifies fail-fast admission control:
// work above capacity should be rejected instead of queued indefinitely.
func TestControllerRejectsWhenCapacityIsBusy(t *testing.T) {
	controller := NewController(1)
	started := make(chan struct{})
	release := make(chan struct{})
	done := make(chan error, 1)

	go func() {
		done <- controller.Execute(context.Background(), func(context.Context) error {
			// Hold the only capacity slot until the test releases it.
			close(started)
			<-release
			return nil
		})
	}()
	<-started

	// With the only slot occupied, this operation must not be executed.
	err := controller.Execute(context.Background(), func(context.Context) error {
		t.Fatal("over-capacity operation was executed")
		return nil
	})
	if !errors.Is(err, ErrOverloaded) {
		t.Fatalf("Execute() error = %v, want ErrOverloaded", err)
	}

	// Release the first operation and assert it completed cleanly.
	close(release)
	if err := <-done; err != nil {
		t.Fatalf("first Execute() error = %v", err)
	}
}
