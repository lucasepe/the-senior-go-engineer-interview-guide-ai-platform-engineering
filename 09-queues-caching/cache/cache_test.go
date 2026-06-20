package cache

import (
	"testing"
	"time"
)

// TestExpiredValueIsMiss verifies that a cached value is returned before its
// TTL and treated as absent once the TTL has elapsed.
func TestExpiredValueIsMiss(t *testing.T) {
	current := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	cache := New[string, string]()
	// Inject a controllable clock so the test is deterministic and fast.
	cache.now = func() time.Time { return current }
	cache.Set("profile", "Ada", time.Minute)

	// Before expiry, Get should be a cache hit with the stored value.
	if got, ok := cache.Get("profile"); !ok || got != "Ada" {
		t.Fatalf("Get() = %q, %v; want Ada, true", got, ok)
	}

	// Advance exactly to the expiration boundary.
	current = current.Add(time.Minute)
	if _, ok := cache.Get("profile"); ok {
		t.Fatal("Get() returned an expired value")
	}
}
