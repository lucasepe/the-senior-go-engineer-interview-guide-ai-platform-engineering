package scaler

import (
	"testing"
	"time"
)

// TestRecommendUsesArrivalRateAndBacklog verifies that scaling considers both
// incoming traffic and the work already waiting in the queue.
func TestRecommendUsesArrivalRateAndBacklog(t *testing.T) {
	got, err := Recommend(Input{
		ReadyMessages:      600,
		ArrivalRate:        15,
		ProcessingDuration: 200 * time.Millisecond,
		MinimumReplicas:    2,
		MaximumReplicas:    20,
	})
	if err != nil {
		t.Fatalf("Recommend() error = %v", err)
	}

	// One worker handles five messages per second. Arrival rate requires three
	// workers, while draining 600 messages in 30 seconds requires four.
	if got != 4 {
		t.Fatalf("Recommend() = %d, want 4", got)
	}
}

// TestRecommendRespectsMaximum verifies that recommendations are capped at the
// configured maximum even when traffic would mathematically require more pods.
func TestRecommendRespectsMaximum(t *testing.T) {
	got, err := Recommend(Input{
		ReadyMessages:      100_000,
		ArrivalRate:        1_000,
		ProcessingDuration: time.Second,
		MinimumReplicas:    2,
		MaximumReplicas:    50,
	})
	if err != nil {
		t.Fatalf("Recommend() error = %v", err)
	}
	// The cap protects the cluster from unbounded scaling decisions.
	if got != 50 {
		t.Fatalf("Recommend() = %d, want 50", got)
	}
}
