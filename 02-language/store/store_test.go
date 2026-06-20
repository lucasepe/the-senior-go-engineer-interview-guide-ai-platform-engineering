package store

import (
	"context"
	"errors"
	"testing"
)

// TestServiceGreeting verifies the happy path: the service loads a user and
// formats the greeting returned to callers.
func TestServiceGreeting(t *testing.T) {
	// Seed the store with the exact user the request will look up.
	users := NewMemoryStore([]User{{ID: "42", Name: "Ada"}})
	service := NewService(users)

	got, err := service.Greeting(context.Background(), "42")
	if err != nil {
		t.Fatalf("Greeting() error = %v", err)
	}
	if want := "Hello, Ada"; got != want {
		t.Fatalf("Greeting() = %q, want %q", got, want)
	}
}

// TestServicePreservesNotFoundCause verifies that the service wraps or returns
// errors without losing the sentinel cause used by callers.
func TestServicePreservesNotFoundCause(t *testing.T) {
	// An empty store makes every lookup miss.
	service := NewService(NewMemoryStore(nil))

	_, err := service.Greeting(context.Background(), "missing")
	// errors.Is is the contract: callers should not need string matching.
	if !errors.Is(err, ErrUserNotFound) {
		t.Fatalf("Greeting() error = %v, want ErrUserNotFound", err)
	}
}
