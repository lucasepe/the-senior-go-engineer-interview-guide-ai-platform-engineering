package tenant

import (
	"errors"
	"testing"
)

// TestAuthorizeReadRejectsCrossTenantAccess verifies that a principal cannot
// read a resource owned by a different tenant.
func TestAuthorizeReadRejectsCrossTenantAccess(t *testing.T) {
	err := AuthorizeRead(
		Principal{Subject: "user-1", TenantID: "tenant-a"},
		Resource{ID: "document-1", TenantID: "tenant-b"},
	)
	// The authorization layer should expose a stable forbidden error.
	if !errors.Is(err, ErrForbidden) {
		t.Fatalf("AuthorizeRead() error = %v, want ErrForbidden", err)
	}
}

// TestQuotaIsIndependentPerTenant verifies that one tenant exhausting quota
// does not block another tenant from using its own capacity.
func TestQuotaIsIndependentPerTenant(t *testing.T) {
	quota := NewQuota(1)
	releaseA, err := quota.Acquire("tenant-a")
	if err != nil {
		t.Fatalf("Acquire(a) error = %v", err)
	}
	defer releaseA()

	// Tenant a already holds its only slot, so a second acquire should fail.
	if _, err := quota.Acquire("tenant-a"); !errors.Is(err, ErrQuotaExceeded) {
		t.Fatalf("second Acquire(a) error = %v, want ErrQuotaExceeded", err)
	}
	// Tenant b has an independent quota bucket and should still be admitted.
	releaseB, err := quota.Acquire("tenant-b")
	if err != nil {
		t.Fatalf("Acquire(b) error = %v", err)
	}
	releaseB()
}
