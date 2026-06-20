package quota

import (
	"errors"
	"testing"
)

// TestReleaseIsIdempotent verifies that calling a release function multiple
// times does not return extra capacity to the limiter.
func TestReleaseIsIdempotent(t *testing.T) {
	limiter, _ := New(1)
	release, err := limiter.Acquire("tenant-a")
	if err != nil {
		t.Fatalf("Acquire() error = %v", err)
	}

	// The second release should be harmless and should not double-free capacity.
	release()
	release()

	// After one real release, exactly one new acquire should succeed.
	nextRelease, err := limiter.Acquire("tenant-a")
	if err != nil {
		t.Fatalf("Acquire() after release error = %v", err)
	}
	defer nextRelease()

	// A second active acquire would prove release incorrectly added capacity.
	if _, err := limiter.Acquire("tenant-a"); !errors.Is(err, ErrExceeded) {
		t.Fatalf("over-capacity error = %v, want ErrExceeded", err)
	}
}
