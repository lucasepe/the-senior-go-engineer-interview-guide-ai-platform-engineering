// Package tenant demonstrates explicit tenant authorization and quotas.
package tenant

import (
	"errors"
	"sync"
)

// ErrForbidden reports an attempted cross-tenant operation.
var ErrForbidden = errors.New("forbidden")

// ErrQuotaExceeded reports exhausted tenant capacity.
var ErrQuotaExceeded = errors.New("tenant quota exceeded")

// Principal is trusted identity established by authentication middleware.
type Principal struct {
	Subject  string
	TenantID string
}

// Resource belongs to exactly one tenant.
type Resource struct {
	ID       string
	TenantID string
}

// AuthorizeRead verifies tenant ownership.
func AuthorizeRead(principal Principal, resource Resource) error {
	if principal.TenantID == "" || principal.TenantID != resource.TenantID {
		return ErrForbidden
	}
	return nil
}

// CacheKey prevents two tenants with the same resource ID from sharing entries.
func CacheKey(tenantID, resourceID string) string {
	return tenantID + ":" + resourceID
}

// Quota enforces concurrent work independently per tenant.
type Quota struct {
	mu      sync.Mutex
	limit   int
	current map[string]int
}

// NewQuota creates a per-tenant concurrency quota.
func NewQuota(limit int) *Quota {
	return &Quota{limit: limit, current: make(map[string]int)}
}

// Acquire reserves capacity and returns a release function.
func (q *Quota) Acquire(tenantID string) (func(), error) {
	q.mu.Lock()
	defer q.mu.Unlock()
	if tenantID == "" || q.current[tenantID] >= q.limit {
		return nil, ErrQuotaExceeded
	}
	q.current[tenantID]++

	var once sync.Once
	return func() {
		once.Do(func() {
			q.mu.Lock()
			defer q.mu.Unlock()
			q.current[tenantID]--
		})
	}, nil
}
