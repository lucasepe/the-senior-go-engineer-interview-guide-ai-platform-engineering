// Package scaler demonstrates a queue-based scaling recommendation.
package scaler

import (
	"errors"
	"time"
)

// Input describes current queue and worker behavior.
type Input struct {
	ReadyMessages      int
	ArrivalRate        float64
	ProcessingDuration time.Duration
	MinimumReplicas    int
	MaximumReplicas    int
}

// Recommend estimates replicas from backlog and steady-state arrival rate.
//
// This is an educational capacity model, not a replacement for an autoscaler.
func Recommend(input Input) (int, error) {
	if input.ProcessingDuration <= 0 {
		return 0, errors.New("processing duration must be positive")
	}
	if input.MinimumReplicas <= 0 {
		return 0, errors.New("minimum replicas must be positive")
	}
	if input.MaximumReplicas < input.MinimumReplicas {
		return 0, errors.New("maximum replicas must not be below minimum replicas")
	}

	serviceRate := 1 / input.ProcessingDuration.Seconds()
	steadyState := ceiling(input.ArrivalRate / serviceRate)

	// Aim to drain the visible backlog in approximately 30 seconds.
	backlog := ceiling(float64(input.ReadyMessages) / (serviceRate * 30))
	replicas := max(input.MinimumReplicas, steadyState, backlog)
	return min(replicas, input.MaximumReplicas), nil
}

func ceiling(value float64) int {
	whole := int(value)
	if float64(whole) == value {
		return whole
	}
	return whole + 1
}
