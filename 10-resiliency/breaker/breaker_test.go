package breaker

import (
	"errors"
	"testing"
	"time"
)

// TestBreakerOpensAndRecovers verifies the main circuit breaker lifecycle:
// closed failures open the circuit, then a later probe closes it again.
func TestBreakerOpensAndRecovers(t *testing.T) {
	current := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	breaker := New(2, time.Minute)
	// Control time directly so recovery does not require sleeping.
	breaker.now = func() time.Time { return current }
	dependencyErr := errors.New("dependency unavailable")

	// Two dependency failures reach the configured threshold.
	for i := 0; i < 2; i++ {
		if err := breaker.Execute(func() error { return dependencyErr }); err == nil {
			t.Fatal("Execute() returned nil for failed dependency")
		}
	}

	// While open, the breaker should reject calls without invoking the dependency.
	if err := breaker.Execute(func() error { return nil }); !errors.Is(err, ErrOpen) {
		t.Fatalf("Execute() error = %v, want ErrOpen", err)
	}

	// After the timeout, one successful probe should allow normal traffic again.
	current = current.Add(time.Minute)
	if err := breaker.Execute(func() error { return nil }); err != nil {
		t.Fatalf("recovery probe error = %v", err)
	}
	if err := breaker.Execute(func() error { return nil }); err != nil {
		t.Fatalf("closed circuit error = %v", err)
	}
}
