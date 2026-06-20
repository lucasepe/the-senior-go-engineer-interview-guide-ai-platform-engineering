// Package retry implements a small, policy-driven retry loop.
package retry

import (
	"context"
	"errors"
	"fmt"
	"math/rand/v2"
	"time"
)

// Policy controls retry attempts and delay.
type Policy struct {
	MaxAttempts int
	BaseDelay   time.Duration
	MaxDelay    time.Duration
	Retryable   func(error) bool
}

// Do executes operation until it succeeds, the policy stops retrying, or the
// context is canceled.
func Do(ctx context.Context, policy Policy, operation func(context.Context) error) error {
	if policy.MaxAttempts <= 0 {
		return errors.New("max attempts must be positive")
	}
	if policy.BaseDelay < 0 {
		return errors.New("base delay must not be negative")
	}
	if policy.Retryable == nil {
		return errors.New("retryable classifier is required")
	}

	delay := policy.BaseDelay
	var lastErr error

	for attempt := 1; attempt <= policy.MaxAttempts; attempt++ {
		if err := operation(ctx); err == nil {
			return nil
		} else {
			lastErr = err
		}

		if attempt == policy.MaxAttempts || !policy.Retryable(lastErr) {
			break
		}

		if err := wait(ctx, jitter(delay)); err != nil {
			return err
		}
		delay = nextDelay(delay, policy.MaxDelay)
	}

	return fmt.Errorf("operation failed after retries: %w", lastErr)
}

func wait(ctx context.Context, delay time.Duration) error {
	timer := time.NewTimer(delay)
	defer timer.Stop()

	select {
	case <-timer.C:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func jitter(delay time.Duration) time.Duration {
	if delay <= 0 {
		return 0
	}
	half := delay / 2
	return half + time.Duration(rand.Int64N(int64(delay-half)+1))
}

func nextDelay(current, maximum time.Duration) time.Duration {
	if maximum > 0 && current >= maximum {
		return maximum
	}

	next := current * 2
	if maximum > 0 && next > maximum {
		return maximum
	}
	return next
}
