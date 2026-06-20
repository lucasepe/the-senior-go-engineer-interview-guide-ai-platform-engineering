package builder

import "testing"

var benchmarkResult string

// TestImplementationsAgree verifies that the optimized implementation preserves
// the same output as the straightforward version before benchmarking speed.
func TestImplementationsAgree(t *testing.T) {
	if BuildNaive(20) != BuildBuffered(20) {
		t.Fatal("implementations returned different results")
	}
}

// BenchmarkBuildNaive measures the allocation and runtime cost of repeated
// string concatenation.
func BenchmarkBuildNaive(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		// Store the result globally so the compiler cannot remove the work.
		benchmarkResult = BuildNaive(100)
	}
}

// BenchmarkBuildBuffered measures the allocation and runtime cost of using a
// buffer-based builder for the same output.
func BenchmarkBuildBuffered(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		// Keep the benchmark workload equivalent to BenchmarkBuildNaive.
		benchmarkResult = BuildBuffered(100)
	}
}
